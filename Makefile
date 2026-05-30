APP_NAME=checkco
DB_PATH=./data/app.db
MIGRATIONS=./internal/db/migrations

run:
	go run ./cmd/api

test:
	go test ./...

sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate

migrate-up:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir $(MIGRATIONS) sqlite3 $(DB_PATH) up

migrate-down:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir $(MIGRATIONS) sqlite3 $(DB_PATH) down

fmt:
	go fmt ./...

tidy:
	go mod tidy
