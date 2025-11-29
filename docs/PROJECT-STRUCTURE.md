# Project Structure

## Overview
Agnos Hospital Middleware System เป็นระบบ middleware สำหรับเชื่อมต่อและค้นหาข้อมูลผู้ป่วยจากหลายโรงพยาบาล ใช้สถาปัตยกรรม **Clean Architecture** แบ่งเป็น Backend (Go), Frontend (React), และ Database (PostgreSQL)

---

## Directory Structure

```
hospital_middleware_system/
├── backend/                      # Go Backend Service
│   ├── cmd/
│   │   └── main.go              # Application entry point
│   │
│   ├── internal/                # Private application code
│   │   ├── config/              # Configuration management
│   │   │   └── config.go        # Viper-based config loader
│   │   │
│   │   ├── domain/              # Domain models (entities)
│   │   │   ├── hospital.go      # Hospital entity
│   │   │   ├── patient.go       # Patient entity & search criteria
│   │   │   └── staff.go         # Staff entity & DTOs
│   │   │
│   │   ├── repository/          # Data access layer
│   │   │   ├── interfaces.go    # Repository interfaces
│   │   │   └── postgres/        # PostgreSQL implementations
│   │   │       ├── hospital_repo.go
│   │   │       ├── staff_repo.go
│   │   │       └── patient_repo.go
│   │   │
│   │   ├── service/             # Business logic layer
│   │   │   ├── auth_service.go       # JWT authentication
│   │   │   ├── staff_service.go      # Staff operations
│   │   │   ├── patient_service.go    # Patient search
│   │   │   └── *_test.go             # Unit tests
│   │   │
│   │   ├── handler/             # HTTP request handlers (controllers)
│   │   │   ├── router.go             # Route setup & DI
│   │   │   ├── response.go           # Standard response helpers
│   │   │   ├── hospital_handler.go   # Hospital endpoints
│   │   │   ├── staff_handler.go      # Staff endpoints
│   │   │   ├── patient_handler.go    # Patient endpoints
│   │   │   └── *_test.go             # Handler tests
│   │   │
│   │   ├── middleware/          # HTTP middlewares
│   │   │   ├── auth.go          # JWT validation middleware
│   │   │   ├── cors.go          # CORS configuration
│   │   │   ├── api_version.go   # API versioning
│   │   │   └── *_test.go        # Middleware tests
│   │   │
│   │   └── external/            # External API clients
│   │       └── his_client.go    # HIS (Hospital Information System) client
│   │
│   ├── pkg/                     # Public shared packages
│   │   └── database/
│   │       └── postgres.go      # PostgreSQL connection pool
│   │
│   ├── migrations/              # Database migrations
│   │   ├── 001_create_hospitals.sql
│   │   ├── 002_create_staff.sql
│   │   └── 003_create_patients.sql
│   │
│   ├── Dockerfile               # Development Docker image
│   ├── Dockerfile.prod          # Production Docker image
│   ├── go.mod                   # Go module dependencies
│   └── go.sum                   # Dependency checksums
│
├── frontend/                    # React Frontend Application
│   ├── src/
│   │   ├── components/          # Reusable UI components
│   │   │   ├── Layout.tsx            # Main layout wrapper
│   │   │   ├── PrivateRoute.tsx      # Protected route guard
│   │   │   └── ui/                   # UI primitives
│   │   │       ├── Alert.tsx
│   │   │       ├── Button.tsx
│   │   │       ├── Card.tsx
│   │   │       ├── Input.tsx
│   │   │       └── HospitalSelect.tsx
│   │   │
│   │   ├── pages/               # Page components
│   │   │   ├── LoginPage.tsx         # Login form
│   │   │   ├── RegisterPage.tsx      # Staff registration
│   │   │   └── SearchPage.tsx        # Patient search
│   │   │
│   │   ├── services/            # API integration
│   │   │   └── api.ts                # Axios-based API client
│   │   │
│   │   ├── store/               # State management
│   │   │   └── authStore.ts          # Zustand auth store
│   │   │
│   │   ├── types/               # TypeScript types
│   │   │   ├── index.ts              # Shared types
│   │   │   └── api.ts                # API response types
│   │   │
│   │   ├── hooks/               # Custom React hooks
│   │   │   └── useLoginForm.ts       # Login form logic
│   │   │
│   │   ├── utils/               # Utility functions
│   │   │   └── errorHandler.ts       # Error handling
│   │   │
│   │   ├── constants/           # Constants
│   │   │   └── hospitals.ts          # Hospital list
│   │   │
│   │   ├── config/              # App configuration
│   │   │   └── routes.tsx            # Route definitions
│   │   │
│   │   ├── App.tsx              # Root component
│   │   ├── main.tsx             # Application entry point
│   │   └── index.css            # Global styles (Tailwind)
│   │
│   ├── public/                  # Static assets
│   ├── Dockerfile               # Development Docker image
│   ├── Dockerfile.prod          # Production Docker image
│   ├── package.json             # NPM dependencies
│   ├── tsconfig.json            # TypeScript config
│   ├── vite.config.ts           # Vite bundler config
│   └── tailwind.config.js       # Tailwind CSS config
│
├── nginx/                       # Nginx reverse proxy
│   ├── nginx.conf               # Development config
│   └── nginx.prod.conf          # Production config (with gzip, caching)
│
├── docs/                        # Documentation
│   ├── PROJECT-STRUCTURE.md     # This file
│   ├── API-SPECIFICATION.md     # API documentation
│   └── ER-DIAGRAM.md            # Database schema
│
├── .context/                    # Development context files
│   └── 01-INFRASTRUCTURE.md
│
├── docker-compose.yml           # Development environment
├── docker-compose.prod.yml      # Production environment
├── .env.example                 # Development env template
├── .env.prod.example            # Production env template
├── README.md                    # Main documentation
├── DEPLOYMENT.md                # Deployment guide
└── CLAUDE.md                    # Claude Code guidance
```

---

## Architecture Layers

### 1. Backend Architecture (Clean Architecture)

```
┌─────────────────────────────────────────────────────┐
│                   HTTP Layer                        │
│  (Gin Router + Handlers + Middleware)               │
└────────────────┬────────────────────────────────────┘
                 │
┌────────────────▼────────────────────────────────────┐
│                Service Layer                        │
│  (Business Logic + Validation + JWT)                │
└────────────────┬────────────────────────────────────┘
                 │
┌────────────────▼────────────────────────────────────┐
│              Repository Layer                       │
│  (Database Access + Queries)                        │
└────────────────┬────────────────────────────────────┘
                 │
┌────────────────▼────────────────────────────────────┐
│                 Database                            │
│  (PostgreSQL 16)                                    │
└─────────────────────────────────────────────────────┘
```

**Layer Responsibilities:**

- **Handler Layer** (`internal/handler/`)
  - HTTP request/response handling
  - Input validation (binding)
  - Error mapping to HTTP status codes
  - Response formatting

- **Service Layer** (`internal/service/`)
  - Business logic implementation
  - JWT token generation & validation
  - Password hashing (bcrypt)
  - Cross-entity operations
  - External API orchestration

- **Repository Layer** (`internal/repository/`)
  - Database CRUD operations
  - SQL query execution
  - Data mapping (DB ↔ Domain models)
  - Transaction management

- **Domain Layer** (`internal/domain/`)
  - Entity definitions (struct)
  - DTOs (Data Transfer Objects)
  - Domain validation logic

### 2. Frontend Architecture

```
┌─────────────────────────────────────────────────────┐
│                    Pages                            │
│  (LoginPage, RegisterPage, SearchPage)              │
└────────────────┬────────────────────────────────────┘
                 │
┌────────────────▼────────────────────────────────────┐
│                Components                           │
│  (Layout, UI Components, Forms)                     │
└────────────────┬────────────────────────────────────┘
                 │
┌────────────────▼────────────────────────────────────┐
│            Services & Store                         │
│  (API Client, Zustand Auth Store)                   │
└────────────────┬────────────────────────────────────┘
                 │
┌────────────────▼────────────────────────────────────┐
│                Backend API                          │
│  (via Axios with JWT interceptors)                  │
└─────────────────────────────────────────────────────┘
```

**Component Hierarchy:**

```
App.tsx
├── Layout.tsx (Header + Sidebar)
│   ├── LoginPage.tsx
│   ├── RegisterPage.tsx
│   └── PrivateRoute
│       └── SearchPage.tsx
│           ├── HospitalSelect
│           ├── Input (search fields)
│           ├── Button (search action)
│           └── Card (results)
```

---

## Key Design Patterns

### 1. Dependency Injection (DI)

Handler → Service → Repository ผ่าน constructor injection:

```go
// router.go
hospitalRepo := postgres.NewHospitalRepository(db)
staffRepo := postgres.NewStaffRepository(db)

authService := service.NewAuthService(cfg.JWT.Secret, cfg.JWT.ExpiresIn)
staffService := service.NewStaffService(staffRepo, hospitalRepo, authService)

staffHandler := NewStaffHandler(staffService)
```

### 2. Repository Pattern

Interface ใน `repository/interfaces.go`:
```go
type StaffRepository interface {
    Create(ctx context.Context, staff *domain.Staff) error
    FindByUsername(ctx context.Context, username string) (*domain.Staff, error)
    // ...
}
```

Implementation ใน `repository/postgres/staff_repo.go`

### 3. Service Layer Pattern

ทุก business logic อยู่ใน Service Layer:
- Password hashing
- JWT generation
- Validation
- External API calls

### 4. Middleware Chain

```go
router.Use(middleware.CORS())
protected.Use(middleware.JWTAuth(jwtSecret))
```

---

## Technology Stack

### Backend
- **Language**: Go 1.24
- **Framework**: Gin (HTTP router)
- **Database**: PostgreSQL 16 + pgx/v5 driver
- **Auth**: JWT (golang-jwt/jwt/v5)
- **Password**: bcrypt (golang.org/x/crypto)
- **Config**: Viper (spf13/viper)

### Frontend
- **Language**: TypeScript 5.x
- **Framework**: React 19
- **Build Tool**: Vite
- **Styling**: Tailwind CSS v4
- **State**: Zustand
- **HTTP**: Axios
- **Routing**: React Router v7
- **Icons**: Lucide React

### Infrastructure
- **Reverse Proxy**: Nginx
- **Container**: Docker + Docker Compose
- **Database**: PostgreSQL 16 Alpine

---

## Configuration Management

### Backend Config (`internal/config/config.go`)

```go
type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    JWT      JWTConfig
}
```

Loaded from environment variables via Viper.

### Frontend Config

Environment variables ผ่าน Vite:
```typescript
const API_URL = import.meta.env.VITE_API_URL
```

---

## Testing Structure

### Backend Tests

```
internal/
├── service/
│   ├── auth_service_test.go      # JWT, password hashing
│   ├── staff_service_test.go     # Login, registration
│   └── patient_service_test.go   # Search logic
├── handler/
│   ├── staff_handler_test.go
│   ├── patient_handler_test.go
│   └── hospital_handler_test.go
└── middleware/
    └── auth_test.go               # JWT middleware
```

Run tests:
```bash
go test ./...                      # All tests
go test ./internal/service -v     # Service tests only
go test -cover ./...              # With coverage
```

### Frontend Tests (TODO)

แนะนำให้ใช้:
- **Unit**: Vitest
- **E2E**: Playwright/Cypress

---

## Database Migrations

อยู่ใน `backend/migrations/`, รันอัตโนมัติเมื่อ PostgreSQL container start:

```yaml
# docker-compose.yml
postgres:
  volumes:
    - ./backend/migrations:/docker-entrypoint-initdb.d:ro
```

Migration files รันตามลำดับ:
1. `001_create_hospitals.sql` - สร้าง hospitals table + seed data
2. `002_create_staff.sql` - สร้าง staff table + triggers
3. `003_create_patients.sql` - สร้าง patients table + indexes + sample data

---

## API Versioning

ใช้ URL-based versioning:

```
/api/v1/staff/login
/api/v1/patient/search
```

Middleware: `internal/middleware/api_version.go`

---

## Environment Modes

### Development Mode
- File: `docker-compose.yml`
- Frontend: Vite dev server (hot reload)
- Backend: Go with debug mode
- Database: Local PostgreSQL

### Production Mode
- File: `docker-compose.prod.yml`
- Frontend: Static build + Nginx
- Backend: Compiled binary (stripped)
- Database: Optimized PostgreSQL settings

---

## Important Files

| File | Purpose |
|------|---------|
| `backend/cmd/main.go` | Application entry point |
| `backend/internal/handler/router.go` | Route configuration + DI setup |
| `frontend/src/App.tsx` | Frontend root component |
| `frontend/src/services/api.ts` | API client with JWT interceptor |
| `nginx/nginx.conf` | Reverse proxy configuration |
| `.env.example` | Environment variables template |

---

## Next Steps

1. Read [API-SPECIFICATION.md](./API-SPECIFICATION.md) for API details
2. Read [ER-DIAGRAM.md](./ER-DIAGRAM.md) for database schema
3. Read [DEPLOYMENT.md](../DEPLOYMENT.md) for deployment guide
