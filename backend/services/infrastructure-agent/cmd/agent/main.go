package main

import (
	"log"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/config"
)

func main() {
	cfg, err := config.Load("configs/agent.yaml")
	if err != nil {
		log.Fatalf("load agent configuration: %v", err)
	}

	log.Printf("loaded configuration for %s (%s)", cfg.Agent.Name, cfg.Agent.Environment)
}
