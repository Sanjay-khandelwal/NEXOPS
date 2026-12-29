package bootstrap

import (
	"context"
	"log"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/infrastructure/database/posgress"
	kafkaInfra "github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/infrastructure/kafka"
	kafkaTransport "github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/transport/messaging/kafka"
	"github.com/gin-gonic/gin"
)

func NewApp(cfg *config.Config, server *gin.Engine) {

	kafkaReader := kafkaInfra.NewReader(&cfg.Kafka)

	_, err := posgress.Connect(context.Background(), cfg.Postgres)
	if err != nil {
		log.Fatal(err)
	}

	registry := kafkaTransport.NewConsumerRegistry()

	// Register application service methods here.

	consumer := kafkaTransport.NewConsumer(kafkaReader, registry)
	go func() {
		consumer.Start(context.Background())
	}()

	defer func ()  {
		consumer.Close()
	}()

	// run server
	err = server.Run(":" + cfg.Server.Environment)
	if err != nil {
		log.Fatal(err)
	}
}
