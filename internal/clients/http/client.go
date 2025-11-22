package http

import (
	"consumer-service/internal/domain"
	"context"
)

//go:generate mockery --name=Client --output=mocks --outpkg=mocks

type Client interface {
	// FetchData retrieves data from the specified endpoint.
	FetchData(ctx context.Context, config domain.EndpointConfig) (*domain.Data, error)
}
