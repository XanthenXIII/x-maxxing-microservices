package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/mattn/go-sqlite3"
	"github.com/streadway/amqp"
)

var (
	db         *sql.DB
	jwtSecret  = []byte("x-maxxing-secret-key-change-in-production")
	rabbitConn *amqp.Connection
	rabbitCh   *amqp.Channel
)

type User struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
}

type Claims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token    string `json:"token"`
	UserID   int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "/data/userdb.sqlite"
	}
	initDB(dbPath)

	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@rabbitmq:5672/"
	}
	initRabbitMQ(rabbitURL)

	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()
	router.Use(corsMiddleware())

	router.GET("/health", healthCheck)
	router.POST("/auth/login", login)
	router.POST("/auth/validate", validateToken)
	router.GET("/auth/validate", validateToken)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	log.Printf("🔐 UAS running on port %s", port)
	router.Run(":" + port)
}

func initDB(filepath string) {
	var err error
	db, err = sql.Open("sqlite3", filepath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}
	log.Println("✅ Database initialized")
}

func initRabbitMQ(url string) {
	var err error
	for i := 0; i < 5; i++ {
		rabbitConn, err = amqp.Dial(url)
		if err == nil {
			break
		}
		log.Printf("⏳ Waiting for RabbitMQ... %d/5", i+1)
		time.Sleep(time.Duration(i+1) * 2 * time.Second)
	}
	if err != nil {
		log.Printf("⚠️ RabbitMQ not available: %v", err)
		return
	}
	rabbitCh, _ = rabbitConn.Channel()
	rabbitCh.ExchangeDeclare("user_events", "fanout", true, false, false, false, nil)
	log.Println("✅ RabbitMQ connected")
}

func publishEvent(eventType string, data interface{}) {
	if rabbitCh == nil {
		return
	}
	event := map[string]interface{}{"type": eventType, "data": data, "timestamp": time.Now().UTC()}
	body, _ := json.Marshal(event)
	rabbitCh.Publish("user_events", "", false, false, amqp.Publishing{ContentType: "application/json", Body: body})
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "UP", "service": "user-auth-service"})
}

func login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	var user User
	err := db.QueryRow("SELECT id, username, email, password_hash FROM users WHERE username = ?", req.Username).
		Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash)

	if err == sql.ErrNoRows || user.PasswordHash != req.Password {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	token, _ := generateJWT(user)
	publishEvent("user.login", map[string]interface{}{"user_id": user.ID, "username": user.Username})

	c.JSON(http.StatusOK, LoginResponse{Token: token, UserID: user.ID, Username: user.Username, Email: user.Email})
}

func generateJWT(user User) (string, error) {
	claims := Claims{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "x-maxxing-uas",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func validateToken(c *gin.Context) {
	tokenString := ""
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
			tokenString = parts[1]
		}
	}
	if tokenString == "" {
		var body struct{ Token string `json:"token"` }
		c.ShouldBindJSON(&body)
		tokenString = body.Token
	}
	if tokenString == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"valid": false})
		return
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return jwtSecret, nil
	})
	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"valid": false})
		return
	}
	claims := token.Claims.(*Claims)
	c.JSON(http.StatusOK, gin.H{"valid": true, "user_id": claims.UserID, "username": claims.Username, "email": claims.Email})
}
