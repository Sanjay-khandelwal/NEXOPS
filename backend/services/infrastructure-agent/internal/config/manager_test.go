package config

import (
	"os"
	"testing"
)

func TestLoadManagerLoadsDotEnvWithoutOverridingEnvironment(t *testing.T) {
	t.Chdir(t.TempDir())
	unsetEnv(t, "DATABASE_URL")
	t.Setenv("IDENTITY_SERVICE_URL", "http://identity-from-process:8080")

	err := os.WriteFile(".env", []byte(
		"DATABASE_URL=postgres://user:password@localhost:5432/agent_manager?sslmode=disable\n"+
			"IDENTITY_SERVICE_URL=http://identity-from-file:8080\n",
	), 0600)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadManager()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DatabaseURL != "postgres://user:password@localhost:5432/agent_manager?sslmode=disable" {
		t.Fatalf("database URL = %q, want value from .env", cfg.DatabaseURL)
	}
	if cfg.IdentityServiceURL != "http://identity-from-process:8080" {
		t.Fatalf("identity URL = %q, want process environment value", cfg.IdentityServiceURL)
	}
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()
	value, existed := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if existed {
			_ = os.Setenv(key, value)
			return
		}
		_ = os.Unsetenv(key)
	})
}
