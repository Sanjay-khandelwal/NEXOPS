package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	domainemail "github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/domain/email"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/infrastructure/email_provider"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/infrastructure/messaging/kafka"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/interfaces/http/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("email service stopped: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	development := strings.EqualFold(strings.TrimSpace(cfg.Server.Environment), "development")
	consoleOnly := development &&
		strings.EqualFold(strings.TrimSpace(cfg.Email.Provider), "resend") &&
		strings.TrimSpace(cfg.Email.ResendAPIKey) == ""
	var sender domainemail.Sender
	if consoleOnly {
		sender = email_provider.NewConsoleSender()
		log.Print("Resend API key is empty; using console-only email delivery in development")
	} else {
		sender, err = email_provider.NewSender(cfg.Email)
		if err != nil {
			return fmt.Errorf("configure email sender: %w", err)
		}
	}
	emailService, err := application.NewEmailService(sender)
	if err != nil {
		return fmt.Errorf("configure email service: %w", err)
	}
	consumer, err := kafka.NewConsumer(
		cfg.Kafka,
		emailService,
		cfg.Email.VerificationURL,
		kafka.ConsumerOptions{
			ConsoleOnly:                    consoleOnly,
			PrintVerificationLinkOnFailure: development,
		},
	)
	if err != nil {
		return fmt.Errorf("configure Kafka consumer: %w", err)
	}

	switch cfg.Server.Environment {
	case "production":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	server := &http.Server{Addr: addr, Handler: routes.New(emailService)}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	consumerErr := make(chan error, 1)
	go func() {
		consumerErr <- consumer.Run(ctx)
	}()
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()
	log.Printf("email service listening on %s", addr)

	select {
	case <-ctx.Done():
		return shutdown(server, consumerErr)
	case err := <-consumerErr:
		if ctx.Err() != nil {
			return shutdownHTTPServer(server)
		}
		stop()
		shutdownErr := shutdownHTTPServer(server)
		if err == nil {
			err = errors.New("Kafka consumer stopped unexpectedly")
		}
		return errors.Join(fmt.Errorf("consume email events: %w", err), shutdownErr)
	case err := <-serverErr:
		stop()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return errors.Join(fmt.Errorf("run HTTP server: %w", err), <-consumerErr)
		}
		return <-consumerErr
	}
}

func shutdown(server *http.Server, consumerErr <-chan error) error {
	serverErr := shutdownHTTPServer(server)
	consumerStopErr := <-consumerErr
	if errors.Is(consumerStopErr, context.Canceled) {
		consumerStopErr = nil
	}
	if consumerStopErr != nil {
		consumerStopErr = fmt.Errorf("stop Kafka consumer: %w", consumerStopErr)
	}
	return errors.Join(serverErr, consumerStopErr)
}

func shutdownHTTPServer(server *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf("shut down HTTP server: %w", err)
	}
	return nil
}
