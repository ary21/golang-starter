package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/ekonurarifin/myapp/internal/domain"
	"github.com/ekonurarifin/myapp/pkg/pagination"
	"github.com/ekonurarifin/myapp/pkg/response"
	"github.com/ekonurarifin/myapp/pkg/validator"
)

type CustomerHandler struct {
	service   domain.CustomerService
	validator *validator.CustomValidator
}

func NewCustomerHandler(service domain.CustomerService, v *validator.CustomValidator) *CustomerHandler {
	return &CustomerHandler{
		service:   service,
		validator: v,
	}
}

func (h *CustomerHandler) RegisterRoutes(r chi.Router) {
	r.Route("/customers", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.GetAll)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetByID)
			r.Put("/", h.Update)
			r.Delete("/", h.Delete)
		})
	})
}

// Create handle POST /customers
// @Summary Create a new customer
// @Description Register a new customer in the system
// @Tags customers
// @Accept json
// @Produce json
// @Param customer body domain.CreateCustomerInput true "Customer Info"
// @Success 201 {object} response.APIResponse
// @Failure 400 {object} response.APIResponse
// @Failure 422 {object} response.APIResponse
// @Router /customers [post]
func (h *CustomerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateCustomerInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if err := h.validator.Validate(input); err != nil {
		h.validator.ErrorResponse(w, err)
		return
	}

	customer, err := h.service.Create(r.Context(), input)
	if err != nil {
		if err == domain.ErrAlreadyExists {
			response.Error(w, http.StatusConflict, "Email already exists", nil)
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(w, http.StatusCreated, "Customer created successfully", customer)
}

// GetAll handle GET /customers
// @Summary List all customers
// @Description Get a paginated list of customers with optional filters
// @Tags customers
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param search query string false "Search by name, email, or phone"
// @Param status query string false "Filter by status" Enums(active, inactive)
// @Success 200 {object} response.APIResponse
// @Router /customers [get]
func (h *CustomerHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	page, limit := pagination.Params(r)
	filter := domain.CustomerFilter{
		Search: r.URL.Query().Get("search"),
		Status: domain.CustomerStatus(r.URL.Query().Get("status")),
		Page:   page,
		Limit:  limit,
	}

	customers, total, err := h.service.GetAll(r.Context(), filter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	meta := pagination.BuildMeta(total, page, limit)
	response.JSON(w, http.StatusOK, true, "Customers retrieved successfully", customers, nil, meta)
}

// GetByID handle GET /customers/{id}
// @Summary Get customer by ID
// @Description Get detailed information about a customer
// @Tags customers
// @Produce json
// @Param id path string true "Customer ID (UUID)"
// @Success 200 {object} response.APIResponse
// @Failure 404 {object} response.APIResponse
// @Router /customers/{id} [get]
func (h *CustomerHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid customer ID format", nil)
		return
	}

	customer, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if err == domain.ErrNotFound {
			response.Error(w, http.StatusNotFound, "Customer not found", nil)
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(w, http.StatusOK, "Customer retrieved successfully", customer)
}

// Update handle PUT /customers/{id}
// @Summary Update customer data
// @Description Update existing customer information
// @Tags customers
// @Accept json
// @Produce json
// @Param id path string true "Customer ID (UUID)"
// @Param customer body domain.UpdateCustomerInput true "Customer Update Info"
// @Success 200 {object} response.APIResponse
// @Failure 400 {object} response.APIResponse
// @Failure 404 {object} response.APIResponse
// @Router /customers/{id} [put]
func (h *CustomerHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid customer ID format", nil)
		return
	}

	var input domain.UpdateCustomerInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if err := h.validator.Validate(input); err != nil {
		h.validator.ErrorResponse(w, err)
		return
	}

	customer, err := h.service.Update(r.Context(), id, input)
	if err != nil {
		if err == domain.ErrNotFound {
			response.Error(w, http.StatusNotFound, "Customer not found", nil)
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(w, http.StatusOK, "Customer updated successfully", customer)
}

// Delete handle DELETE /customers/{id}
// @Summary Soft delete customer
// @Description Mark a customer as deleted in the system
// @Tags customers
// @Produce json
// @Param id path string true "Customer ID (UUID)"
// @Success 200 {object} response.APIResponse
// @Failure 404 {object} response.APIResponse
// @Router /customers/{id} [delete]
func (h *CustomerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid customer ID format", nil)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if err == domain.ErrNotFound {
			response.Error(w, http.StatusNotFound, "Customer not found", nil)
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(w, http.StatusOK, "Customer deleted successfully", nil)
}
