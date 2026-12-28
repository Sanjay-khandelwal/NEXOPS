package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafkago.Writer
}

func NewProducer(brokers []string) *Producer {
	return &Producer{
		writer: &kafkago.Writer{
			Addr:         kafkago.TCP(brokers...),
			Balancer:     &kafkago.Hash{},
			RequiredAcks: kafkago.RequireAll,
			Async:        true,
			Completion: func(messages []kafkago.Message, err error) {
				if err == nil {
					return
				}

				topic := "<unknown>"
				if len(messages) > 0 {
					topic = messages[0].Topic
				}
				log.Printf("Kafka publish failed for topic %q: %v", topic, err)
			},
		},
	}
}

func (p *Producer) Publish(ctx context.Context, topic string, key string, value any) error {
	if topic == "" || key == "" {
		return errors.New("topic and key are required")
	}

	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	return p.writer.WriteMessages(ctx, kafkago.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: payload,
		Time:  time.Now().UTC(),
	})
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
