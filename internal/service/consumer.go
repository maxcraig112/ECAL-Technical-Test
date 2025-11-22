package service

import (
	"consumer-service/internal/app"
	"consumer-service/internal/broker"
	"consumer-service/internal/bucket"
	"consumer-service/internal/clients/http"
	"consumer-service/internal/core"
	"consumer-service/internal/domain"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

const (
	// DefaultPollTimeout is the default timeout for API polling operations.
	DefaultPollTimeout = 30 * time.Second
	// GracefulShutdownTimeout is the maximum time to wait for graceful shutdown.
	GracefulShutdownTimeout = 30 * time.Second
)

type Consumer struct {
	apiClient      http.Client
	broker         broker.Broker
	bucket         bucket.Bucket
	changeDetector core.ChangeDetector
	logger         zerolog.Logger
	endpoints      []domain.EndpointConfig
	stopChan       chan struct{}
	wg             sync.WaitGroup
	ctx            context.Context
	cancel         context.CancelFunc
}

func NewConsumer(deps *app.Dependencies, endpoints []domain.EndpointConfig, logger zerolog.Logger) (*Consumer, error) {
	return &Consumer{
		apiClient:      deps.APIClient,
		broker:         deps.Broker,
		bucket:         deps.Bucket,
		changeDetector: deps.ChangeDetector,
		logger:         logger,
		endpoints:      endpoints,
		stopChan:       make(chan struct{}),
	}, nil
}

func (c *Consumer) Start(ctx context.Context) error {
	c.logger.Info().Msg("Starting consumer service")

	// Create cancellable context for the consumer lifecycle
	c.ctx, c.cancel = context.WithCancel(ctx)

	if err := c.broker.Connect(c.ctx); err != nil {
		return fmt.Errorf("failed to connect to broker: %w", err)
	}

	c.logger.Info().Msg("Broker connected successfully")

	enabledCount := 0
	for _, endpoint := range c.endpoints {
		c.wg.Add(1)
		enabledCount++
		go c.poll(endpoint)
		c.logger.Info().
			Str("endpoint", endpoint.Name).
			Str("url", endpoint.URL).
			Int("interval_sec", endpoint.PollIntervalSec).
			Msg("Started polling endpoint")
	}

	c.logger.Info().Int("enabled_endpoints", enabledCount).Msg("Consumer service started successfully")

	return nil
}

func (c *Consumer) poll(endpoint domain.EndpointConfig) {
	defer c.wg.Done()

	c.logger.Debug().
		Str("endpoint", endpoint.Name).
		Msg("Poll goroutine started")

	ticker := time.NewTicker(time.Duration(endpoint.PollIntervalSec) * time.Second)
	defer ticker.Stop()

	for {
		// Create a timeout context for this poll iteration
		ctx, cancel := context.WithTimeout(c.ctx, DefaultPollTimeout)

		// Fetch new data from API
		newData, err := c.apiClient.FetchData(ctx, endpoint)
		if err != nil {
			c.logger.Error().
				Err(err).
				Str("endpoint", endpoint.Name).
				Str("url", endpoint.URL).
				Msg("Failed to fetch data from endpoint")
			cancel()
			select {
			case <-ticker.C:
				continue
			case <-c.stopChan:
				return
			case <-c.ctx.Done():
				return
			}
		}

		// Retrieve the latest stored data for comparison
		oldData, err := c.bucket.GetLatest(ctx, endpoint.Name)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			c.logger.Warn().
				Err(err).
				Str("endpoint", endpoint.Name).
				Msg("Failed to retrieve latest data")
		}

		// Detect changes
		changeEvent, hasChanged, err := c.changeDetector.DetectChange(ctx, oldData, newData)
		if err != nil {
			c.logger.Error().
				Err(err).
				Str("endpoint", endpoint.Name).
				Msg("Failed to detect changes")
			cancel()
			select {
			case <-ticker.C:
				continue
			case <-c.stopChan:
				return
			case <-c.ctx.Done():
				return
			}
		}

		if hasChanged {
			c.logger.Info().
				Str("endpoint", endpoint.Name).
				Str("change_type", changeEvent.ChangeType).
				Msg("Change detected")

			// Save the new data
			storagePath, err := c.bucket.Save(ctx, newData)
			if err != nil {
				c.logger.Error().
					Err(err).
					Str("endpoint", endpoint.Name).
					Msg("Failed to save data")
			} else {
				changeEvent.StoragePath = storagePath
				c.logger.Debug().
					Str("endpoint", endpoint.Name).
					Str("storage_path", storagePath).
					Msg("Data saved successfully")
			}

			// Publish change event
			if err := c.broker.Publish(ctx, changeEvent); err != nil {
				c.logger.Error().
					Err(err).
					Str("endpoint", endpoint.Name).
					Str("event_id", changeEvent.EventID).
					Msg("Failed to publish change event")
			} else {
				c.logger.Info().
					Str("endpoint", endpoint.Name).
					Str("event_id", changeEvent.EventID).
					Msg("Change event published successfully")
			}
		} else {
			c.logger.Debug().
				Str("endpoint", endpoint.Name).
				Msg("No changes detected")
		}

		cancel()

		select {
		case <-ticker.C:
			// Continue to next poll
		case <-c.stopChan:
			c.logger.Debug().
				Str("endpoint", endpoint.Name).
				Msg("Poll goroutine stopping")
			return
		case <-c.ctx.Done():
			c.logger.Debug().
				Str("endpoint", endpoint.Name).
				Msg("Poll goroutine cancelled")
			return
		}
	}
}

// Stop gracefully shuts down the consumer service.
// It waits for all polling goroutines to complete with a timeout.
func (c *Consumer) Stop() error {
	c.logger.Info().Msg("Stopping consumer service")

	// Signal all goroutines to stop
	close(c.stopChan)
	if c.cancel != nil {
		c.cancel()
	}

	// Wait for all goroutines to finish with timeout
	done := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		c.logger.Info().Msg("All polling goroutines stopped")
	case <-time.After(GracefulShutdownTimeout):
		c.logger.Warn().
			Dur("timeout", GracefulShutdownTimeout).
			Msg("Graceful shutdown timeout exceeded, forcing stop")
	}

	// Close broker connection
	if err := c.broker.Close(); err != nil {
		c.logger.Error().Err(err).Msg("Failed to close broker connection")
		return fmt.Errorf("failed to close broker: %w", err)
	}

	c.logger.Info().Msg("Consumer service stopped successfully")
	return nil
}
