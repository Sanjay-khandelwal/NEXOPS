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

	"github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/config"
	"github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/infrastructure/database"
	"github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/platform"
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

	gin.SetMode(cfg.Server.Mode)
	router := newRouter()

	if err := router.Run(fmt.Sprintf(":%d", cfg.Server.Port)); err != nil {
		return fmt.Errorf("run HTTP server: %w", err)
	}
	return nil
}

func newRouter() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	return router
}
