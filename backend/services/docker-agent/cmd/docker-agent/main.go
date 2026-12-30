package main

import (
	"log/slog"
	"os"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/bootstrap"
)

var version = "dev"

func main() {
	if err := bootstrap.Run(version); err != nil {
		slog.Error("Docker agent failed", "error", err)
		os.Exit(1)
	}
}
