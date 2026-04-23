# ─── LMS Backend Makefile ─────────────────────────────────────────────────────

APP_NAME=lms-backend
MAIN=./cmd/server/main.go
BIN=./bin/$(APP_NAME)

.PHONY: all build run dev tidy migrate seed docker-up docker-down clean help

all: build

## Build binary
build:
	@echo "🔨 Building $(APP_NAME)..."
	@go build -o $(BIN) $(MAIN)
	@echo "✅ Build complete: $(BIN)"

## Run app
run: build
	@echo "🚀 Starting $(APP_NAME)..."
	@$(BIN)

## Run with hot reload (requires: go install github.com/air-verse/air@latest)
dev:
	@which air > /dev/null || (echo "Installing air..." && go install github.com/air-verse/air@latest)
	@air -c .air.toml

## Download dependencies
tidy:
	@echo "📦 Tidying modules..."
	@go mod tidy

## Format code
fmt:
	@gofmt -w .

## Lint (requires golangci-lint)
lint:
	@golangci-lint run ./...

## Run tests
test:
	@go test ./... -v -cover

## Start PostgreSQL via Docker
docker-up:
	@docker run -d \
		--name lms-postgres \
		-e POSTGRES_USER=postgres \
		-e POSTGRES_PASSWORD=yourpassword \
		-e POSTGRES_DB=lms_db \
		-p 5432:5432 \
		postgres:16-alpine
	@echo "✅ PostgreSQL started"

## Stop PostgreSQL container
docker-down:
	@docker stop lms-postgres && docker rm lms-postgres

## Clean build artifacts
clean:
	@rm -rf ./bin
	@echo "🧹 Cleaned"

## Show help
help:
	@echo ""
	@echo "  LMS Backend — Available Commands"
	@echo ""
	@echo "  make build      Build the binary"
	@echo "  make run        Build & run"
	@echo "  make dev        Run with hot reload (air)"
	@echo "  make tidy       Download/tidy dependencies"
	@echo "  make fmt        Format code"
	@echo "  make test       Run tests"
	@echo "  make docker-up  Start PostgreSQL container"
	@echo "  make docker-down Stop PostgreSQL container"
	@echo "  make clean      Remove build artifacts"
	@echo ""
