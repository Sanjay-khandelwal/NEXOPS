package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/config"
	dockerclient "github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/infrastructure/docker"
	httptransport "github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/transport/http"
)

func Run() (runErr error) {
	docker, err := dockerclient.NewClient()
	if err != nil {
		return fmt.Errorf("create Docker client: %w", err)
	}
	defer func() {
		if err := docker.Close(); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("close Docker client: %w", err))
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	handler := httptransport.NewRouter(docker, application.NewContainerService(docker))
	server := &http.Server{
		Addr:              config.ListenAddress(),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shut down HTTP server: %w", err)
		}
		if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server: %w", err)
		}
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server: %w", err)
		}
	}
	return nil
}
