# Technical Development Plan for Agent Coding
## Go Admin Dashboard API
### Modules: Users, Customers, Warehouses

Dokumen ini ditulis sebagai **panduan implementasi teknis** untuk agent coding. Fokusnya adalah membangun backend API yang **sederhana, umum dipakai, aman, dan production-ready** dengan urutan kerja yang jelas.

---

## 1. Project Objective

Bangun sebuah REST API untuk admin dashboard yang dapat:

- autentikasi admin
- mengelola users
- mengelola customers
- mengelola warehouses
- mendukung pagination, search, filter, sorting
- memiliki validasi, error handling, logging, dan test dasar
- siap dijalankan secara lokal dan siap dideploy

---

## 2. Target Outcome

Setelah selesai, project harus memiliki:

- server Go yang jalan stabil
- PostgreSQL terhubung dengan migration
- endpoint auth yang aman
- CRUD lengkap untuk users, customers, warehouses
- middleware keamanan dasar
- response format yang konsisten
- dokumentasi API
- Docker setup
- test untuk flow utama

---

## 3. Stack yang Dipakai

Stack dipilih agar mudah dipahami, umum digunakan, dan cukup kuat untuk production.

### Bahasa & Framework
- Go
- Gin

### Database
- PostgreSQL

### ORM
- GORM

### Authentication
- JWT access token
- refresh token
- bcrypt untuk password hashing

### Validation
- go-playground/validator

### Logging
- structured logging menggunakan zap atau slog

### Migration
- golang-migrate

### Dokumentasi
- Swagger / OpenAPI

### Dev & Deployment
- Docker
- Docker Compose

---

## 4. Prinsip Implementasi

Agent coding harus mengikuti prinsip berikut:

1. **Pisahkan concern**
   - handler untuk HTTP
   - service untuk business logic
   - repository untuk query database
   - middleware untuk cross-cutting concern

2. **Jangan taruh logic di handler**
   - handler hanya parsing request dan kirim response
   - business rule ada di service

3. **Jangan akses database langsung dari handler**
   - semua akses data lewat repository

4. **Semua response harus konsisten**
   - success format seragam
   - error format seragam

5. **Semua input harus divalidasi**
   - body
   - query params
   - path params

6. **Gunakan soft delete jika data perlu aman**
   - terutama users, customers, warehouses

7. **Jangan log data sensitif**
   - password
   - token
   - secrets

---

## 5. Proposed Folder Structure

```txt
project-root/
├── cmd/
│   └── api/
│       └── main.go
├── configs/
│   └── config.go
├── internal/
│   ├── app/
│   │   └── app.go
│   ├── auth/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   ├── dto.go
│   │   └── routes.go
│   ├── user/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   ├── model.go
│   │   ├── dto.go
│   │   └── routes.go
│   ├── customer/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   ├── model.go
│   │   ├── dto.go
│   │   └── routes.go
│   ├── warehouse/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   ├── model.go
│   │   ├── dto.go
│   │   └── routes.go
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── rbac.go
│   │   ├── logger.go
│   │   ├── recovery.go
│   │   ├── cors.go
│   │   └── rate_limit.go
│   ├── response/
│   │   ├── success.go
│   │   └── error.go
│   ├── validation/
│   │   └── validator.go
│   ├── database/
│   │   └── postgres.go
│   ├── logger/
│   │   └── logger.go
│   ├── utils/
│   │   ├── pagination.go
│   │   ├── password.go
│   │   └── token.go
│   └── constants/
│       └── roles.go
├── migrations/
├── docs/
│   └── openapi.yaml
├── tests/
├── .env.example
├── docker-compose.yml
├── Dockerfile
├── go.mod
└── README.md
```

---

## 6. Architecture Flow

```txt
HTTP Request
   ↓
Router
   ↓
Middleware
   ↓
Handler
   ↓
Service
   ↓
Repository
   ↓
Database
```

### Tanggung jawab layer

#### Handler
- membaca request body / query / params
- melakukan binding
- memanggil service
- mengirim response

#### Service
- menjalankan business rule
- validasi logika aplikasi
- menentukan aksi create/update/delete
- menyusun hasil akhir untuk handler

#### Repository
- query database
- tidak menyimpan business logic
- hanya fokus data access

#### Middleware
- auth
- role checking
- request logging
- recovery
- CORS
- rate limit

---

## 7. Domain Model

### 7.1 User

Dipakai untuk login dashboard dan pengelolaan akses.

#### Fields
- id
- name
- email
- password
- role
- status
- created_at
- updated_at
- deleted_at

#### Role
- super_admin
- admin
- staff

#### Status
- active
- inactive

#### Rules
- email unique
- password wajib saat create
- password opsional saat update
- `super_admin` tidak boleh dihapus sembarangan
- user nonaktif tidak boleh login

---

### 7.2 Customer

#### Fields
- id
- code
- name
- email
- phone
- address
- city
- province
- status
- created_at
- updated_at
- deleted_at

#### Rules
- `code` unique
- name wajib
- email optional atau unique sesuai kebutuhan implementasi
- status default `active`
- soft delete lebih disarankan daripada hard delete

---

### 7.3 Warehouse

#### Fields
- id
- code
- name
- address
- city
- province
- status
- created_at
- updated_at
- deleted_at

#### Rules
- `code` unique
- name wajib
- status default `active`
- soft delete

---

## 8. API Contract

Gunakan base path:

```txt
/api/v1
```

### 8.1 Auth

#### POST `/auth/login`
Request:
```json
{
  "email": "admin@example.com",
  "password": "secret123"
}
```

Response:
```json
{
  "success": true,
  "message": "Login success",
  "data": {
    "access_token": "jwt-access-token",
    "refresh_token": "jwt-refresh-token",
    "user": {
      "id": 1,
      "name": "Admin",
      "email": "admin@example.com",
      "role": "admin"
    }
  }
}
```

#### POST `/auth/refresh`
Request:
```json
{
  "refresh_token": "jwt-refresh-token"
}
```

#### POST `/auth/logout`
- invalidate refresh token jika token store dipakai

#### GET `/auth/me`
- return current authenticated user

---

### 8.2 Users

#### GET `/users`
Query params:
- `page`
- `limit`
- `search`
- `role`
- `status`
- `sort_by`
- `sort_order`

#### POST `/users`

#### GET `/users/:id`

#### PUT `/users/:id`

#### DELETE `/users/:id`

---

### 8.3 Customers

#### GET `/customers`
Query params:
- `page`
- `limit`
- `search`
- `status`
- `sort_by`
- `sort_order`

#### POST `/customers`

#### GET `/customers/:id`

#### PUT `/customers/:id`

#### DELETE `/customers/:id`

---

### 8.4 Warehouses

#### GET `/warehouses`
Query params:
- `page`
- `limit`
- `search`
- `status`
- `sort_by`
- `sort_order`

#### POST `/warehouses`

#### GET `/warehouses/:id`

#### PUT `/warehouses/:id`

#### DELETE `/warehouses/:id`

---

## 9. Standard Response Format

### Success
```json
{
  "success": true,
  "message": "Success",
  "data": {},
  "meta": {}
}
```

### Error
```json
{
  "success": false,
  "message": "Validation failed",
  "errors": {}
}
```

### Error codes yang wajib distandarkan
- 400 Bad Request
- 401 Unauthorized
- 403 Forbidden
- 404 Not Found
- 409 Conflict
- 422 Validation Error
- 500 Internal Server Error

---

## 10. Database Schema Specification

### users
```txt
id (bigint, pk)
name (varchar)
email (varchar, unique)
password (varchar)
role (varchar)
status (varchar)
created_at (timestamp)
updated_at (timestamp)
deleted_at (timestamp, nullable)
```

Indexes:
- unique email
- index role
- index status

---

### customers
```txt
id (bigint, pk)
code (varchar, unique)
name (varchar)
email (varchar, nullable)
phone (varchar, nullable)
address (text, nullable)
city (varchar, nullable)
province (varchar, nullable)
status (varchar)
created_at (timestamp)
updated_at (timestamp)
deleted_at (timestamp, nullable)
```

Indexes:
- unique code
- index name
- index status

---

### warehouses
```txt
id (bigint, pk)
code (varchar, unique)
name (varchar)
address (text, nullable)
city (varchar, nullable)
province (varchar, nullable)
status (varchar)
created_at (timestamp)
updated_at (timestamp)
deleted_at (timestamp, nullable)
```

Indexes:
- unique code
- index name
- index status

---

## 11. DTO Specification

Setiap module harus punya DTO tersendiri.

### Contoh DTO yang wajib ada
- `CreateUserRequest`
- `UpdateUserRequest`
- `UserResponse`
- `ListUserQuery`

- `CreateCustomerRequest`
- `UpdateCustomerRequest`
- `CustomerResponse`
- `ListCustomerQuery`

- `CreateWarehouseRequest`
- `UpdateWarehouseRequest`
- `WarehouseResponse`
- `ListWarehouseQuery`

### Prinsip DTO
- DTO tidak sama dengan model database
- DTO hanya untuk boundary input/output
- jangan expose password field di response

---

## 12. Validation Rules

### User
- name required
- email required and valid email
- password required on create
- role must be in allowed list
- status must be active or inactive

### Customer
- code required
- name required
- email valid if provided
- status valid enum

### Warehouse
- code required
- name required
- status valid enum

### Query validation
- page minimum 1
- limit range dibatasi
- sort_order hanya asc atau desc

---

## 13. Service Layer Rules

### Auth service
- cek email dan password
- verify password hash
- generate access token
- generate refresh token

### User service
- cek email unique
- hash password saat create
- update password jika dikirim
- cegah delete super_admin jika aturan bisnis melarang

### Customer service
- cek code unique
- handle create/update/delete dengan soft delete
- handle search and pagination

### Warehouse service
- cek code unique
- handle create/update/delete dengan soft delete
- handle search and pagination

---

## 14. Repository Rules

Repository hanya boleh menangani:
- insert
- select
- update
- delete
- count for pagination
- search query

Repository tidak boleh:
- validasi role
- validasi password
- validasi business rule lintas tabel

---

## 15. Middleware List

### Wajib
- recovery
- request logger
- CORS
- auth
- RBAC
- rate limiting

### Optional
- request ID
- body size limit
- audit logger

---

## 16. Error Handling Strategy

Gunakan custom error type atau centralized error mapper.

### Error categories
- validation error
- not found error
- unauthorized error
- forbidden error
- conflict error
- internal error

### Behavior
- handler tidak menampilkan error mentah ke client
- error internal hanya masuk log
- client hanya mendapat pesan aman

---

## 17. Pagination and Search Specification

### Pagination response meta
```json
{
  "page": 1,
  "limit": 10,
  "total": 100,
  "total_pages": 10
}
```

### Search behavior
- search menggunakan `LIKE` atau case-insensitive search
- field search:
  - users: name, email
  - customers: code, name, email
  - warehouses: code, name, city

### Sorting behavior
- default sort by `created_at desc`
- allow `asc` and `desc`

---

## 18. Authentication and Authorization Rules

### Authentication
- login menggunakan email + password
- password disimpan dengan bcrypt
- token access dipakai di header Authorization
- format header:
```txt
Authorization: Bearer <token>
```

### Authorization
- `super_admin` dapat akses penuh
- `admin` dapat akses sebagian besar endpoint
- `staff` hanya akses sesuai izin yang ditentukan

### Middleware behavior
- token tidak valid → 401
- user tidak punya hak → 403
- user tidak ditemukan / inactive → 401 atau 403 sesuai konteks

---

## 19. Development Stages for Agent Coding

Agent coding harus mengerjakan dalam urutan berikut.

### Stage 0 — Bootstrap
Output yang harus dibuat:
- Go module
- folder structure
- main entrypoint
- config loader skeleton
- health check endpoint

### Stage 1 — Infrastructure Core
Output:
- database connection
- logger
- response helper
- error helper
- validator
- router setup
- middleware skeleton

### Stage 2 — Database Foundation
Output:
- migration files
- users table
- customers table
- warehouses table
- seed initial super admin user

### Stage 3 — Auth Module
Output:
- login
- refresh token
- logout
- me endpoint
- auth middleware
- role middleware

### Stage 4 — Users Module
Output:
- CRUD users
- pagination
- search
- filter
- validation
- soft delete

### Stage 5 — Customers Module
Output:
- CRUD customers
- pagination
- search
- filter
- validation
- soft delete

### Stage 6 — Warehouses Module
Output:
- CRUD warehouses
- pagination
- search
- filter
- validation
- soft delete

### Stage 7 — Hardening
Output:
- rate limit
- CORS config
- request ID
- better error mapping
- audit logs if needed

### Stage 8 — Testing
Output:
- service tests
- handler tests
- repository tests
- auth flow tests
- integration tests for CRUD

### Stage 9 — Documentation
Output:
- Swagger spec
- endpoint examples
- auth examples
- request/response examples

### Stage 10 — Docker & Deploy Readiness
Output:
- Dockerfile
- docker-compose
- env example
- production checklist
- runbook

---

## 20. Suggested Implementation Order by File

### First files to create
- `cmd/api/main.go`
- `configs/config.go`
- `internal/database/postgres.go`
- `internal/logger/logger.go`
- `internal/response/success.go`
- `internal/response/error.go`
- `internal/validation/validator.go`
- `internal/middleware/recovery.go`
- `internal/middleware/logger.go`
- `internal/middleware/cors.go`
- `internal/app/app.go`

### Then feature modules
- auth
- user
- customer
- warehouse

---

## 21. Acceptance Criteria

Project dianggap selesai jika:

- server bisa start tanpa error
- DB connection sukses
- migration jalan
- login bekerja
- protected endpoint bisa diakses dengan token valid
- users CRUD selesai
- customers CRUD selesai
- warehouses CRUD selesai
- pagination/search/filter bekerja
- error response konsisten
- docs tersedia
- Docker setup berjalan
- test utama lulus

---

## 22. Definition of Done per Module

Setiap module selesai jika:
- model dibuat
- DTO dibuat
- repository dibuat
- service dibuat
- handler dibuat
- route dibuat
- validation dibuat
- response konsisten
- test dasar tersedia

---

## 23. Coding Rules for Agent

1. Jangan lompat ke fitur berikutnya sebelum stage saat ini selesai.
2. Jangan campur business logic ke handler.
3. Jangan hardcode config.
4. Jangan pakai response yang berbeda-beda.
5. Jangan simpan password plain text.
6. Jangan log secret.
7. Jangan membuat table/model tanpa migration.
8. Jangan membuat endpoint tanpa validation.
9. Jangan menganggap semua user punya akses penuh.
10. Dokumentasikan semua endpoint penting.

---

## 24. Notes for Implementation

Untuk project belajar ini, fokus utama adalah:

- keterbacaan kode
- struktur yang rapi
- alur kerja yang jelas
- keamanan dasar
- konsistensi API
- kemudahan maintenance

Gunakan pendekatan yang sederhana dulu, jangan terlalu banyak abstraction di awal.

---

## 25. Final Instruction for Agent Coding

Implementasi harus mengikuti urutan stage.  
Setiap stage harus selesai dan bisa dijalankan sebelum lanjut ke stage berikutnya.  
Jika ada kebutuhan yang belum jelas, pilih pendekatan paling umum, paling sederhana, dan paling mudah dipelihara.
