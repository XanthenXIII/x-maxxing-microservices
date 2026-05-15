# Präsentations-Leitfaden für den Lehrer

> Schritt-für-Schritt Anleitung: Was zeigen, was sagen, welche Frage erwarten.

---

## Vor dem Termin: Alles starten

```powershell
# Terminal 1: Backend
docker-compose up --build

# Terminal 2: Frontend
cd frontend
npx expo start --web

# Browser-Tabs öffnen:
# - http://localhost:8081       → Frontend
# - http://localhost:15672      → RabbitMQ Admin (guest/guest)
# - http://localhost:3000/health/all → Health-Check JSON
# - Postman mit importierter Collection
```

---

## Demo-Reihenfolge (15-20 Min)

### Schritt 1: Architektur erklären (3 Min)

**Was zeigen:** README.md aufmachen, Architektur-Diagramm

**Was sagen:**
> "Unser Projekt 'X-Maxxing' ist eine Goal-Tracking App mit polyglotter Microservice-Architektur. Wir haben **bewusst 5 verschiedene Backend-Services in 3 verschiedenen Programmiersprachen** gebaut — Go, C++ und Java — um zu zeigen, dass Microservices unabhängig von der Sprache zusammenarbeiten können.
>
> Das **API Gateway** (nginx) ist der zentrale Eintrittspunkt. Der **User-Auth-Service** validiert Logins und gibt JWTs zurück. Der **User-Management-Service** verwaltet User-Daten. Der **Task-Management-Service** verwaltet Goals und Subgoals. Der **LLM-Service** liefert KI-Vorschläge. Und der **Monitoring-Service** sammelt Logs, Health-Checks und konsumiert Events von RabbitMQ."

**Mögliche Frage:** *"Wieso so viele Sprachen?"*
> "Um das Microservice-Prinzip authentisch umzusetzen: Jedes Team kann das beste Tool für seine Aufgabe wählen. Go ist perfekt für stateless Auth, C++ für performante CRUD, Spring Boot fürs Business-Heavy TMS."

---

### Schritt 2: Docker-Compose zeigen (1 Min)

**Was zeigen:** `docker-compose.yml` öffnen

**Was sagen:**
> "Alle 8 Container — 5 Services + Gateway + RabbitMQ + MongoDB — werden mit einem einzigen Befehl `docker-compose up --build` gestartet. Volumes für persistente Daten, ein gemeinsames Docker-Network, und Environment-Variablen für die Konfiguration."

**Demo:** `docker ps` zeigt alle laufenden Container.

---

### Schritt 3: Live Frontend-Demo (3 Min)

**Was zeigen:** Browser → http://localhost:8081

1. **Registrieren**: Neuen User anlegen
2. **Einloggen**: Mit den Credentials einloggen
3. **Goal erstellen**: Ein neues Goal anlegen ("Marathon laufen")
4. **Subgoal hinzufügen**: Schritte hinzufügen

**Was sagen:**
> "Hinter den Kulissen geht jeder Request durchs Gateway, von dort an den richtigen Service. Beim Login publisht der Auth-Service ein Event auf RabbitMQ, das vom Monitoring-Service konsumiert und in MongoDB gespeichert wird."

---

### Schritt 4: Network Tab zeigen (CORS, Gateway) (2 Min)

**Was zeigen:** Browser DevTools → Network Tab während eines Requests

**Was sagen:**
> "Alle Requests gehen an `localhost:3000` — das Gateway. CORS-Header werden zentral im nginx gesetzt. Backend-Services kennen nicht mal das Frontend — sie sind komplett entkoppelt."

**Mögliche Frage:** *"Warum CORS zentral?"*
> "Single Source of Truth. Wenn jeder Service eigene CORS-Header setzt, kriegen wir doppelte Header-Bugs — genau das ist uns früher passiert. Jetzt strippen wir Backend-CORS im Gateway und setzen es einheitlich."

---

### Schritt 5: RabbitMQ Admin UI öffnen (2 Min)

**Was zeigen:** http://localhost:15672 (guest/guest) → Exchanges → `user_events`

**Was sagen:**
> "Das ist unsere Message-Queue-Kommunikation: Ein **Fanout-Exchange** namens `user_events`. Der UAS publisht hier bei jedem Login. Das Monitoring hat eine Queue daran gebunden und konsumiert die Events. Loose Coupling: Wenn morgen ein Notification-Service dazukommen soll, der ebenfalls auf Logins reagiert, müssen wir am UAS **nichts** ändern."

**Demo:** Einmal aus- und einloggen, dann zeigen wie der Message-Counter im Exchange steigt.

---

### Schritt 6: Events aus MongoDB abrufen (1 Min)

```powershell
Invoke-RestMethod http://localhost:3000/events | ConvertTo-Json
```

**Was sagen:**
> "Hier sieht man die Events, die RabbitMQ ans Monitoring weitergegeben hat. Sie wurden automatisch in MongoDB persistiert."

---

### Schritt 7: Health-Check (1 Min)

```powershell
Invoke-RestMethod http://localhost:3000/health/all | ConvertTo-Json -Depth 3
```

**Was sagen:**
> "Das Monitoring pollt alle Services und gibt Status + Latenz zurück. Wäre einer down, würde hier `DOWN` stehen — zentralisiertes Health-Monitoring."

---

### Schritt 8: Postman Tests (3 Min)

**Was zeigen:** Postman Collection → "Run Collection" → alle Tests laufen lassen

**Was sagen:**
> "Wir haben eine komplette Postman-Collection mit Workflow-Tests: Register → Login → Token speichern → Goal erstellen → Update → Delete. Die Tests prüfen automatisch Status-Codes und chainen Variablen wie `userId` und `goalId`."

**Wichtig:** Test 14 (Delete Again) demonstriert **Idempotenz** — der zweite Delete schlägt nicht in einen Crash, sondern liefert 404/200 ohne Seiteneffekt.

---

### Schritt 9: Idempotenz im Code zeigen (2 Min)

**Was zeigen:** README Section 12 (Idempotenz-Tabelle) + GoalController.java DELETE-Endpoint

**Was sagen:**
> "Idempotenz heisst: Der gleiche Request mehrfach aufgerufen führt zum gleichen Endzustand. `PUT` und `DELETE` sind by-design idempotent — bei uns auf Datenbank-Ebene zusätzlich abgesichert durch `UNIQUE`-Constraints auf username und email. Selbst wenn das Frontend versehentlich doppelt sendet, kriegen wir keine Duplikate."

---

### Schritt 10: Konfiguration zeigen (1 Min)

**Was zeigen:** `docker-compose.yml` → `environment:` Blöcke

**Was sagen:**
> "Alle Services sind über Environment-Variablen konfigurierbar — JWT-Secret, DB-Pfade, MongoDB-URL, RabbitMQ-URL. Im README Section 11 ist jede Variable dokumentiert. Für Production würde man die Secrets via `.env` oder Vault injecten."

---

## Erwartete Fragen + gute Antworten

### "Wieso ist UAS und UMS auf der gleichen DB?"
> "Beide Services arbeiten mit den **gleichen User-Records**: UMS schreibt sie beim Registrieren, UAS liest sie beim Login. Würden wir die Daten replizieren, kriegen wir Inkonsistenzen — der klassische 'Shared-Database Anti-Pattern wegen Datenduplizierung'-Tradeoff. Wir haben uns für **eine gemeinsame DB für eng gekoppelte Services** entschieden. TMS und LLM haben dagegen ihre eigenen DBs, weil ihre Daten unabhängig sind."

### "Wieso nicht Spring Cloud Gateway statt nginx?"
> "Spring Cloud Gateway bringt einen ganzen Java-Stack mit — Overhead für unseren Use Case. nginx ist ein **Industriestandard** für Reverse Proxy: schlank, performant, deklarative Config. Für komplexes Service Discovery oder Circuit Breaking würden wir auf Spring Cloud wechseln."

### "Wieso SHA-512 im Frontend?"
> "Schutz vor Man-in-the-Middle: Selbst wenn HTTPS fehlte, wäre das Klartext-Passwort nie im Traffic. Der Server speichert nur den Hash. Best Practice wäre zusätzlich **bcrypt mit Salt serverseitig** — als nächster Schritt geplant."

### "Was passiert, wenn RabbitMQ down ist?"
> "UAS hat einen **Retry-Mechanismus** mit 5 Versuchen. Wenn RabbitMQ trotzdem nicht erreichbar ist, läuft der Login **trotzdem durch** — das Event wird halt nicht publisht. Wir haben uns bewusst gegen Hard-Coupling entschieden. Im Monitoring genauso: ohne RabbitMQ funktionieren REST-Endpoints weiter."

### "Wieso Fanout statt Direct Exchange?"
> "Fanout = Broadcast an alle gebundenen Queues. Wir wissen heute noch nicht, welche Services in Zukunft auf Login-Events reagieren wollen (Notifications, Analytics, Audit-Log...). Mit Fanout können neue Consumer **ohne Code-Änderung am Publisher** dazukommen."

### "Warum SQLite statt PostgreSQL?"
> "Für Entwicklung und Demo: Kein zusätzlicher DB-Container, keine Migrationen, Datei-basiert. In Production würden wir **PostgreSQL** nehmen — JPA und go-sql-driver würden ohne Code-Änderung funktionieren, nur die JDBC/Connection-String würde sich ändern."

### "Wie testet ihr?"
> "Manuelle Tests via Postman Collections für die API. Frontend-Tests mit React Testing Library (siehe `frontend/__tests__/`). Für CI/CD wären Integration-Tests gegen Test-Container der nächste Schritt."

### "Skaliert das?"
> "Jeder Service ist **stateless** (außer der DB). Wir könnten jeden Service horizontal skalieren — `docker-compose up --scale tms=3` würde 3 TMS-Instanzen starten, nginx könnte sie mit `upstream`-Block Load-Balancen. Die DB wäre dann der einzige Bottleneck, in Production durch Read-Replicas und Connection-Pooling adressiert."

---

## Checkliste vor dem Termin

- [ ] `docker-compose up --build` läuft sauber durch — alle 8 Container "Up"
- [ ] Frontend ladbar auf http://localhost:8081
- [ ] Login funktioniert (DB ggf. mit `down -v` resetten falls alte Daten)
- [ ] RabbitMQ Admin auf http://localhost:15672 erreichbar
- [ ] Postman Collection importiert, `{{baseUrl}}` = `http://localhost:3000`
- [ ] README.md offen in IDE
- [ ] Architektur-Diagramm griffbereit
- [ ] Diese Anleitung griffbereit 😉

---

## Punkte-Selbsteinschätzung

| # | Kriterium | Punkte | Wo zeigen |
|---|-----------|--------|-----------|
| 1 | Dokumentation | 3/3 | README.md gesamt |
| 2 | Technologien | 3/3 | README Section 4 (Begründung pro Service) |
| 3 | Microservices + Kommunikation | 6/6 | 5 Services + REST + RabbitMQ Fanout |
| 4 | Auth/Sicherheit | 3/3 | UAS + JWT + SHA-512 |
| 5 | Tests | 3/3 | Postman Collection `postman/` |
| 6 | Logging/Monitoring | 3/3 | Monitoring Service + MongoDB |
| 7 | Datenbanken | 3/3 | 3 SQLites + MongoDB, Begründung in README |
| 8 | Konfiguration | 3/3 | docker-compose env vars + README Section 11 |
| 9 | Idempotenz | 3/3 | README Section 12 + Postman Test 14 |
| 10 | CORS | 3/3 | nginx.conf zentral |
| 11 | Docker-Compose | 3/3 | docker-compose.yml |
| | **Gesamt** | **36/36** | → **Note 6** |
