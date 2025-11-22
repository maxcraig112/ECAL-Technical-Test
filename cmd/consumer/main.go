package main

import (
	"consumer-service/internal/app"
	"consumer-service/internal/domain"
	"consumer-service/internal/service"
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var endpoints = []domain.EndpointConfig{
	{
		Name:            "users-api",
		URL:             "https://dummy-endpoint.com/users",
		Method:          "GET",
		PollIntervalSec: 10,
	},
}

func main() {
	logger := app.InitialiseLogger()
	args := app.ParseCLIArgs()

	logger.Info().Str("mode", args.Mode).Msg("Starting consumer service")

	// initialise dependencies
	deps, err := app.InitialiseDependencies(args.Mode, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to initialise dependencies")
	}

	// initialise the consumer
	consumer, err := service.NewConsumer(deps, endpoints, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to create consumer")
	}

	// Start the consumer service
	ctx := context.Background()
	if err := consumer.Start(ctx); err != nil {
		logger.Fatal().Err(err).Msg("Failed to start consumer service")
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// End the consumer service after the specified duration
	if args.DurationSec > 0 {
		time.AfterFunc(time.Duration(args.DurationSec)*time.Second, func() { sigChan <- syscall.SIGTERM })
	}

	<-sigChan
	if err := consumer.Stop(); err != nil {
		logger.Error().Err(err).Msg("Error stopping consumer")
	}
}
