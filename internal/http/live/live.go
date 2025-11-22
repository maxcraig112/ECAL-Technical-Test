package live

import (
	"consumer-service/internal/domain"
	"context"
	"fmt"
	"net/http"
	"time"
)

// Client is a live implementation of the APIClient interface
type Client struct {
	httpClient *http.Client
	timeout    time.Duration
}

func New(timeout time.Duration) (*Client, error) {
	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
		timeout: timeout,
	}, nil
}

// FetchData retrieves data from the specified REST endpoint
func (c *Client) FetchData(ctx context.Context, config domain.EndpointConfig) (*domain.Data, error) {
	return nil, fmt.Errorf("TODO: Implement")
}
