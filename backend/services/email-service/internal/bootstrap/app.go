package bootstrap

import (
	"context"
	"fmt"
	"log"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/infrastructure/database/posgress"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/infrastructure/email"

	kafkaTransport "github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/transport/messaging/kafka"
	"github.com/gin-gonic/gin"
)

func NewApp(cfg *config.Config, server *gin.Engine) {

	_, err := posgress.Connect(context.Background(), cfg.Postgres)
	if err != nil {
		log.Fatal(err)
	}

	//email service

	email.NewResendProvider(&cfg.Email)

	consumer := kafkaTransport.NewRegister(&cfg.Kafka)
	go func() {
		consumer.Start(context.Background())
	}()

	defer func() {
		consumer.Close()
	}()

	// run server
	err = server.Run(fmt.Sprintf(":%d", cfg.Server.Port))
	if err != nil {
		log.Fatal(err)
	}
}
