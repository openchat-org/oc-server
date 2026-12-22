package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/openchat-org/oc-server/internal/tenant/config"
	"github.com/openchat-org/oc-server/internal/tenant/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		authService: service.NewAuthService(cfg),
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	accessToken, err := h.authService.Login(c.Request.Context(), "123")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "login", "access_token": accessToken})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, err := h.authService.Refresh(c.Request.Context(), "123")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "refresh", "refresh_token": refreshToken})
}
