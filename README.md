# X-Maxxing Microservices

> Polyglotte Microservices-Architektur für eine Goal-Tracking App  
> Projektarbeit im Modul Microservices

---

## 1. Projektbeschreibung

**X-Maxxing** ist eine Goal-Tracking Anwendung, mit der Benutzer ihre persönlichen Ziele (Goals) und zugehörige Teilschritte (Subgoals) verwalten können. Zusätzlich bietet die App KI-gestützte Vorschläge zur Zielerreichung über einen LLM-Service.

### Geplantes Vorgehen

1. **Frontend** als React Native / Expo App
2. **Backend** als verteilte Microservices-Architektur — bewusst polyglott (jeder Service in einer anderen Sprache/Framework), um das Microservice-Prinzip "Wähle das beste Tool für jede Aufgabe" konsequent umzusetzen
3. **Zentraler API Gateway** (nginx) als einziger Eintrittspunkt für das Frontend
4. **Zentrale Authentifizierung** über einen dedizierten Auth-Service mit JWT
5. **Message Queue** (RabbitMQ) für asynchrone Inter-Service-Kommunikation
6. **Zentrales Monitoring** sammelt Health-Checks und Events
7. **Containerisierung** aller Services via Docker, Orchestrierung mit docker-compose

---

## 2. Architektur

```
                      ┌──────────────┐
                      │   Frontend   │  React Native / Expo
                      │  (Browser)   │
                      └──────┬───────┘
                             │ HTTP
                             ▼
                      ┌──────────────┐
                      │ nginx Gateway│  Port 3000
                      │  + CORS      │
                      └──────┬───────┘
                             │
        ┌────────────────────┼─────────────────────┐
        ▼                    ▼                     ▼
   ┌─────────┐         ┌──────────┐          ┌─────────┐
   │   UAS   │ ◄──REST─│   UMS    │          │   TMS   │
   │ Go/Gin  │   share │ C++/Oat++│          │ Spring  │
   │  JWT    │   DB    │          │          │  Boot   │
   └────┬────┘         └────┬─────┘          └────┬────┘
        │                   │                     │
        └─────────┬─────────┘                     │
                  ▼                               ▼
          userdb.sqlite                    taskdb.sqlite
                  │
                  │ publish on login                ┌─────────┐
                  ▼                                 │   LLM   │
            ┌──────────┐                            │ Spring  │
            │ RabbitMQ │                            │  Boot   │
            │ (fanout) │                            └────┬────┘
            └─────┬────┘                                 │
                  │ consume                              ▼
                  ▼                              llmdb.sqlite
            ┌────────────┐
            │ Monitoring │ ◄── stores logs & events
            │  Go/Gin    │
            └─────┬──────┘
                  ▼
             ┌─────────┐
             │ MongoDB │
             └─────────┘
```

---

## 3. Services im Überblick

| Service | Port | Sprache / Framework | Datenbank | Verantwortlich |
|---------|------|---------------------|-----------|----------------|
| **API Gateway** | 3000 | nginx | – | Routing, CORS |
| **UAS** (User Auth) | 3001 | Go / Gin | userdb.sqlite | Vivienne Wildi |
| **UMS** (User Management) | 8081 | C++ / Oat++ | userdb.sqlite | Amelie Pieren |
| **TMS** (Task Management) | 8080 | Java / Spring Boot | taskdb.sqlite | Abishan |
| **LLM Service** | 9000 | Java / Spring Boot | llmdb.sqlite | Ivo Baumann |
| **Monitoring** | 8090 | Go / Gin | MongoDB | Nicky Lopez |
| **RabbitMQ** | 5672 / 15672 | – | – | (Message Broker) |

---

## 4. Begründung der Technologiewahl

Die Wahl der Technologien folgt dem **polyglotten Microservice-Prinzip**: Jeder Service nutzt eine andere Sprache/Framework, abgestimmt auf seine Aufgabe.

| Service | Technologie | Begründung |
|---------|-------------|------------|
| **API Gateway** | nginx | Industriestandard für Reverse Proxy. Performant, deklarative Config, exzellente CORS-Unterstützung. Schlanker als Spring Cloud Gateway oder Traefik für unseren Use Case. |
| **UAS** | Go + Gin | Go ist ideal für stateless, performante Auth-Services. Geringer Memory Footprint, schneller Start-up, native JWT-Bibliotheken (`golang-jwt`). Perfekt für hochfrequente Token-Validierung. |
| **UMS** | C++ + Oat++ | Bewusst gewählt für maximale Performance und niedrige Latenz bei CRUD-Operationen. Zeigt, dass auch C++ ein valider Backend-Stack ist. |
| **TMS** | Java + Spring Boot | Reicher Ökosystem für Business-Logik. Spring Data JPA macht komplexe Goal/Step-Beziehungen einfach. Industriestandard für Enterprise-Backend. |
| **LLM Service** | Java + Spring Boot | Konsistenz mit TMS. Spring Web macht REST-Endpoints schnell aufgesetzt. |
| **Monitoring** | Go + Gin | Niedriger Ressourcenverbrauch für einen Service, der dauerhaft läuft. Goroutines machen parallele Health-Checks und das RabbitMQ-Consuming elegant. |
| **MongoDB** | – | Schemalose Speicherung für Logs/Events – Document-DB passt natürlich zu unstrukturierten Event-Daten. |
| **SQLite** | – | Leichtgewichtige relationale DB pro Service, kein zusätzlicher DB-Server nötig. Ideal für Demo/Entwicklung. |
| **RabbitMQ** | – | Etablierter Message Broker. Fanout-Exchange erlaubt einfaches Pub/Sub für Events ohne Tight Coupling. |

---

## 5. Quick Start

```bash
# Backend starten (alle Services)
docker-compose up --build

# Frontend (neues Terminal)
cd frontend
npm install
npx expo start --web

# Browser: http://localhost:8081
```

### Reset

```bash
docker-compose down -v   # auch Volumes löschen
docker-compose up --build
```

---

## 6. API Endpoints (alle via Gateway auf Port 3000)

### Auth (UAS)
| Method | Path | Beschreibung |
|--------|------|--------------|
| POST | `/auth/login` | Login → JWT |
| POST | `/auth/validate` | JWT validieren |

### Users (UMS)
| Method | Path | Beschreibung |
|--------|------|--------------|
| POST | `/users` | Registrieren |
| GET | `/users/{id}` | User abrufen |
| PUT | `/users/{id}` | User updaten |
| DELETE | `/users/{id}` | User löschen |

### Goals (TMS)
| Method | Path | Beschreibung |
|--------|------|--------------|
| POST | `/goals` | Goal erstellen |
| GET | `/goals/{userId}` | Goals eines Users |
| GET | `/goalsbyId/{id}` | Einzelnes Goal |
| PUT | `/goals/{id}` | Goal updaten |
| DELETE | `/goals/{id}` | Goal löschen |

### Subgoals (TMS)
| Method | Path | Beschreibung |
|--------|------|--------------|
| POST | `/subgoals` | Subgoal erstellen |
| GET | `/subgoals/{goalId}` | Subgoals eines Goals |
| PUT | `/subgoals/{id}` | Subgoal updaten |
| DELETE | `/subgoals/{id}` | Subgoal löschen |

### LLM
| Method | Path | Beschreibung |
|--------|------|--------------|
| POST | `/llm/generate` | KI-Antwort generieren |

### Monitoring
| Method | Path | Beschreibung |
|--------|------|--------------|
| GET | `/health/all` | Health aller Services |
| GET | `/logs` | Letzte 100 Logs |
| POST | `/logs` | Log eintragen |
| GET | `/events` | RabbitMQ-Events aus MongoDB |

---

## 7. Sicherheit & Authentifizierung

- **Zentrale Authentifizierung** im UAS — kein Service prüft Credentials selbst.
- **JWT-basiert**: Login liefert Token; andere Services validieren via `/auth/validate`.
- **Passwort-Hashing**: Frontend hasht Passwörter mit **SHA-512** bevor sie übertragen werden — Klartext-Passwörter erscheinen nie im Netzwerk-Traffic.
- **JWT-Secret**: konfigurierbar via `JWT_SECRET` Env-Variable.
- **Token-Expiry**: 24 Stunden.

---

## 8. Logging & Monitoring

- **Monitoring-Service** sammelt zentralisiert:
  - **Health-Checks**: `/health/all` pollt alle Services und gibt Latenz + Status zurück.
  - **Logs**: REST-Endpoint `/logs` für strukturierte Log-Einträge.
  - **Events**: Konsumiert RabbitMQ `user_events` Exchange und speichert in MongoDB.
- **MongoDB** wegen schemaloser Struktur ideal für heterogene Log-Daten.

---

## 9. Message Queue Kommunikation

- **RabbitMQ** mit **Fanout-Exchange** `user_events`
- **Publisher**: UAS publisht ein Event bei jedem erfolgreichen Login (`user.login`)
- **Consumer**: Monitoring-Service hört auf den Exchange und persistiert Events in MongoDB
- Vorteil: UAS muss nicht wissen, wer die Events konsumiert (loose coupling). Weitere Consumer (z.B. Notification-Service) könnten ohne Code-Änderung an UAS hinzugefügt werden.

---

## 10. Datenbanken

| Service | DB | Begründung |
|---------|----|-----------| 
| UAS + UMS | userdb.sqlite (geteilt) | Beide Services arbeiten mit den gleichen User-Records (Login liest, was Registration schreibt). Geteilte DB vermeidet inkonsistente User-Replikationen. |
| TMS | taskdb.sqlite | Eigene DB für Goals/Steps — vollständig unabhängig. |
| LLM | llmdb.sqlite | Eigene DB für KI-Queries-Cache. |
| Monitoring | MongoDB | Schemalose DB für Logs/Events. |

---

## 11. Konfiguration

Alle Services werden über **Environment-Variablen** konfiguriert (definiert in `docker-compose.yml`):

| Variable | Service | Default | Beschreibung |
|----------|---------|---------|--------------|
| `PORT` | alle | service-spezifisch | Listening Port |
| `DB_PATH` | UAS, UMS, TMS, LLM | `/data/*.sqlite` | SQLite-Pfad |
| `JWT_SECRET` | UAS | `x-maxxing-secret-key-...` | JWT-Signatur-Geheimnis |
| `JWT_EXPIRY_HOURS` | UAS | `24` | Token-Gültigkeit |
| `RABBITMQ_URL` | UAS, Monitoring | `amqp://guest:guest@rabbitmq:5672/` | RabbitMQ-Verbindung |
| `MONGODB_URL` | Monitoring | `mongodb://mongodb:27017` | MongoDB-Verbindung |

---

## 12. Idempotenz

Die API ist nach **REST-Best-Practices** idempotent:

| Endpoint | Idempotent? | Wie umgesetzt |
|----------|-------------|---------------|
| `GET /goals/{userId}` | ✅ Ja | Liest nur Daten, keine Seiteneffekte |
| `PUT /goals/{id}` | ✅ Ja | Setzt Goal auf gewünschten Zustand — egal wie oft aufgerufen |
| `DELETE /goals/{id}` | ✅ Ja | 2. Aufruf gibt 404 oder OK zurück, DB-Zustand bleibt identisch |
| `POST /users` | ⚠️ Bewusst nicht | DB hat `UNIQUE`-Constraint auf username/email — duplizierte POSTs werden mit Error abgelehnt, statt einen neuen User anzulegen |
| `POST /auth/login` | ✅ Ja | Mehrfache Logins ändern keinen Server-State (außer Event-Publishing) |

Die UNIQUE-Constraints in der DB **erzwingen** Idempotenz auf Datenebene — auch wenn das Frontend versehentlich doppelt sendet, gibt es keine Duplikate.

---

## 13. CORS

CORS wird **zentral im nginx-Gateway** gehandhabt:

```nginx
add_header Access-Control-Allow-Origin * always;
add_header Access-Control-Allow-Methods "GET, POST, PUT, DELETE, OPTIONS" always;
add_header Access-Control-Allow-Headers "Content-Type, Authorization" always;
if ($request_method = OPTIONS) { return 204; }
```

`proxy_hide_header` strippt CORS-Header der Backends, damit es keine doppelten Header gibt.

---

## 14. Tests

Im Ordner `postman/` befinden sich **Postman Collections** für alle Services. Importieren in Postman:

1. `X-Maxxing.postman_collection.json` — komplette Workflow-Sammlung
2. Alle Endpunkte können einzeln oder als Workflow getestet werden.

Smoke-Test via PowerShell:
```powershell
# Health-Check aller Services
Invoke-RestMethod http://localhost:3000/health/all

# Registrieren
Invoke-RestMethod -Uri http://localhost:3000/users -Method POST `
  -ContentType "application/json" `
  -Body '{"username":"test","email":"t@t.com","password":"abc123"}'
```

---

## 15. Troubleshooting

```bash
# Alle Container-Logs
docker-compose logs -f

# Einzelner Service
docker-compose logs -f user-auth-service

# Containers neu starten
docker-compose restart

# Vollständiger Reset (löscht Daten!)
docker-compose down -v
docker-compose up --build

# DB-Inhalt prüfen (sqlite muss im Container installiert sein)
docker exec xm-uas apk add sqlite
docker exec xm-uas sqlite3 /data/userdb.sqlite "SELECT * FROM users;"

# RabbitMQ Web UI: http://localhost:15672 (guest/guest)
```
