package kafka

import (
	"context"
	"fmt"
	"log"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader       *kafkago.Reader
	registry     *ConsumerRegistry
	maxRetries   int
	retryBackoff time.Duration
}

func NewConsumer(reader *kafkago.Reader, registry *ConsumerRegistry, maxRetries int, retryBackoff time.Duration) *Consumer {
	return &Consumer{
		reader:       reader,
		registry:     registry,
		maxRetries:   maxRetries,
		retryBackoff: retryBackoff,
	}
}

func (c *Consumer) Start(ctx context.Context) error {
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch Kafka message: %w", err)
		}

		service, exists := c.registry.Get(message.Topic)
		if !exists {
			return fmt.Errorf(
				"no service registered for topic: %s",
				message.Topic,
			)
		}

		if err := c.process(ctx, message.Topic, service, message.Value); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}

		if err := c.reader.CommitMessages(ctx, message); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("commit Kafka message on topic %q: %w", message.Topic, err)
		}
	}
}

func (c *Consumer) process(ctx context.Context, topic string, service ConsumerFunc, payload []byte) error {
	for {
		var deliveryErr error
		for attempt := 0; attempt <= c.maxRetries; attempt++ {
			deliveryErr = service(ctx, payload)
			if deliveryErr == nil {
				return nil
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if attempt < c.maxRetries {
				if err := waitForRetry(ctx, c.retryBackoff); err != nil {
					return err
				}
			}
		}

		log.Printf(
			"Kafka message on topic %q failed after %d attempts; leaving it uncommitted and retrying in %s: %v",
			topic,
			c.maxRetries+1,
			c.retryBackoff,
			deliveryErr,
		)
		if err := waitForRetry(ctx, c.retryBackoff); err != nil {
			return err
		}
	}
}

func waitForRetry(ctx context.Context, backoff time.Duration) error {
	timer := time.NewTimer(backoff)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
