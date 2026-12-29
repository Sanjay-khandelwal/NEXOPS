package kafka

import (
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	kafkago "github.com/segmentio/kafka-go"
)

type Config struct {
	Brokers []string
	GroupID string
	Topics  []string
}

func NewReader(Kafka *config.KafkaConfig) *kafkago.Reader {
	return kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:     Kafka.Brokers,
		GroupID:     Kafka.ConsumerGroup,
		GroupTopics: GetTopics(),
	})
}
