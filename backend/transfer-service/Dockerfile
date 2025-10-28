# Build stage
FROM golang:1.20-alpine AS builder

WORKDIR /app

# Install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o bin/server cmd/server/main.go
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o bin/migrate cmd/migrate/main.go

# Runtime stage
FROM alpine:latest

# Install required packages
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy built binaries
COPY --from=builder /app/bin/server .
COPY --from=builder /app/bin/migrate .

# Copy migrations
COPY --from=builder /app/migrations ./migrations

# Expose port
EXPOSE 8080

# Run migrations and start server
CMD ["./server"]