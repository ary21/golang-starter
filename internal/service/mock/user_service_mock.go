package mock

import (
    "context"

    "github.com/google/uuid"
    "github.com/stretchr/testify/mock"
    "github.com/ekonurarifin/myapp/internal/domain"
)

type MockUserService struct {
    mock.Mock
}

func (m *MockUserService) Register(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
    args := m.Called(ctx, input)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserService) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
    args := m.Called(ctx, id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserService) GetAll(ctx context.Context, filter domain.UserFilter) ([]*domain.User, int64, error) {
    args := m.Called(ctx, filter)
    return args.Get(0).([]*domain.User), args.Get(1).(int64), args.Error(2)
}

func (m *MockUserService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateUserInput) (*domain.User, error) {
    args := m.Called(ctx, id, input)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserService) Delete(ctx context.Context, id uuid.UUID) error {
    args := m.Called(ctx, id)
    return args.Error(0)
}

func (m *MockUserService) ChangePassword(ctx context.Context, id uuid.UUID, oldPass, newPass string) error {
    args := m.Called(ctx, id, oldPass, newPass)
    return args.Error(0)
}
