# Phase 3: Backend Core Setup

## 🎯 Goal
สร้าง Go project structure พร้อม configuration, database connection, และ base utilities

## 📋 Tasks

### Task 3.1: Initialize Go Module
```bash
go mod init github.com/yourusername/agnos-hospital
```

### Task 3.2: Install Dependencies
```go
// Core
github.com/gin-gonic/gin           // Web framework
github.com/jackc/pgx/v5            // PostgreSQL driver
github.com/golang-jwt/jwt/v5       // JWT authentication

// Utilities
github.com/spf13/viper             // Configuration
github.com/go-playground/validator/v10  // Validation
golang.org/x/crypto                // Password hashing

// Development
github.com/stretchr/testify        // Testing
github.com/golang/mock             // Mocking
```

### Task 3.3: Create Configuration
```go
// internal/config/config.go
type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    JWT      JWTConfig
}

type ServerConfig struct {
    Port    string
    Mode    string // debug, release
}

type DatabaseConfig struct {
    Host     string
    Port     string
    User     string
    Password string
    DBName   string
    SSLMode  string
}

type JWTConfig struct {
    Secret    string
    ExpiresIn time.Duration
}
```

### Task 3.4: Database Connection
```go
// pkg/database/postgres.go
func NewPostgresConnection(cfg *config.DatabaseConfig) (*pgxpool.Pool, error)
```

### Task 3.5: Base Response Structure
```go
// internal/handler/response.go
type Response struct {
    Success bool        `json:"success"`
    Message string      `json:"message,omitempty"`
    Data    interface{} `json:"data,omitempty"`
    Error   *ErrorInfo  `json:"error,omitempty"`
}

type ErrorInfo struct {
    Code    string `json:"code"`
    Message string `json:"message"`
}
```

## 🔧 Directory Structure

```
backend/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration loading
│   ├── domain/                  # Domain entities (no dependencies)
│   │   ├── hospital.go
│   │   ├── staff.go
│   │   └── patient.go
│   ├── repository/              # Data access interfaces & implementations
│   │   ├── interfaces.go
│   │   └── postgres/
│   │       ├── staff_repo.go
│   │       ├── patient_repo.go
│   │       └── hospital_repo.go
│   ├── service/                 # Business logic
│   ├── handler/                 # HTTP handlers
│   │   └── response.go
│   └── middleware/              # HTTP middleware
│       ├── auth.go
│       └── cors.go
├── pkg/                         # Shared packages
│   └── database/
│       └── postgres.go
├── docs/
│   └── VALIDATOR-GUIDE.md       # Validation guidelines
└── migrations/
```

## 🤖 AI Prompt

```
สร้าง Go Backend Core สำหรับ Hospital Middleware:

Requirements:
1. Project structure ตาม Clean Architecture
2. Configuration loading with Viper (env + yaml)
3. PostgreSQL connection pool with pgx/v5
4. Base response structure for consistent API responses
5. Custom error types
6. Health check endpoint

Packages to use:
- gin-gonic/gin
- jackc/pgx/v5
- spf13/viper
- go-playground/validator/v10

Principles:
- Dependency Injection ผ่าน constructor
- Interface-based design for testability
- Configuration from environment variables
- Graceful shutdown handling

สร้างไฟล์:
1. cmd/server/main.go - entry point
2. internal/config/config.go - configuration
3. pkg/database/postgres.go - DB connection
4. internal/handler/response.go - response helpers
5. internal/middleware/cors.go - CORS middleware
```

## ✅ Acceptance Criteria

1. `go build ./...` สำเร็จ
2. `go run cmd/server/main.go` start server ได้
3. `/api/health` return `{"success": true, "data": {"status": "ok"}}`
4. Configuration load จาก environment variables
5. Database connection pool ทำงานได้

## 📝 Code Examples

### main.go
```go
package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/gin-gonic/gin"
)

func main() {
    // Load config
    cfg := config.Load()
    
    // Setup database
    db, err := database.NewPostgresPool(cfg.Database)
    if err != nil {
        log.Fatal("Failed to connect database:", err)
    }
    defer db.Close()
    
    // Setup router
    router := setupRouter(cfg, db)
    
    // Start server with graceful shutdown
    srv := &http.Server{
        Addr:    ":" + cfg.Server.Port,
        Handler: router,
    }
    
    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal("Server error:", err)
        }
    }()
    
    // Wait for interrupt signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    
    // Graceful shutdown
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    if err := srv.Shutdown(ctx); err != nil {
        log.Fatal("Server forced to shutdown:", err)
    }
    
    log.Println("Server exited")
}
```
