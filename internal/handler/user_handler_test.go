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
    "github.com/ekonurarifin/myapp/internal/domain"
    "github.com/ekonurarifin/myapp/internal/handler"
    svcmock "github.com/ekonurarifin/myapp/internal/service/mock"
    "github.com/ekonurarifin/myapp/pkg/response"
    "github.com/ekonurarifin/myapp/pkg/validator"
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
