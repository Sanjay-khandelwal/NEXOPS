package bootstrap

import (
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/transport/cli"
)

func InApp() error {
	if err := cli.Execute(); err != nil {
		return err
	}
	return nil
}
