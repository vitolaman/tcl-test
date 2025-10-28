.PHONY: build run test clean migrate dev docker-build docker-run

# Build the application
build:
	go build -o bin/server cmd/server/main.go
	go build -o bin/migrate cmd/migrate/main.go

# Run the server in development mode
run:
	go run cmd/server/main.go

# Run database migrations
migrate:
	go run cmd/migrate/main.go

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f *.db
	rm -f coverage.out coverage.html

# Run in development mode (migrate + run)
dev: migrate run

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Install dependencies
deps:
	go mod download

# Build Docker image
docker-build:
	docker build -t transfer-service .

# Run with Docker Compose
docker-run:
	docker-compose up --build

# Stop Docker Compose
docker-stop:
	docker-compose down

# Generate API documentation
docs:
	swag init -g cmd/server/main.go -o docs/

# Install development tools
install-tools:
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Generate docs and run server
dev-with-docs: docs dev