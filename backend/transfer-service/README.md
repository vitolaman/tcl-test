# Transfer Service

A microservice for handling pallet transfers in a Cold Storage WMS system.

## Architecture

This service follows clean architecture principles with the following layers:
- **Handler**: HTTP/REST endpoints (Gin framework)
- **Service**: Business logic and validation
- **Repository**: Data persistence layer
- **Models**: Domain entities and DTOs

## Features

- Create transfer requests with idempotency support
- Accept/approve transfers (supervisor role)
- Complete transfers
- View transfer details and timeline
- Event publishing via outbox pattern
- Location capacity validation
- Structured logging and observability hooks

## API Endpoints

- `POST /transfers` - Create a new transfer request (any authenticated user)
- `POST /transfers/{id}/accept` - Accept a transfer request (supervisor role required)
- `POST /transfers/{id}/complete` - Complete a transfer (any authenticated user)
- `GET /transfers/{id}` - Get transfer details (any authenticated user)
- `POST /dev/flush-outbox` - Development endpoint to flush outbox events

## Authentication & Authorization

The API uses Bearer token authentication with role-based access control (RBAC):

### Roles:
- **operator**: Can create transfers, complete transfers, and view transfer details
- **supervisor**: Can do everything operators can do, plus accept/approve transfer requests

### Development Tokens:
- `Bearer operator-token` - Sets role to "operator"
- `Bearer supervisor-token` - Sets role to "supervisor"
- Any other token defaults to "operator" role

### Example Usage:
```bash
# Create transfer (operator or supervisor)
curl -X POST http://localhost:8080/transfers \
  -H "Authorization: Bearer operator-token" \
  -H "Content-Type: application/json" \
  -d '{"pallet_id":"PLT-123","from_location":"RACK-A-01","to_location":"RACK-B-01"}'

# Accept transfer (supervisor only)
curl -X POST http://localhost:8080/transfers/TRF-2025-123456/accept \
  -H "Authorization: Bearer supervisor-token"

# Complete transfer (operator or supervisor)
curl -X POST http://localhost:8080/transfers/TRF-2025-123456/complete \
  -H "Authorization: Bearer operator-token"
```

## Running the Service

### Prerequisites
- Go 1.21+
- PostgreSQL database

### Local Development

1. Run database migrations:
```bash
go run cmd/migrate/main.go
```

2. Start the service:
```bash
go run cmd/server/main.go
```

The service will start on port 8080 by default.

### Configuration

Environment variables:
- `DATABASE_URL` - PostgreSQL connection string
- `PORT` - Server port (default: 8080)
- `LOG_LEVEL` - Logging level (default: info)
- `ENABLE_CAPACITY_VALIDATION` - Enable/disable location capacity validation (default: true)

### API Documentation

Swagger UI available at: http://localhost:8080/swagger/index.html

To regenerate API documentation:
```bash
make docs
```

Or manually:
```bash
swag init -g cmd/server/main.go -o docs/
```

### Testing

Run unit tests:
```bash
go test ./...
```

## Project Structure

```
.
├── cmd/
│   ├── server/          # Main application
│   └── migrate/         # Database migrations
├── internal/
│   ├── config/          # Configuration
│   ├── domain/          # Domain entities
│   ├── handler/         # HTTP handlers
│   ├── repository/      # Data access layer
│   ├── service/         # Business logic
│   └── middleware/      # HTTP middleware
├── migrations/          # SQL migration files
├── docs/               # Generated API docs
└── docker-compose.yml  # Local development setup
```