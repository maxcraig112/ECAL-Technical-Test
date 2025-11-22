package http

import (
	"consumer-service/internal/domain"
	"context"
)

type Client interface {
	// FetchData retrieves data from the specified endpoint.
	FetchData(ctx context.Context, config domain.EndpointConfig) (*domain.Data, error)
}
