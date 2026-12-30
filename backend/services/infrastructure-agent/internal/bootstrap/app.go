package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/config"
	dockerclient "github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/infrastructure/docker"
)

func InApp() error {
	cfg, err := config.Load("configs/agent.yaml")
	if err != nil {
		return fmt.Errorf("load agent configuration: %w", err)
	}

	slog.Info("loaded agent configuration", "name", cfg.Agent.Name, "environment", cfg.Agent.Environment)

	client, err := dockerclient.NewClient()
	if err != nil {
		return fmt.Errorf("create Docker client: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := client.Ping(ctx); err != nil {
		slog.Warn("Docker is unreachable", "error", err)
		return nil
	}

	slog.Info("connected to Docker")
	return nil
}
