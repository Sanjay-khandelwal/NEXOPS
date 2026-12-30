package bootstrap

import (
	"fmt"
	"log/slog"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/config"
	dockerclient "github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/infrastructure/docker"
	httptransport "github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/transport/http"
	"github.com/gin-gonic/gin"
)

func InApp(server *gin.Engine) error {
	cfg, err := config.Load("configs/agent.yaml")
	if err != nil {
		return fmt.Errorf("load agent configuration: %w", err)
	}

	slog.Info("loaded agent configuration", "name", cfg.Agent.Name, "environment", cfg.Agent.Environment)

	client, err := dockerclient.NewClient()
	if err != nil {
		return fmt.Errorf("create Docker client: %w", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			slog.Error("close Docker client", "error", err)
		}
	}()

	service := application.NewContainerService(client)
	server.GET("/api/v1/containers", httptransport.NewContainersHandler(service))
	err = server.Run(":8085")
	if err != nil {
		return fmt.Errorf("run HTTP server: %w", err)
	}
	return nil
}
