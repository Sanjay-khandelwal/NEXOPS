package main

import (
	"log"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/bootstrap"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	"github.com/gin-gonic/gin"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load env %v", err)
	}

	server := gin.Default()
	if err := bootstrap.NewApp(&cfg, server); err != nil {
		log.Fatalf("email service stopped: %v", err)
	}
}
