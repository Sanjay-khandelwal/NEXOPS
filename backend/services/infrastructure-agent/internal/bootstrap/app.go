package bootstrap

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/config"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/infrastructure/identity"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/infrastructure/postgres"
	httptransport "github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/transport/http"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func Run() error {
	cfg, err := config.LoadManager()
	if err != nil {
		return fmt.Errorf("load agent manager configuration: %w", err)
	}

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open agent manager database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("close agent manager database", "error", err)
		}
	}()
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 15*time.Second)
	if err := db.PingContext(startupCtx); err != nil {
		cancelStartup()
		return fmt.Errorf("connect to agent manager database: %w", err)
	}
	if err := postgres.Migrate(startupCtx, db); err != nil {
		cancelStartup()
		return fmt.Errorf("migrate agent manager database: %w", err)
	}
	cancelStartup()

	identityClient, err := identity.NewClient(cfg.IdentityServiceURL)
	if err != nil {
		return fmt.Errorf("configure identity service client: %w", err)
	}
	service := application.NewAgentService(
		postgres.NewAgentRepository(db),
		cfg.EnrollmentTTL,
		cfg.HeartbeatTimeout,
	)
	router := httptransport.NewManagerRouter(service, identityClient)

	server := &http.Server{
		Addr:              cfg.Address,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.ListenAndServe()
	}()

	select {
	case <-signalCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shut down agent manager HTTP server: %w", err)
		}
		err := <-serveErr
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve agent manager HTTP: %w", err)
		}
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve agent manager HTTP: %w", err)
		}
	}
	return nil
}
