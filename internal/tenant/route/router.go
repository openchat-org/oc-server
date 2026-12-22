package route

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/openchat-org/oc-server/internal/tenant/server"
)

func RegisterRoutes(s *server.Server) {
	v1 := s.Router().Group("v1")

	RegisterAuthRoutes(s.Config(), v1)

	health(v1)
}

func health(r *gin.RouterGroup) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}
