package dry

import (
	"consumer-service/internal/domain"
	"context"
	"sync"

	"github.com/rs/zerolog"
)

const (
	PublishChannelBufferSize = 100
)

// DryBroker is a  stub implementation of MessageBroker interface
type DryBroker struct {
	connected       bool
	mu              sync.RWMutex
	publishChan     chan *domain.ChangeEvent
	stopChan        chan struct{}
	logger          zerolog.Logger
	publishedEvents []*domain.ChangeEvent
}

// New creates a new dry-run message broker.
func New(logger zerolog.Logger) *DryBroker {
	return &DryBroker{
		connected:       false,
		publishChan:     make(chan *domain.ChangeEvent, PublishChannelBufferSize),
		stopChan:        make(chan struct{}),
		logger:          logger,
		publishedEvents: make([]*domain.ChangeEvent, 0),
	}
}

// Connect establishes connection to broker (simulated)
func (b *DryBroker) Connect(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.logger.Info().Msg("Broker connected (dry run mode)")
	b.connected = true
	go b.processMessages()

	return nil
}

// processMessages is a background goroutine that processes queued messages
func (b *DryBroker) processMessages() {
	for {
		select {
		case event := <-b.publishChan:
			if err := b.publishMessage(event); err != nil {
				b.logger.Error().Err(err).Msg("Failed to publish message")
			}
		case <-b.stopChan:
			return
		}
	}
}

// publishMessage logs the message (simulated publish)
func (b *DryBroker) publishMessage(event *domain.ChangeEvent) error {
	b.mu.Lock()
	b.publishedEvents = append(b.publishedEvents, event)
	b.mu.Unlock()

	b.logger.Debug().
		Str("event_id", event.EventID).
		Str("endpoint", event.Endpoint).
		Str("change_type", event.ChangeType).
		Msg("Message published (dry run)")

	return nil
}

func (b *DryBroker) Publish(ctx context.Context, event *domain.ChangeEvent) error {
	b.mu.RLock()
	if !b.connected {
		b.mu.RUnlock()
		return domain.ErrBrokerNotConnected
	}
	b.mu.RUnlock()

	select {
	case b.publishChan <- event:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (b *DryBroker) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.connected {
		return nil
	}

	close(b.stopChan)
	close(b.publishChan)
	b.connected = false
	b.logger.Info().Msg("Broker connection closed")

	return nil
}
