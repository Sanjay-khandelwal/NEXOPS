package kafka

import (
	"errors"
	"fmt"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	kafkaInfra "github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/infrastructure/kafka"
)

type HandlerRegistration struct {
	Topic   string
	Handler ConsumerFunc
}

func NewConsumerFromRegistrations(cfg *config.KafkaConfig, registrations ...HandlerRegistration) (*Consumer, error) {
	if cfg == nil {
		return nil, errors.New("Kafka configuration is required")
	}
	if len(cfg.Brokers) == 0 || cfg.ConsumerGroup == "" ||
		cfg.ConsumerMaxRetries < 0 || cfg.ConsumerRetryBackoff <= 0 {
		return nil, errors.New("Kafka brokers, consumer group, retry count, and retry backoff must be configured")
	}
	if len(registrations) == 0 {
		return nil, errors.New("at least one Kafka handler registration is required")
	}

	registry := NewConsumerRegistry()
	for _, registration := range registrations {
		if err := registry.Register(registration.Topic, registration.Handler); err != nil {
			return nil, fmt.Errorf("register Kafka handler for topic %q: %w", registration.Topic, err)
		}
	}

	kafkaReader := kafkaInfra.NewReader(cfg, registry.Topics())
	return NewConsumer(kafkaReader, registry, cfg.ConsumerMaxRetries, cfg.ConsumerRetryBackoff), nil
}
