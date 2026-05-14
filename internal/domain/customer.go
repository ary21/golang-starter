package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// CustomerStatus constants
type CustomerStatus string

const (
	CustomerStatusActive   CustomerStatus = "active"
	CustomerStatusInactive CustomerStatus = "inactive"
	CustomerStatusDeleted  CustomerStatus = "deleted"
)

// Customer adalah domain model untuk pelanggan.
type Customer struct {
	ID        uuid.UUID      `json:"id"`
	Name      string         `json:"name"`
	Email     string         `json:"email"`
	Phone     string         `json:"phone"`
	Address   string         `json:"address"`
	Status    CustomerStatus `json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt *time.Time     `json:"deleted_at,omitempty"`
}

// CreateCustomerInput adalah DTO untuk membuat customer baru.
type CreateCustomerInput struct {
	Name    string `json:"name"    validate:"required,min=2,max=255"`
	Email   string `json:"email"   validate:"required,email"`
	Phone   string `json:"phone"   validate:"required,min=10,max=15"`
	Address string `json:"address" validate:"required,min=5,max=500"`
}

// UpdateCustomerInput adalah DTO untuk update data customer.
type UpdateCustomerInput struct {
	Name    *string         `json:"name"    validate:"omitempty,min=2,max=255"`
	Email   *string         `json:"email"   validate:"omitempty,email"`
	Phone   *string         `json:"phone"   validate:"omitempty,min=10,max=15"`
	Address *string         `json:"address" validate:"omitempty,min=5,max=500"`
	Status  *CustomerStatus `json:"status"  validate:"omitempty,oneof=active inactive"`
}

// CustomerFilter untuk pencarian customer.
type CustomerFilter struct {
	Search  string
	Status  CustomerStatus
	Page    int
	Limit   int
	SortBy  string
	SortDir string
}

// CustomerRepository mendefinisikan kontrak akses data untuk customer.
type CustomerRepository interface {
	Create(ctx context.Context, customer *Customer) error
	FindByID(ctx context.Context, id uuid.UUID) (*Customer, error)
	FindByEmail(ctx context.Context, email string) (*Customer, error)
	FindAll(ctx context.Context, filter CustomerFilter) ([]*Customer, int64, error)
	Update(ctx context.Context, customer *Customer) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// CustomerService mendefinisikan kontrak business logic untuk customer.
type CustomerService interface {
	Create(ctx context.Context, input CreateCustomerInput) (*Customer, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Customer, error)
	GetAll(ctx context.Context, filter CustomerFilter) ([]*Customer, int64, error)
	Update(ctx context.Context, id uuid.UUID, input UpdateCustomerInput) (*Customer, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
