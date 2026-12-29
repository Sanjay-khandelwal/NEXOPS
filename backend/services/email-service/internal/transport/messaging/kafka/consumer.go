package kafk

import (
	"context"
	"fmt"

	kafkago "github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader   *kafkago.Reader
	registry *ConsumerRegistry
}

func NewConsumer(reader *kafkago.Reader,registry *ConsumerRegistry) *Consumer {
	return &Consumer{
		reader:   reader,
		registry: registry,
	}
}

func (c *Consumer) Start(ctx context.Context) error {
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			return err
		}

		service, exists := c.registry.Get(message.Topic)
		if !exists {
			return fmt.Errorf(
				"no service registered for topic: %s",
				message.Topic,
			)
		}

		if err := service(ctx, message.Value); err != nil {
			// Failed processing: don't commit.
			return err
		}

		if err := c.reader.CommitMessages(ctx, message); err != nil {
			return err
		}
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
