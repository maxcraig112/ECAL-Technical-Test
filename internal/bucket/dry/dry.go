package dry

import (
	"consumer-service/internal/domain"
	"context"
	"fmt"
	"sync"

	"github.com/rs/zerolog"
)

type DryBucket struct {
	mu      sync.RWMutex
	logger  zerolog.Logger
	memData map[string]*domain.Data
}

func New(logger zerolog.Logger) *DryBucket {
	return &DryBucket{
		logger:  logger,
		memData: make(map[string]*domain.Data),
	}
}

func (r *DryBucket) Save(ctx context.Context, data *domain.Data) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.memData[data.Endpoint] = data
	path := fmt.Sprintf("memory://%s/%s", data.Endpoint, data.ID)
	r.logger.Debug().Str("path", path).Str("endpoint", data.Endpoint).Msg("Data saved to memory")
	return path, nil
}

func (r *DryBucket) GetLatest(ctx context.Context, endpoint string) (*domain.Data, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if data, exists := r.memData[endpoint]; exists {
		return data, nil
	}
	return nil, domain.ErrNotFound
}
