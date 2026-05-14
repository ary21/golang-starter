package service

import (
	"context"

	"github.com/ekonurarifin/myapp/internal/domain"
	"github.com/google/uuid"
)

type customerService struct {
	repo domain.CustomerRepository
}

// NewCustomerService create new instance of customerService
func NewCustomerService(repo domain.CustomerRepository) domain.CustomerService {
	return &customerService{repo: repo}
}

func (s *customerService) Create(ctx context.Context, input domain.CreateCustomerInput) (*domain.Customer, error) {
	// Check if email already exists
	existing, _ := s.repo.FindByEmail(ctx, input.Email)
	if existing != nil {
		return nil, domain.ErrAlreadyExists
	}

	customer := &domain.Customer{
		Name:    input.Name,
		Email:   input.Email,
		Phone:   input.Phone,
		Address: input.Address,
		Status:  domain.CustomerStatusActive,
	}

	if err := s.repo.Create(ctx, customer); err != nil {
		return nil, err
	}

	return customer, nil
}

func (s *customerService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Customer, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *customerService) GetAll(ctx context.Context, filter domain.CustomerFilter) ([]*domain.Customer, int64, error) {
	// Set default pagination
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 10
	}

	return s.repo.FindAll(ctx, filter)
}

func (s *customerService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateCustomerInput) (*domain.Customer, error) {
	customer, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		customer.Name = *input.Name
	}
	if input.Email != nil {
		// Check if new email is taken by another customer
		if *input.Email != customer.Email {
			existing, _ := s.repo.FindByEmail(ctx, *input.Email)
			if existing != nil {
				return nil, domain.ErrAlreadyExists
			}
		}
		customer.Email = *input.Email
	}
	if input.Phone != nil {
		customer.Phone = *input.Phone
	}
	if input.Address != nil {
		customer.Address = *input.Address
	}
	if input.Status != nil {
		customer.Status = *input.Status
	}

	if err := s.repo.Update(ctx, customer); err != nil {
		return nil, err
	}

	return customer, nil
}

func (s *customerService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *customerService) BulkDelete(ctx context.Context, ids []uuid.UUID) error {
	for _, id := range ids {
		if err := s.repo.Delete(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *customerService) BulkUpdate(ctx context.Context, updates map[uuid.UUID]domain.UpdateCustomerInput) error {
	for id, input := range updates {
		if _, err := s.Update(ctx, id, input); err != nil {
			return err
		}
	}
	return nil
}

// change status
func (s *customerService) ChangeStatus(ctx context.Context, id uuid.UUID, status domain.CustomerStatus) (*domain.Customer, error) {
	customer, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	customer.Status = status

	if err := s.repo.Update(ctx, customer); err != nil {
		return nil, err
	}

	return customer, nil
}
