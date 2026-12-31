package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/config"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/domain"
	dockerclient "github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/infrastructure/docker"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/registration"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/telemetry"
	httptransport "github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/transport/http"
)

func Run(version string) (runErr error) {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load Docker agent configuration: %w", err)
	}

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

	manager, credentials, err := registration.LoadOrEnroll(
		ctx,
		cfg.ManagerURL,
		cfg.EnrollmentTokenFile,
		cfg.StateDirectory,
		version,
	)
	if err != nil {
		return fmt.Errorf("register Docker agent: %w", err)
	}
	agentID := ""
	if credentials != nil {
		agentID = credentials.AgentID
	}
	containerMetrics, err := telemetry.NewContainerMetricsExporter(ctx, agentID, version)
	if err != nil {
		return fmt.Errorf("configure OpenTelemetry container metrics: %w", err)
	}
	if containerMetrics != nil {
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := containerMetrics.Shutdown(shutdownCtx); err != nil {
				runErr = errors.Join(runErr, fmt.Errorf("shut down OpenTelemetry metrics: %w", err))
			}
		}()
	}
	if manager != nil {
		slog.Info("Docker agent enrolled with manager", "agent_id", agentID)
		go reportHeartbeats(ctx, docker, manager, *credentials, version, cfg.HeartbeatInterval)
		go reportContainerCommands(ctx, docker, manager, *credentials)
	}
	if manager != nil || containerMetrics != nil {
		reportCredentials := registration.Credentials{}
		if credentials != nil {
			reportCredentials = *credentials
		}
		go reportContainerEvents(ctx, docker, manager, containerMetrics, reportCredentials, version)
	}

	handler := httptransport.NewRouter(docker, application.NewContainerService(docker))
	server := &http.Server{
		Addr:              cfg.ListenAddress,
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

func reportHeartbeats(
	ctx context.Context,
	docker *dockerclient.Client,
	manager *registration.Client,
	credentials registration.Credentials,
	version string,
	interval time.Duration,
) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		pingCtx, cancelPing := context.WithTimeout(ctx, 2*time.Second)
		runtimeStatus := "connected"
		if err := docker.Ping(pingCtx); err != nil {
			runtimeStatus = "unreachable"
			slog.Warn("Docker daemon is unreachable", "error", err)
		}
		cancelPing()

		heartbeatCtx, cancelHeartbeat := context.WithTimeout(ctx, 5*time.Second)
		if err := manager.Heartbeat(heartbeatCtx, credentials, version, runtimeStatus, nil, nil); err != nil {
			slog.Warn("send agent heartbeat", "error", err)
		}
		cancelHeartbeat()

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func reportContainerEvents(
	ctx context.Context,
	docker *dockerclient.Client,
	manager *registration.Client,
	containerMetrics *telemetry.ContainerMetricsExporter,
	credentials registration.Credentials,
	version string,
) {
	var inventoryMu sync.Mutex
	containerEvents := make(chan dockerclient.ContainerEvent, 128)
	inventoryRequests := make(chan struct{}, 1)

	reportInventory := func() {
		inventoryMu.Lock()
		defer inventoryMu.Unlock()

		collectionCtx, cancelCollection := context.WithTimeout(ctx, 20*time.Second)
		defer cancelCollection()

		containers, err := docker.DiscoverContainers(collectionCtx, true)
		if err != nil {
			slog.Warn("discover Docker container inventory", "error", err)
			return
		}
		if containerMetrics != nil {
			containerMetrics.Record(containers)
		}
		if manager != nil {
			heartbeatCtx, cancelHeartbeat := context.WithTimeout(ctx, 10*time.Second)
			if err := manager.Heartbeat(
				heartbeatCtx,
				credentials,
				version,
				"connected",
				&containers,
				nil,
			); err != nil {
				slog.Warn("report Docker container inventory", "error", err)
			}
			cancelHeartbeat()
		}
	}

	if manager != nil {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case event := <-containerEvents:
					heartbeatCtx, cancelHeartbeat := context.WithTimeout(ctx, 10*time.Second)
					err := manager.Heartbeat(
						heartbeatCtx,
						credentials,
						version,
						"connected",
						nil,
						&domain.ContainerEvent{
							Action:        event.Action,
							ContainerID:   event.ContainerID,
							ContainerName: event.ContainerName,
							OccurredAt:    event.OccurredAt,
						},
					)
					cancelHeartbeat()
					if err != nil {
						slog.Warn("report Docker container event", "action", event.Action, "container_id", event.ContainerID, "error", err)
					}
				}
			}
		}()
	}

	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				reportInventory()
			case <-inventoryRequests:
				reportInventory()
			}
		}
	}()

	for {
		reportInventory()
		err := docker.WatchEvents(ctx, func(event dockerclient.ContainerEvent) {
			if manager != nil {
				select {
				case containerEvents <- event:
				default:
					slog.Warn("Docker container event queue is full; event was not reported", "action", event.Action, "container_id", event.ContainerID)
				}
			}
			select {
			case inventoryRequests <- struct{}{}:
			default:
			}
		})
		if ctx.Err() != nil {
			return
		}
		slog.Warn("Docker event stream ended; reconnecting", "error", err)

		timer := time.NewTimer(5 * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
