package main

import (
	"log/slog"
	"os"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/bootstrap"
)

func main() {
	if err := bootstrap.Run(); err != nil {
		slog.Error("Docker agent failed", "error", err)
		os.Exit(1)
	}
}
