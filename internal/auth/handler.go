package auth

import (
	"net/http"

	"github.com/ary21/golang-starter/internal/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc}
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	res, err := h.svc.Login(req)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Login success", res, nil)
}

func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	token, err := h.svc.RefreshToken(req)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Token refreshed", gin.H{"access_token": token}, nil)
}

func (h *Handler) Me(c *gin.Context) {
	userID, _ := c.Get("user_id")
	res, err := h.svc.GetMe(userID.(uint))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to get user info", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Success", res, nil)
}
