# 🚀 Go REST API — Production-Ready Starter

> Untuk developer berpengalaman JavaScript yang baru belajar Go

---

## 📋 Daftar Isi

1. [Filosofi & Perbandingan JS vs Go](#1-filosofi--perbandingan-js-vs-go)
2. [Struktur Project](#2-struktur-project)
3. [Setup Awal & Dependency](#3-setup-awal--dependency)
4. [Konfigurasi & Environment](#4-konfigurasi--environment)
5. [Database & Migrasi](#5-database--migrasi)
6. [Domain Layer (Model)](#6-domain-layer-model)
7. [Repository Layer (Database)](#7-repository-layer-database)
8. [Service Layer (Business Logic)](#8-service-layer-business-logic)
9. [Handler Layer (HTTP)](#9-handler-layer-http)
10. [Authentication & Authorization](#10-authentication--authorization)
11. [Middleware](#11-middleware)
12. [Pagination & Filter](#12-pagination--filter)
13. [Validation & Error Handling](#13-validation--error-handling)
14. [Testing Lengkap (TDD)](#14-testing-lengkap-tdd)
15. [Logging & Observability](#15-logging--observability)
16. [Docker & Deployment](#16-docker--deployment)
17. [Makefile & Scripts](#17-makefile--scripts)

---

## 1. Filosofi & Perbandingan JS vs Go

### Konsep Kunci

| Konsep           | JavaScript/Node.js         | Go                                                      |
| ---------------- | -------------------------- | ------------------------------------------------------- |
| Runtime          | Event loop, async          | Goroutines, sync by default                             |
| Error handling   | try/catch, Promise.reject  | Multiple return values `(value, error)`                 |
| Null             | `null`, `undefined`        | `nil`, zero values                                      |
| Types            | Dynamic (TS = optional)    | Static, strict                                          |
| Package manager  | npm/yarn                   | Go modules (`go.mod`)                                   |
| Interface        | Duck typing / TS interface | Implicit interface (kalau method cocok, auto implement) |
| HTTP Framework   | Express, Fastify           | stdlib `net/http`, Gin, Chi, Echo                       |
| ORM              | Prisma, Sequelize          | GORM, sqlx, pgx (raw)                                   |
| Environment vars | dotenv                     | os.Getenv, viper                                        |
| Testing          | Jest, Vitest               | `testing` package (built-in)                            |

### Pola TDD di Go

```
RED   → Tulis test yang GAGAL dulu
GREEN → Tulis kode minimal supaya test LULUS
REFACTOR → Perbaiki kode tanpa ubah behavior
```

> **Aturan emas TDD:** Jangan tulis satu baris kode production sebelum ada test yang gagal.

---

## 2. Struktur Project

```
myapp/
├── cmd/
│   └── api/
│       └── main.go                  # Entry point
├── internal/                        # Kode privat (tidak bisa diimport dari luar)
│   ├── config/
│   │   └── config.go                # Load env & konfigurasi app
│   ├── domain/                      # Pure Go structs (model + interface)
│   │   ├── user.go
│   │   ├── post.go
│   │   └── errors.go                # Custom domain errors
│   ├── repository/                  # Implementasi akses database
│   │   ├── postgres/
│   │   │   ├── user_repository.go
│   │   │   ├── user_repository_test.go
│   │   │   └── post_repository.go
│   │   └── mock/                    # Mock untuk testing
│   │       └── user_repository_mock.go
│   ├── service/                     # Business logic
│   │   ├── user_service.go
│   │   ├── user_service_test.go
│   │   └── auth_service.go
│   ├── handler/                     # HTTP handler (controller)
│   │   ├── user_handler.go
│   │   ├── user_handler_test.go
│   │   └── auth_handler.go
│   ├── middleware/
│   │   ├── auth.go                  # JWT middleware
│   │   ├── logger.go
│   │   └── ratelimit.go
│   └── server/
│       └── server.go                # Setup router & server
├── pkg/                             # Kode yang boleh diimport dari luar
│   ├── validator/
│   │   └── validator.go
│   ├── pagination/
│   │   └── pagination.go
│   ├── response/
│   │   └── response.go              # Standard JSON response
│   ├── password/
│   │   └── password.go              # Bcrypt helpers
│   └── token/
│       └── jwt.go                   # JWT helpers
├── migrations/                      # SQL migration files
│   ├── 000001_create_users_table.up.sql
│   ├── 000001_create_users_table.down.sql
│   ├── 000002_create_posts_table.up.sql
│   └── 000002_create_posts_table.down.sql
├── docker/
│   ├── Dockerfile
│   └── docker-compose.yml
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── Makefile
```

> **Analogi JS:** `internal/` = modul private, `pkg/` = modul yang di-export. `cmd/` = entrypoint seperti `src/index.js`.

---

## 3. Setup Awal & Dependency

### Inisialisasi Project

```bash
# Buat folder project
mkdir myapp && cd myapp

# Inisialisasi Go module (seperti npm init)
go mod init github.com/yourusername/myapp

# Buat struktur folder
mkdir -p cmd/api internal/{config,domain,repository/postgres,repository/mock,service,handler,middleware,server} pkg/{validator,pagination,response,password,token} migrations docker
```

### Install Dependencies

```bash
# HTTP Router
go get github.com/go-chi/chi/v5
go get github.com/go-chi/chi/v5/middleware

# Database
go get github.com/jackc/pgx/v5
go get github.com/jackc/pgx/v5/stdlib

# Migration
go get -tool github.com/golang-migrate/migrate/v4/cmd/migrate
go get github.com/golang-migrate/migrate/v4/database/postgres
go get github.com/golang-migrate/migrate/v4/source/file

# Validation
go get github.com/go-playground/validator/v10

# JWT
go get github.com/golang-jwt/jwt/v5

# Password hashing
go get golang.org/x/crypto

# Config/env
go get github.com/joho/godotenv
go get github.com/spf13/viper

# Logging
go get go.uber.org/zap

# Testing utilities
go get github.com/stretchr/testify
go get github.com/stretchr/mock/v2

# Test database (untuk integration test)
go get github.com/ory/dockertest/v3

# UUID
go get github.com/google/uuid
```

### `go.mod` Setelah Setup

```go
module github.com/yourusername/myapp

go 1.22

require (
    github.com/go-chi/chi/v5 v5.1.0
    github.com/go-playground/validator/v10 v10.22.0
    github.com/golang-jwt/jwt/v5 v5.2.1
    github.com/golang-migrate/migrate/v4 v4.17.1
    github.com/google/uuid v1.6.0
    github.com/jackc/pgx/v5 v5.6.0
    github.com/joho/godotenv v1.5.1
    github.com/ory/dockertest/v3 v3.11.0
    github.com/stretchr/testify v1.9.0
    go.uber.org/zap v1.27.0
    golang.org/x/crypto v0.26.0
)
```

---

## 4. Konfigurasi & Environment

### `.env.example`

```env
# Application
APP_ENV=development
APP_PORT=8080
APP_NAME=myapp

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=secret
DB_NAME=myapp_db
DB_SSL_MODE=disable
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=5m

# JWT
JWT_SECRET=your-super-secret-key-change-in-production
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=7d

# Rate limiting
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=1m
```

### `internal/config/config.go`

```go
package config

import (
    "fmt"
    "time"

    "github.com/spf13/viper"
)

// Config adalah struct utama konfigurasi aplikasi.
// Di JS ini seperti object config yang di-export dari config.js
type Config struct {
    App      AppConfig
    Database DatabaseConfig
    JWT      JWTConfig
}

type AppConfig struct {
    Env  string
    Port int
    Name string
}

type DatabaseConfig struct {
    Host            string
    Port            int
    User            string
    Password        string
    Name            string
    SSLMode         string
    MaxOpenConns    int
    MaxIdleConns    int
    ConnMaxLifetime time.Duration
}

// DSN menghasilkan connection string PostgreSQL
// Analogi: connection string seperti di Sequelize/Prisma
func (d DatabaseConfig) DSN() string {
    return fmt.Sprintf(
        "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
        d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
    )
}

type JWTConfig struct {
    Secret         string
    AccessExpiry   time.Duration
    RefreshExpiry  time.Duration
}

// Load membaca konfigurasi dari environment variables / file .env
func Load() (*Config, error) {
    viper.SetConfigFile(".env")
    viper.AutomaticEnv()

    // Set default values
    viper.SetDefault("APP_PORT", 8080)
    viper.SetDefault("APP_ENV", "development")
    viper.SetDefault("DB_SSL_MODE", "disable")
    viper.SetDefault("DB_MAX_OPEN_CONNS", 25)
    viper.SetDefault("DB_MAX_IDLE_CONNS", 5)
    viper.SetDefault("DB_CONN_MAX_LIFETIME", "5m")
    viper.SetDefault("JWT_ACCESS_EXPIRY", "15m")
    viper.SetDefault("JWT_REFRESH_EXPIRY", "168h") // 7 days

    // Baca file .env jika ada, jangan error kalau tidak ada
    _ = viper.ReadInConfig()

    accessExpiry, err := time.ParseDuration(viper.GetString("JWT_ACCESS_EXPIRY"))
    if err != nil {
        return nil, fmt.Errorf("invalid JWT_ACCESS_EXPIRY: %w", err)
    }

    refreshExpiry, err := time.ParseDuration(viper.GetString("JWT_REFRESH_EXPIRY"))
    if err != nil {
        return nil, fmt.Errorf("invalid JWT_REFRESH_EXPIRY: %w", err)
    }

    connMaxLifetime, err := time.ParseDuration(viper.GetString("DB_CONN_MAX_LIFETIME"))
    if err != nil {
        return nil, fmt.Errorf("invalid DB_CONN_MAX_LIFETIME: %w", err)
    }

    cfg := &Config{
        App: AppConfig{
            Env:  viper.GetString("APP_ENV"),
            Port: viper.GetInt("APP_PORT"),
            Name: viper.GetString("APP_NAME"),
        },
        Database: DatabaseConfig{
            Host:            viper.GetString("DB_HOST"),
            Port:            viper.GetInt("DB_PORT"),
            User:            viper.GetString("DB_USER"),
            Password:        viper.GetString("DB_PASSWORD"),
            Name:            viper.GetString("DB_NAME"),
            SSLMode:         viper.GetString("DB_SSL_MODE"),
            MaxOpenConns:    viper.GetInt("DB_MAX_OPEN_CONNS"),
            MaxIdleConns:    viper.GetInt("DB_MAX_IDLE_CONNS"),
            ConnMaxLifetime: connMaxLifetime,
        },
        JWT: JWTConfig{
            Secret:        viper.GetString("JWT_SECRET"),
            AccessExpiry:  accessExpiry,
            RefreshExpiry: refreshExpiry,
        },
    }

    return cfg, nil
}
```

---

## 5. Database & Migrasi

### File Migrasi SQL

**`migrations/000001_create_users_table.up.sql`**

```sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS users (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        VARCHAR(255) NOT NULL,
    email       VARCHAR(255) NOT NULL UNIQUE,
    password    VARCHAR(255) NOT NULL,
    role        VARCHAR(50) NOT NULL DEFAULT 'user',
    is_active   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);

-- Trigger untuk auto-update updated_at
CREATE OR REPLACE FUNCTION trigger_set_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_timestamp_users
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE PROCEDURE trigger_set_timestamp();
```

**`migrations/000001_create_users_table.down.sql`**

```sql
DROP TRIGGER IF EXISTS set_timestamp_users ON users;
DROP TABLE IF EXISTS users;
DROP EXTENSION IF EXISTS "uuid-ossp";
```

**`migrations/000002_create_posts_table.up.sql`**

```sql
CREATE TABLE IF NOT EXISTS posts (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       VARCHAR(500) NOT NULL,
    slug        VARCHAR(600) NOT NULL UNIQUE,
    content     TEXT NOT NULL,
    status      VARCHAR(50) NOT NULL DEFAULT 'draft',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX idx_posts_user_id ON posts(user_id);
CREATE INDEX idx_posts_slug ON posts(slug);
CREATE INDEX idx_posts_status ON posts(status);
CREATE INDEX idx_posts_deleted_at ON posts(deleted_at);

CREATE TRIGGER set_timestamp_posts
    BEFORE UPDATE ON posts
    FOR EACH ROW
    EXECUTE PROCEDURE trigger_set_timestamp();
```

### Database Connection — `internal/server/database.go`

```go
package server

import (
    "context"
    "database/sql"
    "fmt"
    "time"

    _ "github.com/jackc/pgx/v5/stdlib"
    "github.com/yourusername/myapp/internal/config"
)

// NewPostgresDB membuka koneksi ke PostgreSQL dan mengatur connection pool.
// Analogi JS: seperti create Sequelize instance atau PrismaClient
func NewPostgresDB(cfg config.DatabaseConfig) (*sql.DB, error) {
    db, err := sql.Open("pgx", cfg.DSN())
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }

    // Connection pool settings (penting untuk production!)
    db.SetMaxOpenConns(cfg.MaxOpenConns)
    db.SetMaxIdleConns(cfg.MaxIdleConns)
    db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

    // Verify koneksi
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := db.PingContext(ctx); err != nil {
        return nil, fmt.Errorf("failed to ping database: %w", err)
    }

    return db, nil
}
```

---

## 6. Domain Layer (Model)

> Domain layer = "pure" Go structs + interfaces. Tidak ada dependency ke database atau HTTP framework.
> Analogi JS: ini seperti TypeScript types/interfaces di layer paling atas.

### `internal/domain/user.go`

```go
package domain

import (
    "context"
    "time"

    "github.com/google/uuid"
)

// Role constants — pakai typed string supaya type-safe
type Role string

const (
    RoleAdmin Role = "admin"
    RoleUser  Role = "user"
)

// User adalah domain model utama.
// Di JS ini seperti interface/type di TypeScript
type User struct {
    ID        uuid.UUID  `json:"id"`
    Name      string     `json:"name"`
    Email     string     `json:"email"`
    Password  string     `json:"-"` // jangan expose password ke JSON!
    Role      Role       `json:"role"`
    IsActive  bool       `json:"is_active"`
    CreatedAt time.Time  `json:"created_at"`
    UpdatedAt time.Time  `json:"updated_at"`
    DeletedAt *time.Time `json:"deleted_at,omitempty"` // pointer = nullable
}

// CreateUserInput adalah DTO untuk membuat user baru.
// Analogi JS: seperti Zod schema atau class-validator DTO
type CreateUserInput struct {
    Name     string `json:"name"     validate:"required,min=2,max=255"`
    Email    string `json:"email"    validate:"required,email"`
    Password string `json:"password" validate:"required,min=8,max=72"`
    Role     Role   `json:"role"     validate:"omitempty,oneof=admin user"`
}

// UpdateUserInput menggunakan pointer fields — nil artinya "tidak diupdate"
// Ini pattern umum di Go untuk partial update (seperti PATCH)
type UpdateUserInput struct {
    Name     *string `json:"name"     validate:"omitempty,min=2,max=255"`
    Email    *string `json:"email"    validate:"omitempty,email"`
    Password *string `json:"password" validate:"omitempty,min=8,max=72"`
    Role     *Role   `json:"role"     validate:"omitempty,oneof=admin user"`
    IsActive *bool   `json:"is_active"`
}

// UserFilter untuk query dengan filter & pagination
type UserFilter struct {
    Search   string
    Role     Role
    IsActive *bool
    Page     int
    Limit    int
    SortBy   string
    SortDir  string // "asc" atau "desc"
}

// UserRepository mendefinisikan kontrak akses data.
// PENTING: Interface ini di-define di domain, bukan di repository!
// Analogi JS: seperti abstract class / interface TypeScript yang di-implement oleh repository
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByID(ctx context.Context, id uuid.UUID) (*User, error)
    FindByEmail(ctx context.Context, email string) (*User, error)
    FindAll(ctx context.Context, filter UserFilter) ([]*User, int64, error)
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id uuid.UUID) error // soft delete
    HardDelete(ctx context.Context, id uuid.UUID) error
}

// UserService mendefinisikan kontrak business logic
type UserService interface {
    Register(ctx context.Context, input CreateUserInput) (*User, error)
    GetByID(ctx context.Context, id uuid.UUID) (*User, error)
    GetAll(ctx context.Context, filter UserFilter) ([]*User, int64, error)
    Update(ctx context.Context, id uuid.UUID, input UpdateUserInput) (*User, error)
    Delete(ctx context.Context, id uuid.UUID) error
    ChangePassword(ctx context.Context, id uuid.UUID, oldPass, newPass string) error
}
```

### `internal/domain/auth.go`

```go
package domain

import (
    "context"
    "time"

    "github.com/google/uuid"
)

// LoginInput untuk endpoint POST /auth/login
type LoginInput struct {
    Email    string `json:"email"    validate:"required,email"`
    Password string `json:"password" validate:"required"`
}

// TokenPair berisi access & refresh token
type TokenPair struct {
    AccessToken  string    `json:"access_token"`
    RefreshToken string    `json:"refresh_token"`
    ExpiresAt    time.Time `json:"expires_at"`
}

// Claims adalah data yang tersimpan di dalam JWT
type Claims struct {
    UserID uuid.UUID `json:"user_id"`
    Email  string    `json:"email"`
    Role   Role      `json:"role"`
}

// RefreshTokenInput untuk endpoint POST /auth/refresh
type RefreshTokenInput struct {
    RefreshToken string `json:"refresh_token" validate:"required"`
}

// AuthService kontrak untuk authentication
type AuthService interface {
    Login(ctx context.Context, input LoginInput) (*TokenPair, error)
    Refresh(ctx context.Context, refreshToken string) (*TokenPair, error)
    Logout(ctx context.Context, userID uuid.UUID) error
    ValidateToken(token string) (*Claims, error)
}
```

### `internal/domain/errors.go`

```go
package domain

import "errors"

// Domain errors — sentinel errors untuk error handling yang lebih clean
// Di JS ini seperti custom Error classes
var (
    ErrNotFound         = errors.New("resource not found")
    ErrAlreadyExists    = errors.New("resource already exists")
    ErrInvalidInput     = errors.New("invalid input")
    ErrUnauthorized     = errors.New("unauthorized")
    ErrForbidden        = errors.New("forbidden")
    ErrInvalidPassword  = errors.New("invalid password")
    ErrInvalidToken     = errors.New("invalid token")
    ErrTokenExpired     = errors.New("token expired")
    ErrUserInactive     = errors.New("user is inactive")
)
```

---

## 7. Repository Layer (Database)

### ⚠️ TDD: Tulis Test Dulu!

**`internal/repository/postgres/user_repository_test.go`**

```go
package postgres_test

import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "os"
    "testing"
    "time"

    _ "github.com/jackc/pgx/v5/stdlib"
    "github.com/ory/dockertest/v3"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "github.com/yourusername/myapp/internal/domain"
    "github.com/yourusername/myapp/internal/repository/postgres"
)

var testDB *sql.DB

// TestMain adalah setup/teardown untuk seluruh test dalam package ini
// Analogi Jest: ini seperti beforeAll / afterAll di level suite
func TestMain(m *testing.M) {
    // Jalankan PostgreSQL di Docker untuk testing
    pool, err := dockertest.NewPool("")
    if err != nil {
        log.Fatalf("Could not connect to docker: %s", err)
    }

    resource, err := pool.Run("postgres", "16-alpine", []string{
        "POSTGRES_USER=test",
        "POSTGRES_PASSWORD=test",
        "POSTGRES_DB=testdb",
    })
    if err != nil {
        log.Fatalf("Could not start resource: %s", err)
    }

    // Tunggu database siap
    if err := pool.Retry(func() error {
        var err error
        testDB, err = sql.Open("pgx", fmt.Sprintf(
            "host=localhost port=%s user=test password=test dbname=testdb sslmode=disable",
            resource.GetPort("5432/tcp"),
        ))
        if err != nil {
            return err
        }
        return testDB.Ping()
    }); err != nil {
        log.Fatalf("Could not connect to docker: %s", err)
    }

    // Jalankan migrasi
    runMigrations(testDB)

    // Jalankan semua test
    code := m.Run()

    // Cleanup
    if err := pool.Purge(resource); err != nil {
        log.Fatalf("Could not purge resource: %s", err)
    }

    os.Exit(code)
}

func runMigrations(db *sql.DB) {
    queries := []string{
        `CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
        `CREATE TABLE IF NOT EXISTS users (
            id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
            name VARCHAR(255) NOT NULL,
            email VARCHAR(255) NOT NULL UNIQUE,
            password VARCHAR(255) NOT NULL,
            role VARCHAR(50) NOT NULL DEFAULT 'user',
            is_active BOOLEAN NOT NULL DEFAULT true,
            created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
            updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
            deleted_at TIMESTAMPTZ
        )`,
    }
    for _, q := range queries {
        if _, err := db.Exec(q); err != nil {
            log.Fatalf("Migration failed: %s\n%s", err, q)
        }
    }
}

// Helper untuk membersihkan tabel sebelum setiap test
func cleanupUsers(t *testing.T) {
    t.Helper()
    _, err := testDB.Exec("DELETE FROM users")
    require.NoError(t, err)
}

// --- TEST CASES ---

func TestUserRepository_Create(t *testing.T) {
    repo := postgres.NewUserRepository(testDB)
    cleanupUsers(t)

    t.Run("success - create new user", func(t *testing.T) {
        user := &domain.User{
            Name:     "John Doe",
            Email:    "john@example.com",
            Password: "hashedpassword",
            Role:     domain.RoleUser,
            IsActive: true,
        }

        err := repo.Create(context.Background(), user)

        assert.NoError(t, err)
        assert.NotEmpty(t, user.ID)     // ID harus di-set oleh database
        assert.NotZero(t, user.CreatedAt) // timestamps harus di-set
    })

    t.Run("error - duplicate email", func(t *testing.T) {
        user := &domain.User{
            Name:     "Jane Doe",
            Email:    "john@example.com", // email yang sama!
            Password: "hashedpassword",
            Role:     domain.RoleUser,
        }

        err := repo.Create(context.Background(), user)

        assert.ErrorIs(t, err, domain.ErrAlreadyExists)
    })
}

func TestUserRepository_FindByID(t *testing.T) {
    repo := postgres.NewUserRepository(testDB)
    cleanupUsers(t)

    // Seed data
    user := &domain.User{
        Name: "Test User", Email: "test@example.com",
        Password: "hashed", Role: domain.RoleUser, IsActive: true,
    }
    require.NoError(t, repo.Create(context.Background(), user))

    t.Run("success - found", func(t *testing.T) {
        found, err := repo.FindByID(context.Background(), user.ID)

        assert.NoError(t, err)
        assert.Equal(t, user.ID, found.ID)
        assert.Equal(t, user.Email, found.Email)
    })

    t.Run("error - not found", func(t *testing.T) {
        _, err := repo.FindByID(context.Background(), uuid.New())

        assert.ErrorIs(t, err, domain.ErrNotFound)
    })
}

func TestUserRepository_FindAll(t *testing.T) {
    repo := postgres.NewUserRepository(testDB)
    cleanupUsers(t)

    // Seed 15 users
    for i := 1; i <= 15; i++ {
        u := &domain.User{
            Name: fmt.Sprintf("User %d", i), Email: fmt.Sprintf("user%d@example.com", i),
            Password: "hashed", Role: domain.RoleUser, IsActive: true,
        }
        require.NoError(t, repo.Create(context.Background(), u))
    }

    t.Run("success - with pagination", func(t *testing.T) {
        filter := domain.UserFilter{Page: 1, Limit: 10}
        users, total, err := repo.FindAll(context.Background(), filter)

        assert.NoError(t, err)
        assert.Len(t, users, 10)
        assert.Equal(t, int64(15), total)
    })

    t.Run("success - second page", func(t *testing.T) {
        filter := domain.UserFilter{Page: 2, Limit: 10}
        users, total, err := repo.FindAll(context.Background(), filter)

        assert.NoError(t, err)
        assert.Len(t, users, 5)
        assert.Equal(t, int64(15), total)
    })

    t.Run("success - with search filter", func(t *testing.T) {
        filter := domain.UserFilter{Search: "User 1", Page: 1, Limit: 10}
        users, _, err := repo.FindAll(context.Background(), filter)

        assert.NoError(t, err)
        // "User 1", "User 10", "User 11", ... "User 15" = 7 results
        assert.GreaterOrEqual(t, len(users), 1)
    })
}
```

### Implementasi Repository

**`internal/repository/postgres/user_repository.go`**

```go
package postgres

import (
    "context"
    "database/sql"
    "errors"
    "fmt"
    "strings"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/yourusername/myapp/internal/domain"
)

type userRepository struct {
    db *sql.DB
}

// NewUserRepository membuat instance repository baru.
// Pola ini mirip seperti: export const createUserRepository = (db) => ({ ... })
func NewUserRepository(db *sql.DB) domain.UserRepository {
    return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
    query := `
        INSERT INTO users (name, email, password, role, is_active)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, created_at, updated_at`

    err := r.db.QueryRowContext(ctx, query,
        user.Name, user.Email, user.Password, user.Role, user.IsActive,
    ).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

    if err != nil {
        // Deteksi unique constraint violation (PostgreSQL error code 23505)
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return fmt.Errorf("%w: email already registered", domain.ErrAlreadyExists)
        }
        return fmt.Errorf("create user: %w", err)
    }

    return nil
}

func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
    query := `
        SELECT id, name, email, password, role, is_active, created_at, updated_at, deleted_at
        FROM users
        WHERE id = $1 AND deleted_at IS NULL`

    user := &domain.User{}
    err := r.db.QueryRowContext(ctx, query, id).Scan(
        &user.ID, &user.Name, &user.Email, &user.Password,
        &user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
    )

    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, fmt.Errorf("find user by id: %w", err)
    }

    return user, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
    query := `
        SELECT id, name, email, password, role, is_active, created_at, updated_at, deleted_at
        FROM users
        WHERE email = $1 AND deleted_at IS NULL`

    user := &domain.User{}
    err := r.db.QueryRowContext(ctx, query, email).Scan(
        &user.ID, &user.Name, &user.Email, &user.Password,
        &user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
    )

    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, fmt.Errorf("find user by email: %w", err)
    }

    return user, nil
}

func (r *userRepository) FindAll(ctx context.Context, filter domain.UserFilter) ([]*domain.User, int64, error) {
    // Build dynamic query dengan filter
    // Ini adalah teknik "query builder" manual — aman dari SQL injection karena pakai $N params
    var conditions []string
    var args []interface{}
    argIdx := 1

    conditions = append(conditions, "deleted_at IS NULL")

    if filter.Search != "" {
        conditions = append(conditions, fmt.Sprintf(
            "(name ILIKE $%d OR email ILIKE $%d)", argIdx, argIdx+1,
        ))
        searchTerm := "%" + filter.Search + "%"
        args = append(args, searchTerm, searchTerm)
        argIdx += 2
    }

    if filter.Role != "" {
        conditions = append(conditions, fmt.Sprintf("role = $%d", argIdx))
        args = append(args, filter.Role)
        argIdx++
    }

    if filter.IsActive != nil {
        conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIdx))
        args = append(args, *filter.IsActive)
        argIdx++
    }

    where := "WHERE " + strings.Join(conditions, " AND ")

    // Count total dulu (untuk metadata pagination)
    var total int64
    countQuery := "SELECT COUNT(*) FROM users " + where
    if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
        return nil, 0, fmt.Errorf("count users: %w", err)
    }

    // Sort
    sortBy := "created_at"
    sortDir := "DESC"
    allowedSortFields := map[string]bool{"name": true, "email": true, "created_at": true}
    if filter.SortBy != "" && allowedSortFields[filter.SortBy] {
        sortBy = filter.SortBy
    }
    if strings.ToUpper(filter.SortDir) == "ASC" {
        sortDir = "ASC"
    }

    // Pagination
    limit := 10
    if filter.Limit > 0 && filter.Limit <= 100 {
        limit = filter.Limit
    }
    offset := 0
    if filter.Page > 1 {
        offset = (filter.Page - 1) * limit
    }

    query := fmt.Sprintf(`
        SELECT id, name, email, role, is_active, created_at, updated_at
        FROM users %s
        ORDER BY %s %s
        LIMIT $%d OFFSET $%d`,
        where, sortBy, sortDir, argIdx, argIdx+1,
    )
    args = append(args, limit, offset)

    rows, err := r.db.QueryContext(ctx, query, args...)
    if err != nil {
        return nil, 0, fmt.Errorf("find all users: %w", err)
    }
    defer rows.Close()

    var users []*domain.User
    for rows.Next() {
        u := &domain.User{}
        if err := rows.Scan(
            &u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
        ); err != nil {
            return nil, 0, fmt.Errorf("scan user: %w", err)
        }
        users = append(users, u)
    }

    return users, total, nil
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
    query := `
        UPDATE users
        SET name = $1, email = $2, password = $3, role = $4, is_active = $5
        WHERE id = $6 AND deleted_at IS NULL
        RETURNING updated_at`

    err := r.db.QueryRowContext(ctx, query,
        user.Name, user.Email, user.Password, user.Role, user.IsActive, user.ID,
    ).Scan(&user.UpdatedAt)

    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return domain.ErrNotFound
        }
        return fmt.Errorf("update user: %w", err)
    }

    return nil
}

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
    query := `UPDATE users SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`

    result, err := r.db.ExecContext(ctx, query, id)
    if err != nil {
        return fmt.Errorf("soft delete user: %w", err)
    }

    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return domain.ErrNotFound
    }

    return nil
}

func (r *userRepository) HardDelete(ctx context.Context, id uuid.UUID) error {
    query := `DELETE FROM users WHERE id = $1`

    result, err := r.db.ExecContext(ctx, query, id)
    if err != nil {
        return fmt.Errorf("hard delete user: %w", err)
    }

    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return domain.ErrNotFound
    }

    return nil
}
```

---

## 8. Service Layer (Business Logic)

### ⚠️ TDD: Test Service dengan Mock

**`internal/repository/mock/user_repository_mock.go`**

```go
package mock

import (
    "context"

    "github.com/google/uuid"
    "github.com/stretchr/testify/mock"
    "github.com/yourusername/myapp/internal/domain"
)

// MockUserRepository adalah mock untuk testing service
// Di JS ini seperti jest.fn() / jest.mock()
type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
    args := m.Called(ctx, user)
    return args.Error(0)
}

func (m *MockUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
    args := m.Called(ctx, id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
    args := m.Called(ctx, email)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) FindAll(ctx context.Context, filter domain.UserFilter) ([]*domain.User, int64, error) {
    args := m.Called(ctx, filter)
    return args.Get(0).([]*domain.User), args.Get(1).(int64), args.Error(2)
}

func (m *MockUserRepository) Update(ctx context.Context, user *domain.User) error {
    args := m.Called(ctx, user)
    return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
    args := m.Called(ctx, id)
    return args.Error(0)
}

func (m *MockUserRepository) HardDelete(ctx context.Context, id uuid.UUID) error {
    args := m.Called(ctx, id)
    return args.Error(0)
}
```

**`internal/service/user_service_test.go`**

```go
package service_test

import (
    "context"
    "testing"

    "github.com/google/uuid"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/yourusername/myapp/internal/domain"
    repomock "github.com/yourusername/myapp/internal/repository/mock"
    "github.com/yourusername/myapp/internal/service"
    "github.com/yourusername/myapp/pkg/password"
)

func TestUserService_Register(t *testing.T) {
    t.Run("success - register new user", func(t *testing.T) {
        mockRepo := new(repomock.MockUserRepository)

        // Setup: email belum ada di database
        mockRepo.On("FindByEmail", mock.Anything, "john@example.com").
            Return(nil, domain.ErrNotFound)

        // Setup: create berhasil
        mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).
            Return(nil)

        svc := service.NewUserService(mockRepo)

        input := domain.CreateUserInput{
            Name:     "John Doe",
            Email:    "john@example.com",
            Password: "password123",
        }

        user, err := svc.Register(context.Background(), input)

        assert.NoError(t, err)
        assert.NotNil(t, user)
        assert.Equal(t, "John Doe", user.Name)
        assert.Equal(t, "john@example.com", user.Email)
        assert.NotEqual(t, "password123", user.Password) // harus di-hash!
        assert.Equal(t, domain.RoleUser, user.Role)       // default role

        mockRepo.AssertExpectations(t)
    })

    t.Run("error - email already exists", func(t *testing.T) {
        mockRepo := new(repomock.MockUserRepository)

        existingUser := &domain.User{Email: "john@example.com"}
        mockRepo.On("FindByEmail", mock.Anything, "john@example.com").
            Return(existingUser, nil)

        svc := service.NewUserService(mockRepo)

        _, err := svc.Register(context.Background(), domain.CreateUserInput{
            Name: "John", Email: "john@example.com", Password: "password123",
        })

        assert.ErrorIs(t, err, domain.ErrAlreadyExists)
        mockRepo.AssertExpectations(t)
    })
}

func TestUserService_GetByID(t *testing.T) {
    t.Run("success", func(t *testing.T) {
        mockRepo := new(repomock.MockUserRepository)
        id := uuid.New()

        mockRepo.On("FindByID", mock.Anything, id).
            Return(&domain.User{ID: id, Name: "John"}, nil)

        svc := service.NewUserService(mockRepo)
        user, err := svc.GetByID(context.Background(), id)

        assert.NoError(t, err)
        assert.Equal(t, id, user.ID)
    })

    t.Run("error - not found", func(t *testing.T) {
        mockRepo := new(repomock.MockUserRepository)
        id := uuid.New()

        mockRepo.On("FindByID", mock.Anything, id).
            Return(nil, domain.ErrNotFound)

        svc := service.NewUserService(mockRepo)
        _, err := svc.GetByID(context.Background(), id)

        assert.ErrorIs(t, err, domain.ErrNotFound)
    })
}
```

### Implementasi Service

**`internal/service/user_service.go`**

```go
package service

import (
    "context"
    "fmt"

    "github.com/google/uuid"
    "github.com/yourusername/myapp/internal/domain"
    "github.com/yourusername/myapp/pkg/password"
)

type userService struct {
    repo domain.UserRepository
}

// NewUserService — Dependency Injection manual (tanpa framework DI)
// Analogi JS: seperti factory function yang terima dependency sebagai parameter
func NewUserService(repo domain.UserRepository) domain.UserService {
    return &userService{repo: repo}
}

func (s *userService) Register(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
    // Cek apakah email sudah terdaftar
    _, err := s.repo.FindByEmail(ctx, input.Email)
    if err == nil {
        return nil, domain.ErrAlreadyExists
    }
    if err != domain.ErrNotFound {
        return nil, fmt.Errorf("check email existence: %w", err)
    }

    // Hash password
    hashedPassword, err := password.Hash(input.Password)
    if err != nil {
        return nil, fmt.Errorf("hash password: %w", err)
    }

    // Default role
    role := input.Role
    if role == "" {
        role = domain.RoleUser
    }

    user := &domain.User{
        Name:     input.Name,
        Email:    input.Email,
        Password: hashedPassword,
        Role:     role,
        IsActive: true,
    }

    if err := s.repo.Create(ctx, user); err != nil {
        return nil, fmt.Errorf("create user: %w", err)
    }

    return user, nil
}

func (s *userService) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
    user, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }
    return user, nil
}

func (s *userService) GetAll(ctx context.Context, filter domain.UserFilter) ([]*domain.User, int64, error) {
    // Set default pagination
    if filter.Page <= 0 {
        filter.Page = 1
    }
    if filter.Limit <= 0 || filter.Limit > 100 {
        filter.Limit = 10
    }

    return s.repo.FindAll(ctx, filter)
}

func (s *userService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateUserInput) (*domain.User, error) {
    user, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // Terapkan perubahan yang ada (nil = tidak diubah)
    if input.Name != nil {
        user.Name = *input.Name
    }
    if input.Email != nil {
        // Cek duplikat email baru
        existing, err := s.repo.FindByEmail(ctx, *input.Email)
        if err == nil && existing.ID != id {
            return nil, domain.ErrAlreadyExists
        }
        user.Email = *input.Email
    }
    if input.Password != nil {
        hashed, err := password.Hash(*input.Password)
        if err != nil {
            return nil, fmt.Errorf("hash password: %w", err)
        }
        user.Password = hashed
    }
    if input.Role != nil {
        user.Role = *input.Role
    }
    if input.IsActive != nil {
        user.IsActive = *input.IsActive
    }

    if err := s.repo.Update(ctx, user); err != nil {
        return nil, fmt.Errorf("update user: %w", err)
    }

    return user, nil
}

func (s *userService) Delete(ctx context.Context, id uuid.UUID) error {
    return s.repo.Delete(ctx, id)
}

func (s *userService) ChangePassword(ctx context.Context, id uuid.UUID, oldPass, newPass string) error {
    user, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return err
    }

    if err := password.Compare(user.Password, oldPass); err != nil {
        return domain.ErrInvalidPassword
    }

    hashed, err := password.Hash(newPass)
    if err != nil {
        return fmt.Errorf("hash new password: %w", err)
    }

    user.Password = hashed
    return s.repo.Update(ctx, user)
}
```

---

## 9. Handler Layer (HTTP)

### `pkg/response/response.go`

```go
package response

import (
    "encoding/json"
    "net/http"
)

// APIResponse adalah standard response format
// Semua endpoint harus return format ini supaya konsisten
type APIResponse struct {
    Success bool        `json:"success"`
    Message string      `json:"message,omitempty"`
    Data    interface{} `json:"data,omitempty"`
    Error   string      `json:"error,omitempty"`
    Meta    *Meta       `json:"meta,omitempty"`
}

// Meta untuk informasi pagination
type Meta struct {
    Page       int   `json:"page"`
    Limit      int   `json:"limit"`
    Total      int64 `json:"total"`
    TotalPages int   `json:"total_pages"`
}

func JSON(w http.ResponseWriter, statusCode int, payload APIResponse) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(payload)
}

func Success(w http.ResponseWriter, data interface{}, message string) {
    JSON(w, http.StatusOK, APIResponse{Success: true, Message: message, Data: data})
}

func Created(w http.ResponseWriter, data interface{}, message string) {
    JSON(w, http.StatusCreated, APIResponse{Success: true, Message: message, Data: data})
}

func WithPagination(w http.ResponseWriter, data interface{}, meta *Meta) {
    JSON(w, http.StatusOK, APIResponse{Success: true, Data: data, Meta: meta})
}

func BadRequest(w http.ResponseWriter, message string) {
    JSON(w, http.StatusBadRequest, APIResponse{Success: false, Error: message})
}

func Unauthorized(w http.ResponseWriter, message string) {
    JSON(w, http.StatusUnauthorized, APIResponse{Success: false, Error: message})
}

func Forbidden(w http.ResponseWriter, message string) {
    JSON(w, http.StatusForbidden, APIResponse{Success: false, Error: message})
}

func NotFound(w http.ResponseWriter, message string) {
    JSON(w, http.StatusNotFound, APIResponse{Success: false, Error: message})
}

func InternalError(w http.ResponseWriter, message string) {
    JSON(w, http.StatusInternalServerError, APIResponse{Success: false, Error: message})
}

// FromDomainError memetakan domain error ke HTTP response yang tepat
func FromDomainError(w http.ResponseWriter, err error) {
    switch {
    case isError(err, domain.ErrNotFound):
        NotFound(w, err.Error())
    case isError(err, domain.ErrAlreadyExists):
        JSON(w, http.StatusConflict, APIResponse{Success: false, Error: err.Error()})
    case isError(err, domain.ErrUnauthorized), isError(err, domain.ErrInvalidToken):
        Unauthorized(w, err.Error())
    case isError(err, domain.ErrForbidden):
        Forbidden(w, err.Error())
    case isError(err, domain.ErrInvalidInput), isError(err, domain.ErrInvalidPassword):
        BadRequest(w, err.Error())
    default:
        InternalError(w, "internal server error")
    }
}
```

### `internal/handler/user_handler.go`

```go
package handler

import (
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/go-chi/chi/v5"
    "github.com/google/uuid"
    "github.com/yourusername/myapp/internal/domain"
    "github.com/yourusername/myapp/pkg/response"
    "github.com/yourusername/myapp/pkg/validator"
)

type UserHandler struct {
    userService domain.UserService
    validate    *validator.Validator
}

func NewUserHandler(userService domain.UserService, v *validator.Validator) *UserHandler {
    return &UserHandler{userService: userService, validate: v}
}

// RegisterRoutes mendaftarkan semua route user ke router
func (h *UserHandler) RegisterRoutes(r chi.Router) {
    r.Route("/users", func(r chi.Router) {
        r.Get("/", h.GetAll)
        r.Post("/", h.Create)
        r.Route("/{id}", func(r chi.Router) {
            r.Get("/", h.GetByID)
            r.Put("/", h.Update)
            r.Delete("/", h.Delete)
            r.Put("/password", h.ChangePassword)
        })
    })
}

// GetAll godoc
// @Summary      List users
// @Description  Get all users with pagination and filter
// @Tags         users
// @Produce      json
// @Param        page    query  int     false  "Page number"    default(1)
// @Param        limit   query  int     false  "Items per page" default(10)
// @Param        search  query  string  false  "Search by name or email"
// @Param        role    query  string  false  "Filter by role" Enums(admin, user)
// @Success      200  {object}  response.APIResponse
// @Router       /users [get]
func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
    filter := domain.UserFilter{
        Search:  r.URL.Query().Get("search"),
        SortBy:  r.URL.Query().Get("sort_by"),
        SortDir: r.URL.Query().Get("sort_dir"),
    }

    if roleStr := r.URL.Query().Get("role"); roleStr != "" {
        filter.Role = domain.Role(roleStr)
    }

    // Parse pagination params
    filter.Page, _ = strconv.Atoi(r.URL.Query().Get("page"))
    filter.Limit, _ = strconv.Atoi(r.URL.Query().Get("limit"))

    users, total, err := h.userService.GetAll(r.Context(), filter)
    if err != nil {
        response.FromDomainError(w, err)
        return
    }

    // Hitung total pages
    limit := filter.Limit
    if limit <= 0 {
        limit = 10
    }
    totalPages := int(total) / limit
    if int(total)%limit > 0 {
        totalPages++
    }

    response.WithPagination(w, users, &response.Meta{
        Page:       filter.Page,
        Limit:      limit,
        Total:      total,
        TotalPages: totalPages,
    })
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    id, err := uuid.Parse(idStr)
    if err != nil {
        response.BadRequest(w, "invalid user id format")
        return
    }

    user, err := h.userService.GetByID(r.Context(), id)
    if err != nil {
        response.FromDomainError(w, err)
        return
    }

    response.Success(w, user, "")
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
    var input domain.CreateUserInput
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        response.BadRequest(w, "invalid request body")
        return
    }

    if errs := h.validate.Struct(input); errs != nil {
        response.JSON(w, http.StatusUnprocessableEntity, response.APIResponse{
            Success: false,
            Error:   "validation failed",
            Data:    errs,
        })
        return
    }

    user, err := h.userService.Register(r.Context(), input)
    if err != nil {
        response.FromDomainError(w, err)
        return
    }

    response.Created(w, user, "user created successfully")
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    id, err := uuid.Parse(idStr)
    if err != nil {
        response.BadRequest(w, "invalid user id format")
        return
    }

    var input domain.UpdateUserInput
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        response.BadRequest(w, "invalid request body")
        return
    }

    if errs := h.validate.Struct(input); errs != nil {
        response.JSON(w, http.StatusUnprocessableEntity, response.APIResponse{
            Success: false, Error: "validation failed", Data: errs,
        })
        return
    }

    user, err := h.userService.Update(r.Context(), id, input)
    if err != nil {
        response.FromDomainError(w, err)
        return
    }

    response.Success(w, user, "user updated successfully")
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    id, err := uuid.Parse(idStr)
    if err != nil {
        response.BadRequest(w, "invalid user id format")
        return
    }

    if err := h.userService.Delete(r.Context(), id); err != nil {
        response.FromDomainError(w, err)
        return
    }

    response.Success(w, nil, "user deleted successfully")
}
```

---

## 10. Authentication & Authorization

### `pkg/token/jwt.go`

```go
package token

import (
    "fmt"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"
    "github.com/yourusername/myapp/internal/domain"
)

type JWTManager struct {
    secret        string
    accessExpiry  time.Duration
    refreshExpiry time.Duration
}

func NewJWTManager(secret string, accessExpiry, refreshExpiry time.Duration) *JWTManager {
    return &JWTManager{
        secret:        secret,
        accessExpiry:  accessExpiry,
        refreshExpiry: refreshExpiry,
    }
}

type jwtClaims struct {
    UserID uuid.UUID   `json:"user_id"`
    Email  string      `json:"email"`
    Role   domain.Role `json:"role"`
    jwt.RegisteredClaims
}

func (j *JWTManager) GenerateAccessToken(claims domain.Claims) (string, time.Time, error) {
    expiresAt := time.Now().Add(j.accessExpiry)

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtClaims{
        UserID: claims.UserID,
        Email:  claims.Email,
        Role:   claims.Role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(expiresAt),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Subject:   claims.UserID.String(),
        },
    })

    signed, err := token.SignedString([]byte(j.secret))
    if err != nil {
        return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
    }

    return signed, expiresAt, nil
}

func (j *JWTManager) GenerateRefreshToken(userID uuid.UUID) (string, error) {
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
        Subject:   userID.String(),
        ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.refreshExpiry)),
        IssuedAt:  jwt.NewNumericDate(time.Now()),
    })

    return token.SignedString([]byte(j.secret))
}

func (j *JWTManager) Validate(tokenStr string) (*domain.Claims, error) {
    token, err := jwt.ParseWithClaims(tokenStr, &jwtClaims{}, func(t *jwt.Token) (interface{}, error) {
        if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
        }
        return []byte(j.secret), nil
    })

    if err != nil {
        if err.Error() == jwt.ErrTokenExpired.Error() {
            return nil, domain.ErrTokenExpired
        }
        return nil, domain.ErrInvalidToken
    }

    claims, ok := token.Claims.(*jwtClaims)
    if !ok || !token.Valid {
        return nil, domain.ErrInvalidToken
    }

    return &domain.Claims{
        UserID: claims.UserID,
        Email:  claims.Email,
        Role:   claims.Role,
    }, nil
}
```

### `internal/service/auth_service.go`

```go
package service

import (
    "context"
    "fmt"

    "github.com/yourusername/myapp/internal/domain"
    "github.com/yourusername/myapp/pkg/password"
    "github.com/yourusername/myapp/pkg/token"
)

type authService struct {
    userRepo   domain.UserRepository
    jwtManager *token.JWTManager
}

func NewAuthService(userRepo domain.UserRepository, jwtManager *token.JWTManager) domain.AuthService {
    return &authService{userRepo: userRepo, jwtManager: jwtManager}
}

func (s *authService) Login(ctx context.Context, input domain.LoginInput) (*domain.TokenPair, error) {
    user, err := s.userRepo.FindByEmail(ctx, input.Email)
    if err != nil {
        if err == domain.ErrNotFound {
            return nil, domain.ErrUnauthorized // jangan bilang "email tidak ditemukan" untuk keamanan
        }
        return nil, fmt.Errorf("find user: %w", err)
    }

    if !user.IsActive {
        return nil, domain.ErrUserInactive
    }

    if err := password.Compare(user.Password, input.Password); err != nil {
        return nil, domain.ErrUnauthorized
    }

    claims := domain.Claims{
        UserID: user.ID,
        Email:  user.Email,
        Role:   user.Role,
    }

    accessToken, expiresAt, err := s.jwtManager.GenerateAccessToken(claims)
    if err != nil {
        return nil, fmt.Errorf("generate access token: %w", err)
    }

    refreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID)
    if err != nil {
        return nil, fmt.Errorf("generate refresh token: %w", err)
    }

    return &domain.TokenPair{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresAt:    expiresAt,
    }, nil
}

func (s *authService) ValidateToken(tokenStr string) (*domain.Claims, error) {
    return s.jwtManager.Validate(tokenStr)
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (*domain.TokenPair, error) {
    // TODO: Implement refresh token validation dengan blacklist (Redis)
    return nil, nil
}

func (s *authService) Logout(ctx context.Context, userID uuid.UUID) error {
    // TODO: Tambahkan token ke blacklist (Redis)
    return nil
}
```

---

## 11. Middleware

### `internal/middleware/auth.go`

```go
package middleware

import (
    "context"
    "net/http"
    "strings"

    "github.com/yourusername/myapp/internal/domain"
    "github.com/yourusername/myapp/pkg/response"
)

// contextKey adalah type khusus untuk context key — mencegah collision dengan package lain
type contextKey string

const ClaimsKey contextKey = "claims"

// Authenticate adalah middleware JWT — cek dan parse token dari header
func Authenticate(authSvc domain.AuthService) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Ambil token dari header: "Authorization: Bearer <token>"
            authHeader := r.Header.Get("Authorization")
            if authHeader == "" {
                response.Unauthorized(w, "missing authorization header")
                return
            }

            parts := strings.SplitN(authHeader, " ", 2)
            if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
                response.Unauthorized(w, "invalid authorization header format")
                return
            }

            claims, err := authSvc.ValidateToken(parts[1])
            if err != nil {
                response.Unauthorized(w, err.Error())
                return
            }

            // Simpan claims di context supaya bisa diakses di handler
            // Analogi JS: seperti req.user = claims di Express
            ctx := context.WithValue(r.Context(), ClaimsKey, claims)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

// RequireRole middleware untuk RBAC (Role-Based Access Control)
func RequireRole(roles ...domain.Role) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims, ok := r.Context().Value(ClaimsKey).(*domain.Claims)
            if !ok || claims == nil {
                response.Unauthorized(w, "authentication required")
                return
            }

            for _, role := range roles {
                if claims.Role == role {
                    next.ServeHTTP(w, r)
                    return
                }
            }

            response.Forbidden(w, "insufficient permissions")
        })
    }
}

// GetClaims helper untuk mengambil claims dari context di handler
func GetClaims(r *http.Request) *domain.Claims {
    claims, _ := r.Context().Value(ClaimsKey).(*domain.Claims)
    return claims
}
```

### `internal/middleware/logger.go`

```go
package middleware

import (
    "net/http"
    "time"

    "go.uber.org/zap"
)

// RequestLogger middleware untuk logging setiap HTTP request
func RequestLogger(logger *zap.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()

            // Wrap ResponseWriter supaya bisa capture status code
            wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
            next.ServeHTTP(wrapped, r)

            logger.Info("request",
                zap.String("method", r.Method),
                zap.String("path", r.URL.Path),
                zap.Int("status", wrapped.statusCode),
                zap.Duration("duration", time.Since(start)),
                zap.String("ip", r.RemoteAddr),
                zap.String("user_agent", r.UserAgent()),
            )
        })
    }
}

type responseWriter struct {
    http.ResponseWriter
    statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.statusCode = code
    rw.ResponseWriter.WriteHeader(code)
}
```

---

## 12. Pagination & Filter

### `pkg/pagination/pagination.go`

```go
package pagination

import (
    "math"
    "net/http"
    "strconv"
)

const (
    DefaultPage  = 1
    DefaultLimit = 10
    MaxLimit     = 100
)

// Params adalah struct untuk query pagination
type Params struct {
    Page  int
    Limit int
}

// Meta adalah metadata untuk response pagination
type Meta struct {
    Page       int   `json:"page"`
    Limit      int   `json:"limit"`
    Total      int64 `json:"total"`
    TotalPages int   `json:"total_pages"`
    HasNext    bool  `json:"has_next"`
    HasPrev    bool  `json:"has_prev"`
}

// FromRequest membaca page dan limit dari query string
func FromRequest(r *http.Request) Params {
    page, _ := strconv.Atoi(r.URL.Query().Get("page"))
    limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

    if page <= 0 {
        page = DefaultPage
    }
    if limit <= 0 {
        limit = DefaultLimit
    }
    if limit > MaxLimit {
        limit = MaxLimit
    }

    return Params{Page: page, Limit: limit}
}

// NewMeta membuat metadata pagination
func NewMeta(p Params, total int64) *Meta {
    totalPages := int(math.Ceil(float64(total) / float64(p.Limit)))

    return &Meta{
        Page:       p.Page,
        Limit:      p.Limit,
        Total:      total,
        TotalPages: totalPages,
        HasNext:    p.Page < totalPages,
        HasPrev:    p.Page > 1,
    }
}

// Offset menghitung offset untuk SQL query
func (p Params) Offset() int {
    return (p.Page - 1) * p.Limit
}
```

---

## 13. Validation & Error Handling

### `pkg/validator/validator.go`

```go
package validator

import (
    "fmt"

    "github.com/go-playground/validator/v10"
)

// ValidationError memetakan field ke pesan error
// Analogi JS: seperti output dari Zod atau class-validator
type ValidationError map[string]string

type Validator struct {
    v *validator.Validate
}

func New() *Validator {
    v := validator.New()

    // Gunakan nama JSON field bukan nama struct field untuk error message
    v.RegisterTagNameFunc(func(fld interface{}) string {
        // extract json tag
        // simplified — in production gunakan reflect
        return fmt.Sprintf("%v", fld)
    })

    return &Validator{v: v}
}

// Struct memvalidasi struct dan mengembalikan map error per field
// Return nil jika tidak ada error
func (val *Validator) Struct(s interface{}) ValidationError {
    err := val.v.Struct(s)
    if err == nil {
        return nil
    }

    errors := make(ValidationError)
    for _, e := range err.(validator.ValidationErrors) {
        errors[e.Field()] = validationMessage(e)
    }

    return errors
}

func validationMessage(e validator.FieldError) string {
    switch e.Tag() {
    case "required":
        return fmt.Sprintf("%s is required", e.Field())
    case "email":
        return "invalid email format"
    case "min":
        return fmt.Sprintf("%s must be at least %s characters", e.Field(), e.Param())
    case "max":
        return fmt.Sprintf("%s must not exceed %s characters", e.Field(), e.Param())
    case "oneof":
        return fmt.Sprintf("%s must be one of: %s", e.Field(), e.Param())
    default:
        return fmt.Sprintf("%s is invalid", e.Field())
    }
}
```

---

## 14. Testing Lengkap (TDD)

### Strategi Testing Per Layer

```
┌─────────────────────────────────────────────┐
│  Handler Test (HTTP Integration Test)        │
│  • Test request/response cycle               │
│  • Mock service layer                        │
│  • httptest.NewRecorder + httptest.NewRequest│
├─────────────────────────────────────────────┤
│  Service Test (Unit Test)                    │
│  • Test business logic                       │
│  • Mock repository layer                     │
│  • testify/mock                              │
├─────────────────────────────────────────────┤
│  Repository Test (Integration Test)          │
│  • Test SQL queries                          │
│  • Real PostgreSQL (dockertest)              │
│  • Test pagination, filter, sorting          │
└─────────────────────────────────────────────┘
```

### Handler Test Contoh

**`internal/handler/user_handler_test.go`**

```go
package handler_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/go-chi/chi/v5"
    "github.com/google/uuid"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/yourusername/myapp/internal/domain"
    "github.com/yourusername/myapp/internal/handler"
    svcmock "github.com/yourusername/myapp/internal/service/mock"
    "github.com/yourusername/myapp/pkg/response"
    "github.com/yourusername/myapp/pkg/validator"
)

func TestUserHandler_Create(t *testing.T) {
    t.Run("201 - success create user", func(t *testing.T) {
        mockSvc := new(svcmock.MockUserService)
        h := handler.NewUserHandler(mockSvc, validator.New())

        expectedUser := &domain.User{
            ID:    uuid.New(),
            Name:  "John Doe",
            Email: "john@example.com",
            Role:  domain.RoleUser,
        }
        mockSvc.On("Register", mock.Anything, mock.AnythingOfType("domain.CreateUserInput")).
            Return(expectedUser, nil)

        body, _ := json.Marshal(map[string]string{
            "name": "John Doe", "email": "john@example.com", "password": "password123",
        })

        req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
        req.Header.Set("Content-Type", "application/json")
        rec := httptest.NewRecorder()

        r := chi.NewRouter()
        h.RegisterRoutes(r)
        r.ServeHTTP(rec, req)

        assert.Equal(t, http.StatusCreated, rec.Code)

        var resp response.APIResponse
        json.Unmarshal(rec.Body.Bytes(), &resp)
        assert.True(t, resp.Success)

        mockSvc.AssertExpectations(t)
    })

    t.Run("422 - validation error", func(t *testing.T) {
        mockSvc := new(svcmock.MockUserService)
        h := handler.NewUserHandler(mockSvc, validator.New())

        // Kirim email invalid
        body, _ := json.Marshal(map[string]string{
            "name": "J", "email": "invalid-email", "password": "short",
        })

        req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
        req.Header.Set("Content-Type", "application/json")
        rec := httptest.NewRecorder()

        r := chi.NewRouter()
        h.RegisterRoutes(r)
        r.ServeHTTP(rec, req)

        assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
        mockSvc.AssertNotCalled(t, "Register") // service tidak boleh dipanggil
    })

    t.Run("409 - email conflict", func(t *testing.T) {
        mockSvc := new(svcmock.MockUserService)
        h := handler.NewUserHandler(mockSvc, validator.New())

        mockSvc.On("Register", mock.Anything, mock.Anything).
            Return(nil, domain.ErrAlreadyExists)

        body, _ := json.Marshal(map[string]string{
            "name": "John", "email": "john@example.com", "password": "password123",
        })

        req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
        req.Header.Set("Content-Type", "application/json")
        rec := httptest.NewRecorder()

        r := chi.NewRouter()
        h.RegisterRoutes(r)
        r.ServeHTTP(rec, req)

        assert.Equal(t, http.StatusConflict, rec.Code)
    })
}

func TestUserHandler_GetAll_Pagination(t *testing.T) {
    mockSvc := new(svcmock.MockUserService)
    h := handler.NewUserHandler(mockSvc, validator.New())

    users := []*domain.User{{ID: uuid.New(), Name: "User 1"}}
    mockSvc.On("GetAll", mock.Anything, mock.AnythingOfType("domain.UserFilter")).
        Return(users, int64(25), nil)

    req := httptest.NewRequest(http.MethodGet, "/users?page=2&limit=10", nil)
    rec := httptest.NewRecorder()

    r := chi.NewRouter()
    h.RegisterRoutes(r)
    r.ServeHTTP(rec, req)

    assert.Equal(t, http.StatusOK, rec.Code)

    var resp response.APIResponse
    json.Unmarshal(rec.Body.Bytes(), &resp)
    assert.NotNil(t, resp.Meta)
    assert.Equal(t, int64(25), resp.Meta.Total)
}
```

### Jalankan Test

```bash
# Semua test
go test ./...

# Dengan verbose
go test -v ./...

# Test coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# Hanya unit test (skip integration)
go test -short ./...

# Test satu package
go test -v ./internal/service/...

# Test dengan race detector (penting untuk concurrent code!)
go test -race ./...

# Benchmark
go test -bench=. ./...
```

---

## 15. Logging & Observability

### `internal/server/logger.go`

```go
package server

import (
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

// NewLogger membuat zap logger berdasarkan environment
func NewLogger(env string) (*zap.Logger, error) {
    if env == "production" {
        // Production: JSON format, level INFO ke atas
        cfg := zap.NewProductionConfig()
        cfg.EncoderConfig.TimeKey = "timestamp"
        cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
        return cfg.Build()
    }

    // Development: human-readable, semua level
    cfg := zap.NewDevelopmentConfig()
    cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
    return cfg.Build()
}
```

---

## 16. Docker & Deployment

### `docker/docker-compose.yml`

```yaml
version: "3.8"

services:
  app:
    build:
      context: ..
      dockerfile: docker/Dockerfile
    ports:
      - "8080:8080"
    environment:
      - APP_ENV=production
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_USER=postgres
      - DB_PASSWORD=secret
      - DB_NAME=myapp_db
    depends_on:
      postgres:
        condition: service_healthy
    restart: unless-stopped

  postgres:
    image: postgres:16-alpine
    ports:
      - "5432:5432"
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: secret
      POSTGRES_DB: myapp_db
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 5s
      timeout: 5s
      retries: 5

volumes:
  postgres_data:
```

### `docker/Dockerfile`

```dockerfile
# ---- Builder stage ----
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install dependencies dulu (cache layer)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary (CGO disabled = pure Go, binary lebih portable)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o bin/api ./cmd/api

# ---- Final stage (minimal image) ----
FROM alpine:3.19

# Security: jangan pakai root user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

# Copy binary dari builder
COPY --from=builder /app/bin/api .
COPY --from=builder /app/migrations ./migrations

USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --quiet --tries=1 --spider http://localhost:8080/health || exit 1

CMD ["./api"]
```

---

## 17. Makefile & Scripts

### `Makefile`

```makefile
.PHONY: help build run test test-cover lint migrate-up migrate-down docker-up docker-down

# Variables
APP_NAME=myapp
BINARY=bin/$(APP_NAME)
MIGRATIONS_DIR=migrations
DB_URL=postgres://postgres:secret@localhost:5432/myapp_db?sslmode=disable

help: ## Tampilkan semua available commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build binary
	go build -ldflags="-s -w" -o $(BINARY) ./cmd/api

run: ## Jalankan aplikasi
	go run ./cmd/api

test: ## Jalankan semua test
	go test -v -race ./...

test-unit: ## Jalankan hanya unit test
	go test -v -short ./...

test-cover: ## Test dengan coverage report
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

lint: ## Jalankan linter
	golangci-lint run ./...

fmt: ## Format code
	gofmt -w .
	goimports -w .

migrate-up: ## Jalankan migrasi database
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" up

migrate-down: ## Rollback satu migrasi
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" down 1

migrate-create: ## Buat file migrasi baru (make migrate-create NAME=create_posts_table)
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(NAME)

docker-up: ## Jalankan semua service dengan Docker
	docker compose -f docker/docker-compose.yml up -d

docker-down: ## Matikan semua service Docker
	docker compose -f docker/docker-compose.yml down

docker-logs: ## Lihat logs dari container
	docker compose -f docker/docker-compose.yml logs -f

tidy: ## Bersihkan go.mod
	go mod tidy

setup: ## Setup project dari awal
	go mod tidy
	cp .env.example .env
	make docker-up
	sleep 3
	make migrate-up
	@echo "✅ Project siap! Jalankan: make run"
```

---

## Alur Pengembangan Fitur Baru (TDD Workflow)

```
1. TULIS TEST DULU
   └─ Buat file _test.go
   └─ Definisikan test case (happy path + edge cases)
   └─ Jalankan: go test → harus MERAH (fail)

2. TULIS KODE MINIMAL
   └─ Implementasi paling sederhana yang bisa lulus test
   └─ Jalankan: go test → harus HIJAU (pass)

3. REFACTOR
   └─ Bersihkan kode, hapus duplikasi
   └─ Jalankan test lagi → harus tetap HIJAU

4. ULANGI untuk setiap fitur
```

### Checklist Production Readiness

- [ ] Semua endpoint punya test (unit + integration)
- [ ] Coverage minimal 80%
- [ ] Error handling konsisten (domain errors → HTTP status)
- [ ] Input validation di semua endpoint
- [ ] Authentication & authorization di endpoint yang butuh
- [ ] Logging di semua layer
- [ ] Pagination di semua endpoint list
- [ ] Soft delete (tidak hapus data permanen)
- [ ] Database connection pool dikonfigurasi
- [ ] Graceful shutdown
- [ ] Health check endpoint (`GET /health`)
- [ ] Docker + docker-compose untuk development
- [ ] Makefile untuk automation
- [ ] `.env.example` terdokumentasi
- [ ] Migrasi database terpisah dari kode

---

> **Tips untuk JS Developer:** Go terasa strict di awal, tapi itu yang bikin production code-nya lebih predictable. Anggap `error` return value di Go seperti `Promise.reject()` — harus selalu di-handle, tidak boleh diabaikan.

```

```
