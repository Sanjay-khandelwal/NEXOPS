package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/infrastructure/database/posgress"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/infrastructure/email"
	emailtemplate "github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/infrastructure/email/template"
	kafkaInfra "github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/infrastructure/kafka"
	kafkaTransport "github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/transport/messaging/kafka"
	"github.com/gin-gonic/gin"
)

func NewApp(cfg *config.Config, server *gin.Engine) error {
	if cfg == nil {
		return errors.New("application configuration is required")
	}
	if server == nil {
		return errors.New("Gin server is required")
	}

	db, err := posgress.Connect(context.Background(), cfg.Postgres)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("close PostgreSQL connection: %v", err)
		}
	}()

	sender, err := email.NewProvider(&cfg.Email)
	if err != nil {
		return fmt.Errorf("create email provider: %w", err)
	}
	renderer := emailtemplate.NewRenderer()
	emailService, err := application.NewEmailIdentityService(sender, renderer, cfg.Email.VerificationURL)
	if err != nil {
		return fmt.Errorf("create email identity service: %w", err)
	}

	consumer, err := kafkaTransport.NewConsumerFromRegistrations(
		&cfg.Kafka,
		kafkaTransport.HandlerRegistration{
			Topic:   kafkaInfra.TopicEmailVerificationRequested,
			Handler: kafkaTransport.VerificationHandler(emailService),
		},
		kafkaTransport.HandlerRegistration{
			Topic:   kafkaInfra.TopicWelcomeEmailRequested,
			Handler: kafkaTransport.WelcomeHandler(emailService),
		},
	)
	if err != nil {
		return fmt.Errorf("create Kafka consumer: %w", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	consumerDone := make(chan error, 1)
	go func() {
		consumerDone <- consumer.Start(ctx)
	}()
	defer func() {
		cancel()
		if err := consumer.Close(); err != nil {
			log.Printf("close Kafka consumer: %v", err)
		}
	}()

	serverDone := make(chan error, 1)
	go func() {
		serverDone <- server.Run(fmt.Sprintf(":%d", cfg.Server.Port))
	}()

	select {
	case err := <-serverDone:
		cancel()
		<-consumerDone
		if err != nil {
			return fmt.Errorf("run Gin server: %w", err)
		}
		return errors.New("Gin server stopped unexpectedly")
	case err := <-consumerDone:
		if err != nil {
			return fmt.Errorf("Kafka consumer stopped: %w", err)
		}
		return errors.New("Kafka consumer stopped unexpectedly")
	}
}
