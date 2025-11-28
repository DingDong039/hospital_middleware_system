# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Always use context7 when I need code generation, setup or configuration steps, or
library/API documentation. This means you should automatically use the Context7 MCP
tools to resolve library id and get library docs without me having to explicitly ask.

## Project Overview

Hospital Middleware System - A full-stack healthcare middleware for searching patient records across multiple hospitals using Go backend, React frontend, and PostgreSQL database.

## Development Commands

### Docker (Recommended)

```bash
# Development environment
docker-compose up --build
docker-compose down
docker-compose down -v  # Clean all volumes

# Production environment
docker-compose -f docker-compose.prod.yml up -d --build
docker-compose -f docker-compose.prod.yml down

# View logs
docker-compose logs -f backend
docker-compose logs -f frontend
docker-compose logs -f postgres
```

### Backend (Go)

```bash
cd backend

# Run tests
go test ./...                              # All tests
go test ./internal/service -v              # Service layer only
go test ./internal/handler -v              # Handler layer only
go test -run TestLogin ./internal/service  # Single test

# Run with coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run locally (requires PostgreSQL running)
go run cmd/main.go

# Build
go build -o bin/server cmd/main.go

# Format & lint
go fmt ./...
go vet ./...
```

### Frontend (React)

```bash
cd frontend

# Development
npm install
npm run dev      # Start dev server on :5173

# Build & preview
npm run build
npm run preview

# Type checking
npm run lint
```

### Database

```bash
# Connect to PostgreSQL
docker exec -it agnos-postgres psql -U agnos_hms -d hospital_middleware

# Backup
docker exec agnos-postgres pg_dump -U agnos_hms hospital_middleware > backup.sql

# Restore
docker exec -i agnos-postgres psql -U agnos_hms hospital_middleware < backup.sql
```

## Architecture

### Clean Architecture Pattern

The backend follows strict layer separation:

```
Handler Layer (HTTP)
    ↓ calls
Service Layer (Business Logic)
    ↓ calls
Repository Layer (Data Access)
    ↓ queries
Database (PostgreSQL)
```

**Critical Rules:**
- Handlers NEVER call repositories directly
- Repositories NEVER contain business logic
- Services orchestrate business operations and can call multiple repositories
- Domain models are shared across all layers

### Key Architectural Patterns

1. **Dependency Injection**: All dependencies are injected through constructors in `internal/handler/router.go:NewRouter()`

2. **Repository Pattern**: All database operations go through repository interfaces defined in `internal/repository/interfaces.go`

3. **Service Layer Pattern**:
   - `AuthService`: JWT generation/validation, password hashing
   - `StaffService`: Staff operations (login, registration)
   - `PatientService`: Patient search with external HIS integration

4. **Standard Response Format**: All API responses use helpers in `internal/handler/response.go`:
   - `Success(c, status, message, data)`
   - `Error(c, status, code, message)`
   - `ValidationError(c, message)`

### Database Schema

Three main tables with 1:N relationships from hospitals:

- **hospitals**: Hospital registry (id, code, name_th, name_en)
- **staff**: Staff members (id, hospital_id, username, password_hash, role)
- **patients**: Patient records (id, hospital_id, patient_hn, national_id, names)

**Important Indexes**:
- Composite indexes on `(hospital_id, national_id)`, `(hospital_id, first_name_th, last_name_th)` for fast search
- Unique constraint on `(hospital_id, patient_hn)`

Migrations run automatically via Docker entrypoint in `backend/migrations/`

## Authentication Flow

1. Staff registers via `POST /api/v1/staff/create` with hospital_code
2. Login via `POST /api/v1/staff/login` returns JWT token (24h expiry)
3. Token includes claims: `staff_id`, `hospital_id`, `username`
4. Protected routes use `middleware.JWTAuth()` which validates token and sets context values
5. Handlers extract `hospital_id` from context to scope all queries

**Password Security**: Bcrypt with default cost (10) - NEVER store plaintext passwords

## Important Implementation Details

### API Versioning
All routes are prefixed with `/api/v1` (middleware: `internal/middleware/api_version.go`)

### Patient Search Logic
Located in `internal/service/patient_service.go`:

1. Search local database first using provided criteria
2. If no results AND has national_id or passport_id:
   - Call external HIS API via `internal/external/his_client.go`
   - Sync results to local database
   - Return combined results

Search supports: national_id, passport_id, name (Thai/English), DOB, phone, email

### Error Handling Pattern

Services return domain errors:
```go
var (
    ErrInvalidCredentials = errors.New("invalid credentials")
    ErrUsernameExists     = errors.New("username exists")
)
```

Handlers map to HTTP status codes using `errors.Is()`:
```go
switch {
case errors.Is(err, service.ErrInvalidCredentials):
    Error(c, http.StatusUnauthorized, ErrCodeInvalidCreds, "...")
}
```

### CORS Configuration
Development: Allow all origins (`*`)
Production: Configure specific domains in `internal/middleware/cors.go`

## Environment Variables

**Required for all environments:**
- `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`
- `JWT_SECRET` (64+ chars for production, use `openssl rand -base64 64`)
- `SERVER_PORT`, `GIN_MODE`

**Mode-specific:**
- Development: `GIN_MODE=debug`, `POSTGRES_SSL_MODE=disable`
- Production: `GIN_MODE=release`, `POSTGRES_SSL_MODE=require`

Copy `.env.example` to `.env` and customize. NEVER commit `.env` to git.

## Testing Strategy

Tests use Go's standard testing library with table-driven tests:

```go
tests := []struct {
    name    string
    input   X
    want    Y
    wantErr bool
}{
    // test cases
}
```

**Current Coverage:**
- ✅ `service/auth_service_test.go`: JWT, password hashing
- ✅ `service/staff_service_test.go`: Login flow, registration, validation
- ✅ `service/patient_service_test.go`: Search scenarios
- ✅ `handler/*_test.go`: HTTP request/response handling
- ✅ `middleware/auth_test.go`: JWT middleware

**No mocking** - Tests use in-memory implementations or test databases

## Common Tasks

### Adding a New API Endpoint

1. Define domain model/DTO in `internal/domain/`
2. Add repository method interface in `internal/repository/interfaces.go`
3. Implement repository in `internal/repository/postgres/`
4. Create service method in `internal/service/`
5. Add handler method in `internal/handler/`
6. Register route in `internal/handler/router.go:SetupRoutes()`
7. Write tests for service and handler

### Adding Database Migration

1. Create `backend/migrations/00X_description.sql`
2. Migrations run automatically on container start (alphabetical order)
3. For manual migration: `docker exec -i agnos-postgres psql -U agnos_hms -d hospital_middleware < migration.sql`

### Modifying Authentication

JWT logic in `internal/service/auth_service.go`
Middleware in `internal/middleware/auth.go`

Claims structure:
```go
type JWTClaims struct {
    StaffID    string
    HospitalID string
    Username   string
    jwt.RegisteredClaims
}
```

## Production Deployment Differences

1. **Frontend**: Vite dev server → Static build served by Nginx
2. **Backend**: Full binary → Stripped binary (`-ldflags="-s -w"`)
3. **React Strict Mode**: Enabled (dev) → Disabled (prod) to prevent double API calls
4. **Rate Limiting**: None → Nginx rate limits (10 req/s API, 5 req/m login)
5. **Database**: Tuned PostgreSQL settings in `docker-compose.prod.yml`

## File Naming Conventions

- Handlers: `{entity}_handler.go`, `{entity}_handler_test.go`
- Services: `{entity}_service.go`, `{entity}_service_test.go`
- Repositories: `{entity}_repo.go`
- Domain models: `{entity}.go` (singular)

## Common Pitfalls

1. **Hospital ID Scoping**: Always filter queries by `hospital_id` from JWT claims, never trust client input
2. **Password Handling**: Use `AuthService.HashPassword()` - never store raw passwords
3. **JWT Secret**: Must match between config and middleware
4. **Database Connections**: Use connection pool (`pgxpool`), not individual connections
5. **Error Messages**: Don't leak internal details (e.g., "user not found" vs "invalid credentials")
6. **SQL Injection**: Always use parameterized queries - pgx driver handles this

## Documentation Structure

- `README.md`: Getting started, deployment
- `docs/PROJECT-STRUCTURE.md`: Detailed architecture
- `docs/API-SPECIFICATION.md`: All endpoints with examples
- `docs/ER-DIAGRAM.md`: Database schema
- `DEPLOYMENT.md`: Production setup guide

## Technology Choices

- **Go 1.24**: Backend language
- **Gin**: HTTP framework (fast, minimal)
- **pgx/v5**: PostgreSQL driver (better than database/sql)
- **JWT**: Stateless authentication
- **bcrypt**: Password hashing
- **React 19**: Frontend framework
- **Zustand**: State management (simpler than Redux)
- **Vite**: Build tool (faster than webpack)
- **Tailwind CSS v4**: Styling

## When Making Changes

1. Read relevant test files to understand expected behavior
2. Follow existing patterns (don't introduce new architectures)
3. Update tests when modifying business logic
4. Use same error handling pattern as existing code
5. Respect layer boundaries (Handler → Service → Repository)
6. Document complex business logic with comments
