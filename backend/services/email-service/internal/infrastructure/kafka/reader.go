package kafka

import (
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	kafkago "github.com/segmentio/kafka-go"
)

func NewReader(cfg *config.KafkaConfig, topics []string) *kafkago.Reader {
	return kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:     cfg.Brokers,
		GroupID:     cfg.ConsumerGroup,
		GroupTopics: topics,
	})
}
