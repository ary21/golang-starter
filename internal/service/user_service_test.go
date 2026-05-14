package service_test

import (
    "context"
    "testing"

    "github.com/google/uuid"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/ekonurarifin/myapp/internal/domain"
    repoMock "github.com/ekonurarifin/myapp/internal/repository/mock"
    "github.com/ekonurarifin/myapp/internal/service"
)

func TestUserService_Register(t *testing.T) {
    t.Run("success register", func(t *testing.T) {
        mockRepo := new(repoMock.MockUserRepository)
        svc := service.NewUserService(mockRepo)

        input := domain.CreateUserInput{
            Name:     "John Doe",
            Email:    "john@example.com",
            Password: "password123",
            Role:     domain.RoleUser,
        }

        mockRepo.On("FindByEmail", mock.Anything, input.Email).Return(nil, domain.ErrNotFound)
        mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)

        user, err := svc.Register(context.Background(), input)

        assert.NoError(t, err)
        assert.Equal(t, input.Email, user.Email)
        assert.Equal(t, input.Name, user.Name)
        mockRepo.AssertExpectations(t)
    })

    t.Run("error email already exists", func(t *testing.T) {
        mockRepo := new(repoMock.MockUserRepository)
        svc := service.NewUserService(mockRepo)

        input := domain.CreateUserInput{
            Email: "existing@example.com",
        }

        mockRepo.On("FindByEmail", mock.Anything, input.Email).Return(&domain.User{Email: input.Email}, nil)

        user, err := svc.Register(context.Background(), input)

        assert.ErrorIs(t, err, domain.ErrAlreadyExists)
        assert.Nil(t, user)
    })
}

func TestUserService_GetByID(t *testing.T) {
    userID := uuid.New()

    t.Run("success found", func(t *testing.T) {
        mockRepo := new(repoMock.MockUserRepository)
        svc := service.NewUserService(mockRepo)
        expectedUser := &domain.User{ID: userID, Email: "test@example.com"}
        mockRepo.On("FindByID", mock.Anything, userID).Return(expectedUser, nil)

        user, err := svc.GetByID(context.Background(), userID)

        assert.NoError(t, err)
        assert.Equal(t, userID, user.ID)
    })

    t.Run("error not found", func(t *testing.T) {
        mockRepo := new(repoMock.MockUserRepository)
        svc := service.NewUserService(mockRepo)
        mockRepo.On("FindByID", mock.Anything, userID).Return(nil, domain.ErrNotFound)

        user, err := svc.GetByID(context.Background(), userID)

        assert.ErrorIs(t, err, domain.ErrNotFound)
        assert.Nil(t, user)
    })
}
