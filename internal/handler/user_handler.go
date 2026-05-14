package handler

import (
    "encoding/json"
    "net/http"

    "github.com/go-chi/chi/v5"
    "github.com/ekonurarifin/myapp/internal/domain"
    "github.com/ekonurarifin/myapp/pkg/pagination"
    "github.com/ekonurarifin/myapp/pkg/response"
    "github.com/ekonurarifin/myapp/pkg/validator"
)

type UserHandler struct {
    service   domain.UserService
    validator *validator.CustomValidator
}

func NewUserHandler(service domain.UserService, v *validator.CustomValidator) *UserHandler {
    return &UserHandler{
        service:   service,
        validator: v,
    }
}

func (h *UserHandler) RegisterRoutes(r chi.Router) {
    r.Route("/users", func(r chi.Router) {
        r.Post("/", h.Create)
        r.Get("/", h.GetAll)
    })
}

// Create handle POST /users
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
    var input domain.CreateUserInput
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        response.Error(w, http.StatusBadRequest, "Invalid request body", nil)
        return
    }

    if err := h.validator.Validate(input); err != nil {
        h.validator.ErrorResponse(w, err)
        return
    }

    user, err := h.service.Register(r.Context(), input)
    if err != nil {
        if err == domain.ErrAlreadyExists {
            response.Error(w, http.StatusConflict, err.Error(), nil)
            return
        }
        response.Error(w, http.StatusInternalServerError, err.Error(), nil)
        return
    }

    response.Success(w, http.StatusCreated, "User created successfully", user)
}

// GetAll handle GET /users
func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
    page, limit := pagination.Params(r)
    filter := domain.UserFilter{
        Search: r.URL.Query().Get("search"),
        Page:   page,
        Limit:  limit,
    }

    users, total, err := h.service.GetAll(r.Context(), filter)
    if err != nil {
        response.Error(w, http.StatusInternalServerError, err.Error(), nil)
        return
    }

    meta := pagination.BuildMeta(total, page, limit)
    response.JSON(w, http.StatusOK, true, "Users retrieved successfully", users, nil, meta)
}
