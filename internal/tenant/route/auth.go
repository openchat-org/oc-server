package route

import (
	"github.com/gin-gonic/gin"
	"github.com/openchat-org/oc-server/internal/tenant/config"
	"github.com/openchat-org/oc-server/internal/tenant/handler"
)

func RegisterAuthRoutes(cfg *config.Config, r *gin.RouterGroup) {
	h := handler.NewAuthHandler(cfg)

	r.POST("/auth/login", h.Login)
	r.POST("/auth/refresh", h.Refresh)
}
