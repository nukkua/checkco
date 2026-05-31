APP_NAME=checkco
DATABASE_URL ?=
MIGRATIONS=./internal/db/migrations

run:
	go run ./cmd/api

test:
	go test ./...

sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate

migrate-up:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir $(MIGRATIONS) postgres "$(DATABASE_URL)" up

migrate-down:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir $(MIGRATIONS) postgres "$(DATABASE_URL)" down

fmt:
	go fmt ./...

tidy:
	go mod tidy
