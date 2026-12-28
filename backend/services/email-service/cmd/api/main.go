package main

import (
	"fmt"
	"log"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/interfaces/http/routes"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("email service listening on %s", addr)
	if err := routes.New().Run(addr); err != nil {
		log.Fatalf("run HTTP server: %v", err)
	}
}
