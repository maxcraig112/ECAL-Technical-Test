package live

import (
	"consumer-service/internal/domain"
	"context"
	"fmt"

	"github.com/rs/zerolog"
)

// LiveBroker is a live Kafka implementation of MessageBroker interface
type LiveBroker struct {
	brokerURL string
	topic     string
	logger    zerolog.Logger
}

// New creates a new live Kafka message broker.
func New(brokerURL, topic string, logger zerolog.Logger) (*LiveBroker, error) {
	return &LiveBroker{
		brokerURL: brokerURL,
		topic:     topic,
		logger:    logger,
	}, nil
}

// Connect establishes connection to broker
func (b *LiveBroker) Connect(ctx context.Context) error {
	return fmt.Errorf("TODO: Implement")
}

func (b *LiveBroker) Publish(ctx context.Context, event *domain.ChangeEvent) error {
	return fmt.Errorf("not implemented")
}

// IsConnected checks if the broker connection is active
func (b *LiveBroker) IsConnected() bool {
	return false
}

// Close terminates the broker connection
func (b *LiveBroker) Close() error {
	return nil
}
