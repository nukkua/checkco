# AGENTS.md

## Project Context

This project is a backend for a couples-based goal tracker/checklist application.

The web frontend will be built with Vue. The backend will be built with Go.

The application allows two people in a couple to track goals/checklists independently. Each user can create, update, complete, and delete their own goals. Their partner can view their progress, ideally in real time, but cannot modify the other person's checklist.

The product is not a collaborative editor. It is a personal checklist with partner visibility.

## Core Product Rules

### Users

- A user can sign up.
- A user can log in.
- A user belongs to one couple.
- A user can create goals for themselves.
- A user can complete only their own goals.
- A user can view their partner's goals.
- A user cannot edit, delete, or complete their partner's goals.

### Couples

- A couple has exactly two users for the MVP.
- One user can create a couple.
- Another user can join through an invite system.
- The MVP should not support groups, teams, or more than two people.

### Goals

The app supports:

- Daily goals
- Weekly goals
- Monthly goals

A goal is a definition. A completion is a separate record.

Example:

```txt
Goal:
- title: "Exercise"
- period: daily
- owner: user A

GoalCompletion:
- goal_id: 123
- period_key: 2026-05-23
- completed_at: timestamp
```

Do not store only a `done` boolean on the goal itself. Completion depends on the day, week, or month.

### Partner Visibility

The partner can observe progress but cannot modify it.

Backend authorization must enforce this. Do not rely only on frontend restrictions.

## Architecture Decision

Use a simple layered architecture:

```txt
HTTP handlers -> services -> repositories -> database
```

Recommended initial stack:

```txt
Language:       Go
Router:         chi
Database:       SQLite
DB access:      database/sql + sqlc
Migrations:     goose or golang-migrate
Auth:           HTTP-only cookies + sessions
Realtime:       Server-Sent Events
Frontend:       Vue + Pinia + Vue Router
```

## Why This Stack

### Go

Go is a good fit because the backend will be simple, explicit, concurrent, and easy to deploy.

### chi

Use `chi` instead of a large framework.

Reasons:

- It is lightweight.
- It builds on top of `net/http`.
- It keeps the code idiomatic.
- It is enough for REST APIs.
- It avoids framework lock-in.

Avoid starting with Gin, Fiber, or Echo unless there is a concrete reason.

### SQLite

Start with SQLite.

Reasons:

- Perfect for MVP.
- Easy local development.
- No external database needed.
- Good enough for a couple-focused app.
- Can later migrate to PostgreSQL.

Enable these pragmas:

```sql
PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;
```

### sqlc

Use `sqlc` instead of an ORM.

Reasons:

- Write real SQL.
- Generate type-safe Go code.
- Avoid runtime ORM magic.
- Make future PostgreSQL migration clearer.
- Keep business logic outside SQL models.

GORM is acceptable, but this project should prefer `sqlc` for explicitness and control.

### Auth

Use HTTP-only cookies with server-side sessions.

Avoid storing JWTs in `localStorage`.

Session table:

```sql
CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
```

### Realtime

Use Server-Sent Events for the MVP.

Reason:

The app mostly needs:

```txt
server -> client
```

Example:

```txt
User A completes a goal.
Backend stores it.
Backend sends event to User B.
Vue updates User B's screen.
```

Do not use WebSockets unless the app later needs bidirectional realtime features such as chat, presence, typing indicators, or collaborative editing.

## Database Design

Initial schema:

```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    display_name TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE couples (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE couple_members (
    couple_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    role TEXT NOT NULL DEFAULT 'member',
    joined_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (couple_id, user_id),
    FOREIGN KEY (couple_id) REFERENCES couples(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE goals (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    period TEXT NOT NULL CHECK (period IN ('daily', 'weekly', 'monthly')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE goal_completions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    goal_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    period_key TEXT NOT NULL,
    completed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(goal_id, user_id, period_key),
    FOREIGN KEY (goal_id) REFERENCES goals(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
```

### period_key Format

Use a normalized text key:

```txt
daily:   YYYY-MM-DD
weekly:  YYYY-Www
monthly: YYYY-MM
```

Examples:

```txt
daily:   2026-05-23
weekly:  2026-W21
monthly: 2026-05
```

The backend should generate these keys. Do not let the frontend decide period keys.

## Authorization Rules

All write operations must verify ownership.

For updates:

```txt
goal.user_id == authenticated_user.id
```

For reads:

```txt
goal.user_id == authenticated_user.id
OR goal.user_id belongs to authenticated_user's partner
```

Never trust frontend state for authorization.

## API Design

### Auth

```txt
POST /auth/signup
POST /auth/login
POST /auth/logout
GET  /auth/me
```

### Couples

```txt
POST /couples
POST /couples/invite
POST /couples/join
GET  /couples/me
```

### Goals

```txt
POST   /goals
GET    /goals?period=daily
GET    /goals?period=weekly
GET    /goals?period=monthly
PATCH  /goals/:id
DELETE /goals/:id
```

### Completions

```txt
PUT    /goals/:id/completions/:period_key
DELETE /goals/:id/completions/:period_key
```

Alternative MVP route:

```txt
PUT    /goals/:id/complete
DELETE /goals/:id/complete
```

In that case, the backend computes the current `period_key`.

### Stats

```txt
GET /stats/me?period=daily
GET /stats/couple?period=daily
GET /stats/couple?period=weekly
GET /stats/couple?period=monthly
```

### Realtime

```txt
GET /events
```

Events can look like:

```json
{
  "type": "goal.completed",
  "actor_id": 1,
  "goal_id": 20,
  "period": "daily",
  "period_key": "2026-05-23"
}
```

For the MVP, when Vue receives an event, prefer refetching the relevant data instead of trying to perfectly patch local state.

Example:

```txt
Receive event -> call GET /goals?period=daily&user=partner
```

This is simpler and less bug-prone.

## Suggested Go Project Structure

```txt
.
├── AGENTS.md
├── README.md
├── go.mod
├── go.sum
├── Makefile
├── .env.example
├── cmd
│   └── api
│       └── main.go
├── internal
│   ├── app
│   │   └── app.go
│   ├── auth
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   ├── middleware.go
│   │   └── password.go
│   ├── users
│   │   ├── handler.go
│   │   ├── service.go
│   │   └── repository.go
│   ├── couples
│   │   ├── handler.go
│   │   ├── service.go
│   │   └── repository.go
│   ├── goals
│   │   ├── handler.go
│   │   ├── service.go
│   │   └── repository.go
│   ├── stats
│   │   ├── handler.go
│   │   └── service.go
│   ├── realtime
│   │   ├── broker.go
│   │   └── sse.go
│   ├── db
│   │   ├── db.go
│   │   ├── queries
│   │   │   ├── users.sql
│   │   │   ├── auth.sql
│   │   │   ├── couples.sql
│   │   │   └── goals.sql
│   │   ├── migrations
│   │   │   └── 00001_init.sql
│   │   └── sqlc
│   │       └── generated files
│   └── httpx
│       ├── response.go
│       └── request.go
└── sqlc.yaml
```

## Repository Rules

Keep database-specific logic inside repositories.

Example:

```go
type GoalRepository interface {
    CreateGoal(ctx context.Context, input CreateGoalInput) (Goal, error)
    ListGoalsForUser(ctx context.Context, userID int64, period string) ([]Goal, error)
    MarkGoalDone(ctx context.Context, userID int64, goalID int64, periodKey string) error
}
```

Services should enforce business rules.

Handlers should only:

- Decode request.
- Call service.
- Encode response.
- Return HTTP status codes.

Handlers should not contain business logic.

## Error Handling Rules

Return consistent JSON errors.

Example:

```json
{
  "error": {
    "code": "goal_not_found",
    "message": "Goal not found"
  }
}
```

Recommended status codes:

```txt
400 Bad Request        invalid input
401 Unauthorized       missing or invalid session
403 Forbidden          trying to modify partner's goal
404 Not Found          resource does not exist or is inaccessible
409 Conflict           duplicate email, duplicate couple membership, etc.
500 Internal Error     unexpected backend error
```

## MVP Build Order

Build in this order:

1. Initialize Go project.
2. Add chi router.
3. Add SQLite connection.
4. Add migrations.
5. Add users table.
6. Add signup.
7. Add login.
8. Add session middleware.
9. Add couples.
10. Add goals.
11. Add goal completions.
12. Add stats.
13. Add SSE realtime.
14. Add tests for services.
15. Add Vue integration.

Do not start with realtime. First make the REST API correct.

## Commands to Start the Project

### 1. Create project folder

```bash
mkdir couple-goals-api
cd couple-goals-api
```

### 2. Initialize Go module

```bash
go mod init github.com/your-user/couple-goals-api
```

Replace `github.com/your-user/couple-goals-api` with the real module path.

### 3. Install dependencies

```bash
go get github.com/go-chi/chi/v5
go get github.com/mattn/go-sqlite3
go get golang.org/x/crypto/bcrypt
go get github.com/joho/godotenv
```

For migrations with goose:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
go get github.com/pressly/goose/v3
```

For sqlc:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

### 4. Create initial folders

```bash
mkdir -p cmd/api
mkdir -p internal/app
mkdir -p internal/auth
mkdir -p internal/users
mkdir -p internal/couples
mkdir -p internal/goals
mkdir -p internal/stats
mkdir -p internal/realtime
mkdir -p internal/db/migrations
mkdir -p internal/db/queries
mkdir -p internal/db/sqlc
mkdir -p internal/httpx
```

### 5. Create `.env.example`

```bash
cat > .env.example <<'EOF'
APP_ENV=development
HTTP_ADDR=:8080
DATABASE_URL=./data/app.db
SESSION_COOKIE_NAME=session_id
SESSION_TTL_HOURS=720
EOF
```

### 6. Create data folder

```bash
mkdir -p data
```

### 7. Create migration file

```bash
touch internal/db/migrations/00001_init.sql
```

Use the schema from this document.

### 8. Create `sqlc.yaml`

```yaml
version: "2"
sql:
  - engine: "sqlite"
    queries: "internal/db/queries"
    schema: "internal/db/migrations"
    gen:
      go:
        package: "dbsqlc"
        out: "internal/db/sqlc"
```

### 9. Create Makefile

```makefile
APP_NAME=couple-goals-api
DB_PATH=./data/app.db
MIGRATIONS=./internal/db/migrations

run:
	go run ./cmd/api

test:
	go test ./...

sqlc:
	sqlc generate

migrate-up:
	goose -dir $(MIGRATIONS) sqlite3 $(DB_PATH) up

migrate-down:
	goose -dir $(MIGRATIONS) sqlite3 $(DB_PATH) down

fmt:
	go fmt ./...

tidy:
	go mod tidy
```

## Minimal `main.go`

Start simple:

```go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	log.Printf("server listening on %s", addr)

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
```

Run:

```bash
go run ./cmd/api
```

Then test:

```bash
curl http://localhost:8080/health
```

Expected response:

```txt
ok
```

## Coding Style Rules for the AI Agent

When generating code for this project:

- Prefer boring, explicit Go.
- Keep handlers thin.
- Put business rules in services.
- Put SQL access in repositories.
- Do not introduce unnecessary frameworks.
- Do not introduce Redis, Docker, Kubernetes, GraphQL, or WebSockets unless asked.
- Do not use global mutable state except for the in-memory SSE broker in the MVP.
- Do not store JWTs in localStorage.
- Do not let the frontend decide authorization.
- Do not let the frontend decide period keys.
- Do not mark partner goals as editable.
- Do not mix Vue-specific logic into the backend.
- Do not over-engineer with microservices.

## Testing Priorities

Prioritize service tests for:

- User cannot modify partner's goal.
- User can view partner's goal.
- Daily completion uses correct `period_key`.
- Weekly completion uses correct `period_key`.
- Monthly completion uses correct `period_key`.
- Duplicate completion is idempotent.
- Stats calculate completed/total correctly.
- Login creates a session.
- Expired session is rejected.

## Future Migration to PostgreSQL

The project should be designed so PostgreSQL can replace SQLite later with limited changes.

To make that possible:

- Keep SQL in `internal/db/queries`.
- Keep DB access behind repository interfaces.
- Avoid SQLite-specific SQL when possible.
- Keep migrations clean.
- Do not leak SQLite details into handlers or services.
- Keep domain types independent from sqlc-generated types where useful.

Potential future stack:

```txt
SQLite -> PostgreSQL
In-memory SSE broker -> Redis Pub/Sub or NATS
Single backend instance -> multiple backend instances
```

Do not implement these future upgrades until necessary.

## Final Principle

Start small, but keep the boundaries clean.

The best MVP is not the one with the most infrastructure. The best MVP is the one where the core rules are correct:

```txt
I own my goals.
My partner can see my progress.
My partner cannot modify my progress.
The system can show who is more consistent.
```
