package config

import (
	"testing"
	"time"
)

func TestLoadBuildsNestedEnvironmentConfig(t *testing.T) {
	t.Setenv(envAppEnvironment, "test")
	t.Setenv(envAppPort, "8084")
	t.Setenv(envEmailProvider, " RESEND ")
	t.Setenv(envEmailRequestTimeout, "20s")
	t.Setenv(envResendAPIKey, "test-key")
	t.Setenv(envResendFromEmail, "verify@example.test")
	t.Setenv(envResendFromName, "Test")
	t.Setenv(envEmailVerificationURL, "https://example.test/verify")
	t.Setenv(envKafkaBrokers, " kafka-a:9092, kafka-b:9093 ")
	t.Setenv(envKafkaConsumerGroup, "email-test")
	t.Setenv(envKafkaEmailVerificationTopic, "identity.email.verification.test")
	t.Setenv(envKafkaConsumerMaxRetries, "4")
	t.Setenv(envKafkaConsumerRetryBackoff, "2s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Server.Environment != "test" || cfg.Server.Port != 8084 {
		t.Errorf("Server = %+v, want test environment and port 8084", cfg.Server)
	}
	if cfg.Email.Provider != "resend" || cfg.Email.RequestTimeout != 20*time.Second {
		t.Errorf("Email = %+v, want normalized provider and 20s timeout", cfg.Email)
	}
	if cfg.Kafka.ConsumerMaxRetries != 4 || cfg.Kafka.ConsumerRetryBackoff != 2*time.Second {
		t.Errorf("Kafka = %+v, want configured retries and backoff", cfg.Kafka)
	}
	if len(cfg.Kafka.Brokers) != 2 || cfg.Kafka.Brokers[0] != "kafka-a:9092" || cfg.Kafka.Brokers[1] != "kafka-b:9093" {
		t.Errorf("Kafka brokers = %v, want two trimmed broker addresses", cfg.Kafka.Brokers)
	}
}

func TestLoadRejectsInvalidBrokerPort(t *testing.T) {
	t.Setenv(envKafkaBrokers, "kafka:70000")
	t.Setenv(envKafkaConsumerGroup, "email-test")
	t.Setenv(envKafkaEmailVerificationTopic, "verification")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want invalid broker port error")
	}
}
