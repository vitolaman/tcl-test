# Cold Storage WMS - Technical Assessment

Sistem Warehouse Management System (WMS) untuk Cold Storage dengan fitur transfer palet dan monitoring suhu real-time.

## 🚀 Cara Menjalankan Aplikasi

### Prerequisites
- Go 1.21+
- Node.js 16+
- PostgreSQL (atau Docker untuk development)
- Docker & Docker Compose (opsional)

### 1. Menjalankan Backend (Transfer Service)

#### Menggunakan Docker Compose (Recommended)
```bash
cd backend/transfer-service
docker-compose up --build
```

#### Manual Setup
```bash
cd backend/transfer-service

# Setup environment variables (buat file .env)
export DATABASE_URL="postgres://user:password@localhost:5432/transfer_db?sslmode=disable"
export PORT=8080
export LOG_LEVEL=info

# Jalankan migrasi database
go run cmd/migrate/main.go

# Jalankan server
go run cmd/server/main.go
```

Backend akan berjalan di: `http://localhost:8080`

**API Endpoints:**
- `POST /transfers` - Buat transfer request
- `POST /transfers/{id}/accept` - Accept transfer (supervisor only)
- `POST /transfers/{id}/complete` - Complete transfer
- `GET /transfers/{id}` - Lihat detail transfer
- Swagger UI: `http://localhost:8080/swagger/index.html`

### 2. Menjalankan Frontend

```bash
cd frontend

# Install dependencies
npm install

# Jalankan development server
npm start
```

Frontend akan berjalan di: `http://localhost:3000`

#### Atau menggunakan batch file (Windows)
```bash
cd frontend
start.bat
```

### 3. Authentication untuk Testing

Backend menggunakan mock authentication tokens:
- `Bearer operator-token` - Role: operator
- `Bearer supervisor-token` - Role: supervisor

**Example cURL:**
```bash
# Create transfer (operator/supervisor)
curl -X POST http://localhost:8080/transfers \
  -H "Authorization: Bearer operator-token" \
  -H "Content-Type: application/json" \
  -d '{"pallet_id":"PLT-123","from_location":"RACK-A-01","to_location":"RACK-B-01"}'

# Accept transfer (supervisor only)
curl -X POST http://localhost:8080/transfers/TRF-2025-123456/accept \
  -H "Authorization: Bearer supervisor-token"
```

## 🏗️ Arsitektur Singkat

### High-Level Architecture
```
Frontend (React) → API Gateway → Transfer Service (Go) → PostgreSQL
                                      ↓
                               Message Broker (Event Publishing)
```

### Backend Architecture (Clean Architecture)
```
├── Handler Layer    # HTTP endpoints (Gin framework)
├── Service Layer    # Business logic & validation
├── Repository Layer # Data persistence
└── Domain Layer     # Entities & DTOs
```

### Frontend Architecture
```
├── Pages/           # Route-level components
├── Components/      # Reusable UI components
├── Hooks/          # Custom React hooks (useApi, usePoll)
├── Types/          # TypeScript definitions
└── Utils/          # Constants & utilities
```

### Key Features Implemented

**Backend:**
- ✅ CRUD operations untuk transfer palet
- ✅ Role-based access control (RBAC)
- ✅ Idempotency support
- ✅ Event publishing dengan Outbox pattern
- ✅ Location capacity validation
- ✅ Structured logging & observability hooks
- ✅ Swagger API documentation

**Frontend:**
- ✅ Transfer management dengan timeline
- ✅ Temperature monitoring dashboard
- ✅ Real-time polling untuk status updates
- ✅ Role-based UI (operator vs supervisor)
- ✅ Error handling & loading states
- ✅ Responsive design

## ⚖️ Trade-offs & Decisions

### ✅ Yang Diprioritaskan (MVP)

1. **Rapid Development**
   - Mock authentication untuk quick testing
   - In-memory data untuk temperature alerts
   - Single service approach (vs microservices)

2. **Clean Architecture**
   - Separation of concerns dengan layers
   - Dependency injection pattern
   - Testable business logic

3. **Developer Experience**
   - Comprehensive API documentation
   - Docker compose untuk easy setup
   - Type safety dengan TypeScript

4. **Reliability Foundation**
   - Database transactions
   - Idempotency keys
   - Structured error handling

### 🔄 Simplifications (Time Constraint)

1. **Authentication & Security**
   - **Current:** Mock JWT tokens
   - **Production:** OAuth2/OIDC dengan proper user management

2. **Data Storage**
   - **Current:** Single PostgreSQL database
   - **Production:** Separate databases per service

3. **Message Broker**
   - **Current:** Outbox pattern tanpa actual message broker
   - **Production:** RabbitMQ/NATS untuk event streaming

4. **Frontend State Management**
   - **Current:** Local component state
   - **Production:** Redux Toolkit atau Zustand

5. **Testing**
   - **Current:** Basic unit tests
   - **Production:** Comprehensive test coverage (unit/integration/e2e)

6. **Monitoring**
   - **Current:** Basic logging
   - **Production:** OpenTelemetry, Prometheus, Grafana

### 🚀 Production Enhancements

1. **Scalability**
   - Microservices architecture
   - Load balancing & horizontal scaling
   - Caching layer (Redis)

2. **Security**
   - Proper JWT with refresh tokens
   - API rate limiting
   - Input validation & sanitization
   - SQL injection protection

3. **Reliability**
   - Circuit breaker pattern
   - Retry mechanisms
   - Health checks & readiness probes
   - Database connection pooling

4. **Performance**
   - API response caching
   - Database query optimization
   - CDN untuk static assets
   - Code splitting pada frontend

5. **Observability**
   - Distributed tracing
   - Metrics & alerting
   - Log aggregation
   - Performance monitoring

## 🛠️ Tech Stack

**Backend:**
- Go 1.21 dengan Gin framework
- PostgreSQL database
- Swagger untuk API documentation
- Docker untuk containerization

**Frontend:**
- React 18 dengan TypeScript
- React Router untuk navigation
- Custom hooks untuk API calls
- CSS3 dengan responsive design

---
