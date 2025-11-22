package bucket

import (
	"consumer-service/internal/domain"
	"context"
)

//go:generate mockery --name=Bucket --output=mocks --outpkg=mocks

type Bucket interface {
	// Save persists data to storage and returns the storage path.
	Save(ctx context.Context, data *domain.Data) (string, error)

	// GetLatest retrieves the most recent data for a given endpoint.
	GetLatest(ctx context.Context, endpoint string) (*domain.Data, error)
}
