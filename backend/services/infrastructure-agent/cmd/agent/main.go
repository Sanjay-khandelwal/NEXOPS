package main

import (
	"log/slog"
	"os"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/bootstrap"
	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()
	if err := bootstrap.InApp(server); err != nil {
		slog.Error("agent startup failed", "error", err)
		os.Exit(1)
	}
}
