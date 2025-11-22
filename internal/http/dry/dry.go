package dry

import (
	"consumer-service/internal/domain"
	"context"
	"time"

	"github.com/google/uuid"
)

type Client struct {
	callCount int
}

func New() *Client {
	return &Client{}
}

func (c *Client) FetchData(ctx context.Context, config domain.EndpointConfig) (*domain.Data, error) {
	c.callCount++

	content := map[string]interface{}{
		"status":  "ok",
		"message": "Simulated API response",
		"value":   c.callCount,
	}

	return &domain.Data{
		ID:          uuid.New().String(),
		Endpoint:    config.Name,
		Content:     content,
		LastUpdated: time.Now(),
	}, nil
}
