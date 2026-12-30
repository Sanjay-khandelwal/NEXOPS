package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	appidentity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/application/identity"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/config"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/infrastructure/database"
	kafkamessaging "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/infrastructure/messaging/kafka"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/infrastructure/postgres"
	emailverification "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/infrastructure/security/emailverification"
	jwtsecurity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/infrastructure/security/jwt"
	passwordsecurity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/infrastructure/security/password"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/platform"
	transporthttp "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/transport/http"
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

	accessTokenService, err := jwtsecurity.NewJWTService(cfg.JWT.Secret, cfg.JWT.Issuer, cfg.JWT.Expiry)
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

	tokenService, err := appidentity.NewTokenService(
		accessTokenService,
		postgres.NewRefreshTokenRepository(db),
		cfg.JWT.Expiry,
		cfg.JWT.RefreshExpiry,
	)
	if err != nil {
		return fmt.Errorf("configure token service: %w", err)
	}

	kafkaProducer := kafkamessaging.NewProducer(cfg.Kafka.Brokers)
	defer func() {
		if err := kafkaProducer.Close(); err != nil {
			log.Printf("close Kafka producer: %v", err)
		}
	}()

	userRepository := postgres.NewUserRepository(db)
	authService, err := appidentity.NewAuthService(
		userRepository,
		passwordsecurity.NewBcryptPasswordHasher(),
		tokenService,
		kafkaProducer,
		postgres.NewEmailVerificationRepository(db),
		emailverification.NewTokenService(),
	)
	if err != nil {
		return fmt.Errorf("configure auth service: %w", err)
	}
	organizationService := appidentity.NewOrganizationMembershipService(tokenService, userRepository)

	gin.SetMode(cfg.Server.Mode)
	router := transporthttp.NewRouter(authService, organizationService)

	if err := router.Run(fmt.Sprintf(":%d", cfg.Server.Port)); err != nil {
		return fmt.Errorf("run HTTP server: %w", err)
	}
	return nil
}
