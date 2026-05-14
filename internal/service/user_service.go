package service

import (
    "context"

    "github.com/google/uuid"
    "github.com/ekonurarifin/myapp/internal/domain"
    "github.com/ekonurarifin/myapp/pkg/password"
)

type userService struct {
    repo domain.UserRepository
}

// NewUserService create new instance of userService
func NewUserService(repo domain.UserRepository) domain.UserService {
    return &userService{repo: repo}
}

func (s *userService) Register(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
    // Check if email already exists
    existingUser, _ := s.repo.FindByEmail(ctx, input.Email)
    if existingUser != nil {
        return nil, domain.ErrAlreadyExists
    }

    // Hash password
    hashedPass, err := password.Hash(input.Password)
    if err != nil {
        return nil, err
    }

    user := &domain.User{
        Name:     input.Name,
        Email:    input.Email,
        Password: hashedPass,
        Role:     input.Role,
        IsActive: true,
    }

    if user.Role == "" {
        user.Role = domain.RoleUser
    }

    if err := s.repo.Create(ctx, user); err != nil {
        return nil, err
    }

    return user, nil
}

func (s *userService) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
    return s.repo.FindByID(ctx, id)
}

func (s *userService) GetAll(ctx context.Context, filter domain.UserFilter) ([]*domain.User, int64, error) {
    return s.repo.FindAll(ctx, filter)
}

func (s *userService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateUserInput) (*domain.User, error) {
    user, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }

    if input.Name != nil {
        user.Name = *input.Name
    }
    if input.Email != nil {
        // Check if new email is taken by another user
        if *input.Email != user.Email {
            existing, _ := s.repo.FindByEmail(ctx, *input.Email)
            if existing != nil {
                return nil, domain.ErrAlreadyExists
            }
        }
        user.Email = *input.Email
    }
    if input.Role != nil {
        user.Role = *input.Role
    }
    if input.IsActive != nil {
        user.IsActive = *input.IsActive
    }
    if input.Password != nil {
        hashed, err := password.Hash(*input.Password)
        if err != nil {
            return nil, err
        }
        user.Password = hashed
    }

    if err := s.repo.Update(ctx, user); err != nil {
        return nil, err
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

    if !password.Check(oldPass, user.Password) {
        return domain.ErrInvalidPassword
    }

    hashed, err := password.Hash(newPass)
    if err != nil {
        return err
    }

    user.Password = hashed
    return s.repo.Update(ctx, user)
}
