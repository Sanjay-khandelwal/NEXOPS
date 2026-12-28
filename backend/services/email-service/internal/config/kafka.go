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
	EmailVerificationDLQ   string
	ConsumerWorkers        int
	ConsumerMaxRetries     int
	ConsumerRetryBackoff   time.Duration
}

func loadKafkaConfig(fileValues map[string]string) (KafkaConfig, error) {
	rawBrokers := configValue(fileValues, envKafkaBrokers, defaultKafkaBrokers)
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

	workers, err := configInt(fileValues, envKafkaConsumerWorkers, defaultKafkaConsumerWorkers, 1, 0)
	if err != nil {
		return KafkaConfig{}, fmt.Errorf("configure Kafka: %w", err)
	}
	retries, err := configInt(fileValues, envKafkaConsumerMaxRetries, defaultKafkaConsumerMaxRetries, 0, 0)
	if err != nil {
		return KafkaConfig{}, fmt.Errorf("configure Kafka: %w", err)
	}
	backoff, err := configDuration(fileValues, envKafkaConsumerRetryBackoff, defaultKafkaConsumerRetryBackoff)
	if err != nil {
		return KafkaConfig{}, fmt.Errorf("configure Kafka: %w", err)
	}

	return KafkaConfig{
		Brokers:                brokers,
		ConsumerGroup:          configValue(fileValues, envKafkaConsumerGroup, defaultKafkaConsumerGroup),
		EmailVerificationTopic: configValue(fileValues, envKafkaEmailVerificationTopic, defaultKafkaEmailVerificationTopic),
		EmailVerificationDLQ:   configValue(fileValues, envKafkaEmailVerificationDLQTopic, defaultKafkaEmailVerificationDLQTopic),
		ConsumerWorkers:        workers,
		ConsumerMaxRetries:     retries,
		ConsumerRetryBackoff:   backoff,
	}, nil
}
