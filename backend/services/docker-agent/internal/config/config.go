package config

import (
	"os"
	"strings"
)

const defaultListenAddress = ":8085"

func ListenAddress() string {
	if address := strings.TrimSpace(os.Getenv("AGENT_LISTEN_ADDR")); address != "" {
		return address
	}
	return defaultListenAddress
}
