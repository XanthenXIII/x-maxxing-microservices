package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var logsCollection *mongo.Collection
var eventsCollection *mongo.Collection

type ServiceHealth struct {
	Service   string `json:"service"`
	Status    string `json:"status"`
	LatencyMs int64  `json:"latency_ms"`
}

func main() {
	mongoURL := os.Getenv("MONGODB_URL")
	if mongoURL == "" {
		mongoURL = "mongodb://mongodb:27017"
	}
	initMongoDB(mongoURL)

	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@rabbitmq:5672/"
	}
	go consumeRabbitMQ(rabbitURL)

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	r.Use(cors())
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "UP", "service": "monitoring-service"}) })
	r.GET("/health/all", getAllHealth)
	r.GET("/logs", getLogs)
	r.POST("/logs", createLog)
	r.GET("/events", getEvents)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}
	log.Printf("📊 Monitoring running on port %s", port)
	r.Run(":" + port)
}

func initMongoDB(url string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for i := 0; i < 10; i++ {
		client, err := mongo.Connect(ctx, options.Client().ApplyURI(url))
		if err == nil && client.Ping(ctx, nil) == nil {
			db := client.Database("monitoring")
			logsCollection = db.Collection("logs")
			eventsCollection = db.Collection("events")
			log.Println("✅ MongoDB connected")
			return
		}
		log.Printf("⏳ Waiting for MongoDB... %d/10", i+1)
		time.Sleep(3 * time.Second)
	}
	log.Println("⚠️ MongoDB not available")
}

// consumeRabbitMQ listens to user_events exchange and stores events in MongoDB
func consumeRabbitMQ(url string) {
	var conn *amqp.Connection
	var err error
	for i := 0; i < 10; i++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}
		log.Printf("⏳ Waiting for RabbitMQ... %d/10", i+1)
		time.Sleep(5 * time.Second)
	}
	if err != nil {
		log.Println("⚠️ RabbitMQ not available, monitoring will still work via REST")
		return
	}
	log.Println("🐰 Connected to RabbitMQ")

	ch, err := conn.Channel()
	if err != nil {
		log.Printf("⚠️ Failed to open channel: %v", err)
		return
	}

	err = ch.ExchangeDeclare("user_events", "fanout", true, false, false, false, nil)
	if err != nil {
		log.Printf("⚠️ Failed to declare exchange: %v", err)
		return
	}

	q, err := ch.QueueDeclare("monitoring_events", false, false, false, false, nil)
	if err != nil {
		log.Printf("⚠️ Failed to declare queue: %v", err)
		return
	}

	err = ch.QueueBind(q.Name, "", "user_events", false, nil)
	if err != nil {
		log.Printf("⚠️ Failed to bind queue: %v", err)
		return
	}

	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		log.Printf("⚠️ Failed to consume: %v", err)
		return
	}

	log.Println("👂 Listening for user events on RabbitMQ")
	for d := range msgs {
		var event map[string]interface{}
		if err := json.Unmarshal(d.Body, &event); err != nil {
			log.Printf("⚠️ Bad event format: %v", err)
			continue
		}
		event["received_at"] = time.Now()
		if eventsCollection != nil {
			eventsCollection.InsertOne(context.Background(), event)
		}
		log.Printf("📨 Event received: %v", event)
	}
}

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func getAllHealth(c *gin.Context) {
	services := []ServiceHealth{}
	endpoints := map[string]string{
		"user-auth-service":       "http://user-auth-service:3001/health",
		"user-management-service": "http://user-management-service:8081/health",
		"task-management-service": "http://task-management-service:8080/health",
		"llm-service":             "http://llm-service:9000/health",
	}
	for name, url := range endpoints {
		start := time.Now()
		status := "UP"
		resp, err := http.Get(url)
		latency := time.Since(start).Milliseconds()
		if err != nil || resp.StatusCode != 200 {
			status = "DOWN"
		}
		if resp != nil {
			resp.Body.Close()
		}
		services = append(services, ServiceHealth{Service: name, Status: status, LatencyMs: latency})
	}
	c.JSON(200, gin.H{"services": services})
}

func getLogs(c *gin.Context) {
	if logsCollection == nil {
		c.JSON(503, gin.H{"error": "MongoDB not available"})
		return
	}
	ctx := context.Background()
	cursor, _ := logsCollection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}}).SetLimit(100))
	var logs []bson.M
	cursor.All(ctx, &logs)
	c.JSON(200, gin.H{"logs": logs, "count": len(logs)})
}

func getEvents(c *gin.Context) {
	if eventsCollection == nil {
		c.JSON(503, gin.H{"error": "MongoDB not available"})
		return
	}
	ctx := context.Background()
	cursor, _ := eventsCollection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "received_at", Value: -1}}).SetLimit(100))
	var events []bson.M
	cursor.All(ctx, &events)
	c.JSON(200, gin.H{"events": events, "count": len(events)})
}

func createLog(c *gin.Context) {
	if logsCollection == nil {
		c.JSON(503, gin.H{"error": "MongoDB not available"})
		return
	}
	var entry bson.M
	c.BindJSON(&entry)
	entry["timestamp"] = time.Now()
	logsCollection.InsertOne(context.Background(), entry)
	c.JSON(201, gin.H{"message": "Log created"})
}
