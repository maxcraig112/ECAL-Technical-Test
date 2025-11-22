package service

import "context"

// ConsumerService defines the interface for the consumer service lifecycle.
type ConsumerService interface {
	// Start initializes the service and begins polling endpoints.
	Start(ctx context.Context) error

	// Stop gracefully shuts down the service.
	Stop() error
}
