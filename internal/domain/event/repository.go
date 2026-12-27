package event

import (
	"context"
	"time"

	"awesomeProject/internal/domain/shared"
)

// Repository persists Event aggregates.
type Repository interface {
	Add(ctx context.Context, e *Event) error
	// Update atomically loads the event, applies fn and stores the result.
	Update(ctx context.Context, id shared.ID, fn func(e *Event) error) (*Event, error)
	FindByID(ctx context.Context, id shared.ID) (*Event, error)
	// FindByIDs returns the existing events among ids; unknown ids are skipped.
	FindByIDs(ctx context.Context, ids []shared.ID) ([]*Event, error)
	// ListOpen returns the events people can still join at the given time, soonest first.
	ListOpen(ctx context.Context, now time.Time) ([]*Event, error)
	// ListByHost returns the events created by the host, soonest first.
	ListByHost(ctx context.Context, hostID shared.ID) ([]*Event, error)
}
