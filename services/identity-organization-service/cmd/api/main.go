package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	appidentity "github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/application/identity"
	"github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/config"
	"github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/infrastructure/database"
	"github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/infrastructure/postgres"
	jwtsecurity "github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/infrastructure/security/jwt"
	passwordsecurity "github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/infrastructure/security/password"
	"github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/platform"
	"github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/transport/http/handlers"
	"github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/transport/http/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(); err != nil {
		var startupErr platform.StartupError
		if errors.As(err, &startupErr) {
			log.Printf("API server failed during %s: %v", startupErr.Operation(), errors.Unwrap(startupErr))
		} else {
			log.Printf("API server failed: %v", err)
		}
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	tokenService, err := jwtsecurity.NewJWTService(cfg.JWT.Secret, cfg.JWT.Issuer, cfg.JWT.Expiry)
	if err != nil {
		return fmt.Errorf("configure JWT service: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	migrationsDir, err := filepath.Abs("migrations")
	if err != nil {
		return platform.NewStartupError("resolve migrations directory", err)
	}

	if err := database.Migrate(ctx, db, migrationsDir); err != nil {
		return err
	}

	authService, err := appidentity.NewAuthService(
		postgres.NewUserRepository(db),
		passwordsecurity.NewBcryptPasswordHasher(),
		tokenService,
	)
	if err != nil {
		return fmt.Errorf("configure auth service: %w", err)
	}

	gin.SetMode(cfg.Server.Mode)
	router := newRouter(authService)

	if err := router.Run(fmt.Sprintf(":%d", cfg.Server.Port)); err != nil {
		return fmt.Errorf("run HTTP server: %w", err)
	}
	return nil
}

func newRouter(authService appidentity.AuthService) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	routes.RegisterIdentityRoutes(
		router.Group("/api/v1/identity"),
		handlers.NewIdentityHandler(authService),
	)
	return router
}
