package config

import (
	"testing"
	"time"
)

func TestLoadPopulatesNestedConfigs(t *testing.T) {
	setValidConfigEnvironment(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Server.Port != 8081 || cfg.Server.Mode != "test" {
		t.Errorf("Server = %+v, want port 8081 and mode test", cfg.Server)
	}
	if cfg.Database.Host != "db.example.test" || cfg.Database.Port != 5433 || cfg.Database.User != "app" {
		t.Errorf("Database = %+v, want configured host, port, and user", cfg.Database)
	}
	if cfg.JWT.Secret != "01234567890123456789012345678901" || cfg.JWT.Expiry != 30*time.Minute {
		t.Errorf("JWT = %+v, want configured secret and 30m expiry", cfg.JWT)
	}
	if len(cfg.Kafka.Brokers) != 2 || cfg.Kafka.Brokers[0] != "kafka-a:9092" || cfg.Kafka.Brokers[1] != "kafka-b:9093" {
		t.Errorf("Kafka brokers = %v, want two trimmed broker addresses", cfg.Kafka.Brokers)
	}
}

func TestLoadRejectsInvalidKafkaBroker(t *testing.T) {
	setValidConfigEnvironment(t)
	t.Setenv(EnvKafkaBrokers, "kafka:70000")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want invalid Kafka broker port error")
	}
}

func setValidConfigEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv(EnvServerPort, "8081")
	t.Setenv(EnvGinMode, "test")
	t.Setenv(EnvDatabaseHost, "db.example.test")
	t.Setenv(EnvDatabasePort, "5433")
	t.Setenv(EnvDatabaseUser, "app")
	t.Setenv(EnvDatabasePassword, "password")
	t.Setenv(EnvDatabaseName, "identity_test")
	t.Setenv(EnvDatabaseSSLMode, "require")
	t.Setenv(EnvJWTSecret, "01234567890123456789012345678901")
	t.Setenv(EnvJWTIssuer, "identity-test")
	t.Setenv(EnvJWTExpiry, "30m")
	t.Setenv(EnvKafkaBrokers, " kafka-a:9092, kafka-b:9093 ")
}
