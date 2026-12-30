package main

import (
	"log/slog"
	"os"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/bootstrap"
)

func main() {
	if err := bootstrap.Run(); err != nil {
		slog.Error("agent manager failed", "error", err)
		os.Exit(1)
	}
}
