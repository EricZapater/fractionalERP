package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Handler exposes HTTP endpoints for authentication.
type Handler struct {
	service IService
}

// NewHandler creates a new auth handler.
func NewHandler(service IService) *Handler {
	return &Handler{service: service}
}

// Login handles POST /login requests.
func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email i password són obligatoris"})
		return
	}

	resp, err := h.service.Login(req.Email, req.Password)
	if err != nil {
		status := http.StatusUnauthorized
		if err == ErrUserInactive {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
