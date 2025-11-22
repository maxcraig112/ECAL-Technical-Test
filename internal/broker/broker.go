package broker

import (
	"consumer-service/internal/domain"
	"context"
)

//go:generate mockery --name=Broker --output=mocks --outpkg=mocks

// Broker defines the interface for message broker implementations.
// Both dry and live implementations must satisfy this interface.
type Broker interface {
	// Publish sends a change event to the broker.
	Publish(ctx context.Context, event *domain.ChangeEvent) error

	// Connect establishes connection to the broker.
	Connect(ctx context.Context) error

	// Close terminates the broker connection and releases resources.
	Close() error
}
