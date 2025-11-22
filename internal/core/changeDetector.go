package core

import (
	"consumer-service/internal/domain"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

//go:generate mockery --name=ChangeDetector --output=mocks --outpkg=mocks

type ChangeDetector interface {
	DetectChange(ctx context.Context, oldData, newData *domain.Data) (*domain.ChangeEvent, bool, error)
}

type DefaultChangeDetector struct{}

func NewDefaultChangeDetector() *DefaultChangeDetector {
	return &DefaultChangeDetector{}
}

func (d *DefaultChangeDetector) DetectChange(ctx context.Context, oldData, newData *domain.Data) (*domain.ChangeEvent, bool, error) {
	if newData == nil {
		return nil, false, fmt.Errorf("new data cannot be nil")
	}

	if oldData == nil {
		event := &domain.ChangeEvent{
			EventID:      uuid.New().String(),
			Endpoint:     newData.Endpoint,
			ChangeType:   "created",
			LastUpdated:  time.Now(),
			CurrentData:  newData,
			PreviousData: nil,
		}
		return event, true, nil
	}

	// This comparison might be too simplistic for real world applications, however for this case it is sufficient.
	if oldData.ID == newData.ID {
		return nil, false, nil
	}

	event := &domain.ChangeEvent{
		EventID:      uuid.New().String(),
		Endpoint:     newData.Endpoint,
		ChangeType:   "updated",
		LastUpdated:  time.Now(),
		PreviousData: oldData,
		CurrentData:  newData,
	}

	return event, true, nil
}
