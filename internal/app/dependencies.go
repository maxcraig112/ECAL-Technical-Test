package app

import (
	"consumer-service/internal/broker"
	dryBroker "consumer-service/internal/broker/dry"
	liveBroker "consumer-service/internal/broker/live"
	bucketPkg "consumer-service/internal/bucket"
	dryBucket "consumer-service/internal/bucket/dry"
	liveBucket "consumer-service/internal/bucket/live"
	httpClient "consumer-service/internal/clients/http"
	dryHTTP "consumer-service/internal/clients/http/dry"
	liveHTTP "consumer-service/internal/clients/http/live"
	"consumer-service/internal/core"
	"fmt"
	"time"

	"github.com/rs/zerolog"
)

const (
	APITimeoutSeconds = 30
	BrokerURL         = "localhost:9092"
	BrokerTopic       = "data-changes"
	S3Bucket          = "consumer-service-data"
)

// Dependencies encapsulates all external dependencies for the consumer service.
type Dependencies struct {
	// APIClient handles HTTP requests to REST endpoints.
	APIClient httpClient.Client
	// Broker handles publishing change events.
	Broker broker.Broker
	// Bucket handles data persistence.
	Bucket bucketPkg.Bucket
	// ChangeDetector detects changes between data snapshots.
	ChangeDetector core.ChangeDetector
}

func InitialiseDependencies(mode string, logger zerolog.Logger) (*Dependencies, error) {
	dryRun := mode != "live"

	var deps *Dependencies

	if dryRun {
		logger.Debug().Msg("Initialising dry-run dependencies")
		deps = &Dependencies{
			APIClient:      dryHTTP.New(),
			Broker:         dryBroker.New(logger),
			Bucket:         dryBucket.New(logger),
			ChangeDetector: core.NewDefaultChangeDetector(),
		}
	} else {
		logger.Debug().Msg("Initialising live dependencies")
		timeout := time.Duration(APITimeoutSeconds) * time.Second
		bucket, err := liveBucket.New(S3Bucket, logger)
		if err != nil {
			return nil, fmt.Errorf("failed to create S3 bucket: %w", err)
		}
		apiClient, err := liveHTTP.New(timeout)
		if err != nil {
			return nil, fmt.Errorf("failed to create HTTP client: %w", err)
		}
		broker, err := liveBroker.New(BrokerURL, BrokerTopic, logger)
		if err != nil {
			return nil, fmt.Errorf("failed to create broker: %w", err)
		}
		deps = &Dependencies{
			APIClient:      apiClient,
			Broker:         broker,
			Bucket:         bucket,
			ChangeDetector: core.NewDefaultChangeDetector(),
		}
	}

	logger.Info().
		Str("mode", mode).
		Msg("Dependencies initialised successfully")

	return deps, nil
}
