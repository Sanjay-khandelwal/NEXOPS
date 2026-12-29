package kafk

import (
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	kafkaInfra "github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/infrastructure/kafka"
)

func NewRegister(cfg *config.KafkaConfig) *Consumer {
	
	kafkaReader := kafkaInfra.NewReader(cfg)
	registry := NewConsumerRegistry()

	consumer := NewConsumer(kafkaReader, registry)
	return consumer
}
