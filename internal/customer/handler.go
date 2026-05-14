package customer

import (
	"net/http"
	"strconv"

	"github.com/ary21/golang-starter/internal/response"
	"github.com/ary21/golang-starter/internal/utils"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc}
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	res, err := h.svc.Create(req)
	if err != nil {
		response.Error(c, http.StatusConflict, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusCreated, "Customer created successfully", res, nil)
}

func (h *Handler) GetAll(c *gin.Context) {
	p := utils.GetPagination(c)
	search := c.Query("search")
	status := c.Query("status")

	res, err := h.svc.FindAll(p, search, status)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to get customers", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Success", res.Rows, res)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	res, err := h.svc.FindByID(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Success", res, nil)
}

func (h *Handler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req UpdateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	res, err := h.svc.Update(uint(id), req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Customer updated successfully", res, nil)
}

func (h *Handler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	err := h.svc.Delete(uint(id))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Customer deleted successfully", nil, nil)
}
