# Go Admin Dashboard API

A production-ready REST API built with Go, Gin, and GORM.

## Features

- **Authentication**: JWT based login, refresh token, and RBAC.
- **User Management**: CRUD with role-based access.
- **Customer Management**: CRUD with search and pagination.
- **Warehouse Management**: CRUD with search and pagination.
- **Infrastructure**: Structured logging (Zap), validation, consistent responses, PostgreSQL with migrations.
- **Security**: Rate limiting, Request ID, CORS.

## Tech Stack

- **Language**: Go
- **Framework**: Gin
- **ORM**: GORM
- **Database**: PostgreSQL
- **Logging**: Zap
- **Validation**: Go Playground Validator

## Getting Started

### Prerequisites

- Go 1.21+
- PostgreSQL

### Installation

1. Clone the repository
2. Copy `.env.example` to `.env` and update your database credentials.
3. Install dependencies:
   ```bash
   go mod tidy
   ```

### Running the App

```bash
go run cmd/api/main.go
```

### Running Tests

```bash
go test ./...
```

## API Endpoints

### Auth
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `GET /api/v1/auth/me`

### Users
- `GET /api/v1/users`
- `POST /api/v1/users`
- `GET /api/v1/users/:id`
- `PUT /api/v1/users/:id`
- `DELETE /api/v1/users/:id`

### Customers
- `GET /api/v1/customers`
- `POST /api/v1/customers`
- `GET /api/v1/customers/:id`
- `PUT /api/v1/customers/:id`
- `DELETE /api/v1/customers/:id`

### Warehouses
- `GET /api/v1/warehouses`
- `POST /api/v1/warehouses`
- `GET /api/v1/warehouses/:id`
- `PUT /api/v1/warehouses/:id`
- `DELETE /api/v1/warehouses/:id`
