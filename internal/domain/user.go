package domain

import (
    "context"
    "time"

    "github.com/google/uuid"
)

// Role constants
type Role string

const (
    RoleAdmin Role = "admin"
    RoleUser  Role = "user"
)

// User adalah domain model utama.
type User struct {
    ID        uuid.UUID  `json:"id"`
    Name      string     `json:"name"`
    Email     string     `json:"email"`
    Password  string     `json:"-"`
    Role      Role       `json:"role"`
    IsActive  bool       `json:"is_active"`
    CreatedAt time.Time  `json:"created_at"`
    UpdatedAt time.Time  `json:"updated_at"`
    DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// CreateUserInput adalah DTO untuk membuat user baru.
type CreateUserInput struct {
    Name     string `json:"name"     validate:"required,min=2,max=255"`
    Email    string `json:"email"    validate:"required,email"`
    Password string `json:"password" validate:"required,min=8,max=72"`
    Role     Role   `json:"role"     validate:"omitempty,oneof=admin user"`
}

// UpdateUserInput menggunakan pointer fields untuk partial update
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
    SortDir  string
}

// UserRepository mendefinisikan kontrak akses data.
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByID(ctx context.Context, id uuid.UUID) (*User, error)
    FindByEmail(ctx context.Context, email string) (*User, error)
    FindAll(ctx context.Context, filter UserFilter) ([]*User, int64, error)
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id uuid.UUID) error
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
