package http

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type DockerPinger interface {
	Ping(ctx context.Context) error
}

func NewHealthHandler(pinger DockerPinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := pinger.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "docker": "unreachable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "docker": "connected"})
	}
}
