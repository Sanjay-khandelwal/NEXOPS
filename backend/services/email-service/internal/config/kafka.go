package config

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

type KafkaConfig struct {
	Brokers                []string
	ConsumerGroup          string
	EmailVerificationTopic string
	ConsumerMaxRetries     int
	ConsumerRetryBackoff   time.Duration
}

func loadKafkaConfig() (KafkaConfig, error) {
	rawBrokers := configValue(envKafkaBrokers, defaultKafkaBrokers)
	brokers := strings.Split(rawBrokers, ",")
	for i, broker := range brokers {
		broker = strings.TrimSpace(broker)
		host, portValue, err := net.SplitHostPort(broker)
		if err != nil || host == "" {
			return KafkaConfig{}, fmt.Errorf("configure Kafka: %s must contain comma-separated host:port addresses", envKafkaBrokers)
		}
		port, err := strconv.Atoi(portValue)
		if err != nil || port < 1 || port > 65535 {
			return KafkaConfig{}, fmt.Errorf("configure Kafka: %s contains an invalid broker port", envKafkaBrokers)
		}
		brokers[i] = broker
	}

	retries, err := configInt(envKafkaConsumerMaxRetries, defaultKafkaConsumerMaxRetries, 0, 0)
	if err != nil {
		return KafkaConfig{}, fmt.Errorf("configure Kafka: %w", err)
	}
	backoff, err := configDuration(envKafkaConsumerRetryBackoff, defaultKafkaConsumerRetryBackoff)
	if err != nil {
		return KafkaConfig{}, fmt.Errorf("configure Kafka: %w", err)
	}

	consumerGroup := strings.TrimSpace(configValue(envKafkaConsumerGroup, defaultKafkaConsumerGroup))
	topic := strings.TrimSpace(configValue(envKafkaEmailVerificationTopic, defaultKafkaEmailVerificationTopic))
	if strings.TrimSpace(consumerGroup) == "" || strings.TrimSpace(topic) == "" {
		return KafkaConfig{}, fmt.Errorf("configure Kafka: consumer group and verification topic are required")
	}

	return KafkaConfig{
		Brokers:                brokers,
		ConsumerGroup:          consumerGroup,
		EmailVerificationTopic: topic,
		ConsumerMaxRetries:     retries,
		ConsumerRetryBackoff:   backoff,
	}, nil
}
