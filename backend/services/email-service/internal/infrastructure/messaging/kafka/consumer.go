package kafka

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	kafkago "github.com/segmentio/kafka-go"
)

type Consumer struct {
	config          config.KafkaConfig
	emailService    *application.EmailService
	verificationURL *url.URL
	template        *template.Template
	options         ConsumerOptions
}

type ConsumerOptions struct {
	ConsoleOnly                    bool
	PrintVerificationLinkOnFailure bool
}

func NewConsumer(
	cfg config.KafkaConfig,
	emailService *application.EmailService,
	verificationURL string,
	options ConsumerOptions,
) (*Consumer, error) {
	if emailService == nil {
		return nil, errors.New("email service is required")
	}
	if len(cfg.Brokers) == 0 || strings.TrimSpace(cfg.ConsumerGroup) == "" ||
		strings.TrimSpace(cfg.EmailVerificationTopic) == "" {
		return nil, errors.New("Kafka brokers, group, and event topic are required")
	}
	if cfg.ConsumerMaxRetries < 0 || cfg.ConsumerRetryBackoff <= 0 {
		return nil, errors.New("Kafka retries must be non-negative and retry backoff must be positive")
	}
	baseURL, err := url.Parse(verificationURL)
	if err != nil || !baseURL.IsAbs() || baseURL.Host == "" ||
		(baseURL.Scheme != "https" && baseURL.Scheme != "http") {
		return nil, errors.New("email verification URL must be an absolute HTTP or HTTPS URL")
	}
	emailTemplate, err := template.New("email-verification").Parse(
		`<p>Hello {{.Name}},</p><p>Please verify your email address:</p><p><a href="{{.URL}}">Verify email</a></p><p>This link expires at {{.ExpiresAt}}.</p>`,
	)
	if err != nil {
		return nil, fmt.Errorf("parse verification email template: %w", err)
	}
	return &Consumer{
		config:          cfg,
		emailService:    emailService,
		verificationURL: baseURL,
		template:        emailTemplate,
		options:         options,
	}, nil
}

func (c *Consumer) Run(ctx context.Context) (runErr error) {
	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:        c.config.Brokers,
		GroupID:        c.config.ConsumerGroup,
		Topic:          c.config.EmailVerificationTopic,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: 0,
	})
	defer func() {
		if err := reader.Close(); err != nil && runErr == nil {
			runErr = fmt.Errorf("close Kafka reader: %w", err)
		}
	}()

	for {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch email verification event: %w", err)
		}

		if err := c.process(ctx, reader, message); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
	}
}

func (c *Consumer) process(
	ctx context.Context,
	reader *kafkago.Reader,
	message kafkago.Message,
) error {
	printedLink := false
	for {
		err := deliverWithRetry(
			ctx,
			message.Value,
			c.config.ConsumerMaxRetries,
			c.config.ConsumerRetryBackoff,
			c.deliverEmailVerification,
		)
		if err == nil {
			break
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if c.options.PrintVerificationLinkOnFailure && !printedLink {
			event, decodeErr := decodeEmailVerification(message.Value)
			if decodeErr == nil {
				log.Printf(
					"development-only email verification link (contains a one-time token): %s",
					c.verificationLink(event.VerificationToken),
				)
			} else {
				log.Printf("cannot print development verification link for invalid event payload")
			}
			printedLink = true
		}
		log.Printf(
			"email verification delivery failed after %d attempts; keeping the Kafka event uncommitted and retrying in %s: %v",
			c.config.ConsumerMaxRetries+1,
			c.config.ConsumerRetryBackoff,
			err,
		)
		timer := time.NewTimer(c.config.ConsumerRetryBackoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}

	if err := reader.CommitMessages(ctx, message); err != nil {
		return fmt.Errorf("commit email verification event: %w", err)
	}
	return nil
}

func deliverWithRetry(
	ctx context.Context,
	payload []byte,
	maxRetries int,
	backoff time.Duration,
	deliver func(context.Context, []byte) error,
) error {
	var deliveryErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		deliveryErr = deliver(ctx, payload)
		if deliveryErr == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if attempt == maxRetries {
			break
		}
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return deliveryErr
}
