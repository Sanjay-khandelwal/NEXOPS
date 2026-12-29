package kafka

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
)

type ConsumerFunc func(ctx context.Context, payload []byte) error

type ConsumerRegistry struct {
	mu        sync.RWMutex
	consumers map[string]ConsumerFunc
}

func NewConsumerRegistry() *ConsumerRegistry {
	return &ConsumerRegistry{
		consumers: make(map[string]ConsumerFunc),
	}
}

func (r *ConsumerRegistry) Register(topic string, service ConsumerFunc) error {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return errors.New("consumer topic is required")
	}
	if service == nil {
		return errors.New("consumer handler is required")
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.consumers[topic]; exists {
		return errors.New("consumer topic is already registered")
	}
	r.consumers[topic] = service
	return nil
}

func (r *ConsumerRegistry) Get(topic string) (ConsumerFunc, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	service, ok := r.consumers[topic]
	return service, ok
}

func (r *ConsumerRegistry) Topics() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	topics := make([]string, 0, len(r.consumers))
	for topic := range r.consumers {
		topics = append(topics, topic)
	}
	sort.Strings(topics)
	return topics
}
