package kafk

import "context"

type ConsumerFunc func(ctx context.Context, payload []byte) error

type ConsumerRegistry struct {
	consumers map[string]ConsumerFunc
}

func NewConsumerRegistry() *ConsumerRegistry {
	return &ConsumerRegistry{
		consumers: make(map[string]ConsumerFunc),
	}
}

func (r *ConsumerRegistry) Register(topic string, service ConsumerFunc) {
	r.consumers[topic] = service
}

func (r *ConsumerRegistry) Get(topic string) (ConsumerFunc, bool) {
	service, ok := r.consumers[topic]
	return service, ok
}
