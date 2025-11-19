# Telegram Blogger Agent - Makefile
# Quick commands for building and running

.PHONY: help build run clean dev dev-web dev-console dev-api dev-bot install-air test

# Default target
help:
	@echo "Telegram Blogger Agent - Available Commands"
	@echo ""
	@echo "Build:"
	@echo "  make build          - Build the application"
	@echo "  make clean          - Remove built binaries"
	@echo ""
	@echo "Run (Production):"
	@echo "  make run-bot        - Run Telegram bot mode"
	@echo "  make run-web        - Run web UI + API"
	@echo "  make run-console    - Run console mode"
	@echo "  make run-api        - Run API only"
	@echo ""
	@echo "Development (Hot Reload with Air):"
	@echo "  make dev-bot        - Dev mode with Telegram bot (recommended)"
	@echo "  make dev            - Dev mode with Web UI"
	@echo "  make dev-console    - Dev mode with console"
	@echo "  make dev-api        - Dev mode with API only"
	@echo ""
	@echo "Setup:"
	@echo "  make install-air    - Install Air for hot reload"
	@echo "  make deps           - Download Go dependencies"
	@echo ""
	@echo "Other:"
	@echo "  make test           - Run tests"
	@echo "  make fmt            - Format code"
	@echo "  make lint           - Run linter"

# Build the application
build:
	@echo "Building blogger-agent..."
	go build -o blogger-agent.exe main.go
	@echo "✅ Built: blogger-agent.exe"

# Build server (legacy)
build-server:
	@echo "Building blogger-server (legacy)..."
	go build -o blogger-server.exe server.go
	@echo "✅ Built: blogger-server.exe"

# Clean built binaries
clean:
	@echo "Cleaning build artifacts..."
	rm -f blogger-agent.exe blogger-server.exe
	rm -rf tmp/
	rm -f build-errors.log
	@echo "✅ Cleaned"

# Production runs
run-bot: build
	@echo "Starting Telegram Bot..."
	./blogger-agent.exe bot

run-web: build
	@echo "Starting Web UI + API..."
	./blogger-agent.exe web api webui

run-console: build
	@echo "Starting console mode..."
	./blogger-agent.exe console

run-api: build
	@echo "Starting API server..."
	./blogger-agent.exe web api

# Development with hot reload (requires Air)
dev: dev-bot

dev-bot:
	@echo "Starting development mode with Telegram Bot..."
	@echo "Bot is listening for messages..."
	air -c .air.bot.toml

dev-web:
	@echo "Starting development mode with Web UI..."
	@echo "URL: http://localhost:8080"
	air -c .air.web.toml

dev-console:
	@echo "Starting development mode with console..."
	air -c .air.toml

dev-api:
	@echo "Starting development mode with API..."
	@echo "API: http://localhost:8080/api"
	air -c .air.api.toml

# Install Air
install-air:
	@echo "Installing Air..."
	go install github.com/air-verse/air@latest
	@echo "✅ Air installed. Run 'make dev' to start"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy
	@echo "✅ Dependencies updated"

# Run tests
test:
	@echo "Running tests..."
	go test ./... -v

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "✅ Code formatted"

# Lint code (requires golangci-lint)
lint:
	@echo "Running linter..."
	golangci-lint run
	@echo "✅ Lint complete"

# Quick rebuild
rebuild: clean build
	@echo "✅ Rebuild complete"
