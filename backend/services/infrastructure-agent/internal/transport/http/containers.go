package http

import (
	"context"
	"net/http"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
	"github.com/gin-gonic/gin"
)

type ContainerLister interface {
	ListContainers(ctx context.Context, all bool) ([]domain.Container, error)
}

func NewContainersHandler(service ContainerLister) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		containers, err := service.ListContainers(ctx, c.Query("all") == "true")
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Docker is unreachable"})
			return
		}
		if containers == nil {
			containers = []domain.Container{}
		}
		c.JSON(http.StatusOK, containers)
	}
}
