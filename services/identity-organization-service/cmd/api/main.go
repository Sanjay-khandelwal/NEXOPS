package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/config"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(); err != nil {
		log.Printf("API server failed: %v", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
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
