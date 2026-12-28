package config

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

type KafkaConfig struct {
	Brokers []string
}

func loadKafkaConfig(fileValues map[string]string) (KafkaConfig, error) {
	rawBrokers := configValue(fileValues, EnvKafkaBrokers, DefaultKafkaBrokers)
	brokers := strings.Split(rawBrokers, ",")
	for i, broker := range brokers {
		broker = strings.TrimSpace(broker)
		host, portValue, err := net.SplitHostPort(broker)
		if err != nil || host == "" {
			return KafkaConfig{}, fmt.Errorf("configure Kafka: %s must contain comma-separated host:port addresses", EnvKafkaBrokers)
		}

		port, err := strconv.Atoi(portValue)
		if err != nil || port < 1 || port > 65535 {
			return KafkaConfig{}, fmt.Errorf("configure Kafka: %s contains an invalid broker port", EnvKafkaBrokers)
		}
		brokers[i] = broker
	}

	return KafkaConfig{Brokers: brokers}, nil
}
