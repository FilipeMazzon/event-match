package memory

import (
	"context"
	"slices"
	"sync"
	"time"

	"awesomeProject/internal/domain/event"
	"awesomeProject/internal/domain/shared"
)

type EventRepository struct {
	mu   sync.RWMutex
	byID map[shared.ID]event.Snapshot
}

func NewEventRepository() *EventRepository {
	return &EventRepository{byID: make(map[shared.ID]event.Snapshot)}
}

func (r *EventRepository) Add(_ context.Context, e *event.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := e.Snapshot()
	r.byID[s.ID] = s
	return nil
}

func (r *EventRepository) Update(_ context.Context, id shared.ID, fn func(e *event.Event) error) (*event.Event, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.byID[id]
	if !ok {
		return nil, event.ErrNotFound
	}
	e := event.Rehydrate(current)
	if err := fn(e); err != nil {
		return nil, err
	}
	r.byID[id] = e.Snapshot()
	return e, nil
}

func (r *EventRepository) FindByID(_ context.Context, id shared.ID) (*event.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.byID[id]
	if !ok {
		return nil, event.ErrNotFound
	}
	return event.Rehydrate(s), nil
}

func (r *EventRepository) FindByIDs(_ context.Context, ids []shared.ID) ([]*event.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	events := make([]*event.Event, 0, len(ids))
	seen := make(map[shared.ID]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		if s, ok := r.byID[id]; ok {
			events = append(events, event.Rehydrate(s))
		}
	}
	return events, nil
}

func (r *EventRepository) ListOpen(_ context.Context, now time.Time) ([]*event.Event, error) {
	return r.list(func(e *event.Event) bool { return e.IsOpenAt(now) }), nil
}

func (r *EventRepository) ListByHost(_ context.Context, hostID shared.ID) ([]*event.Event, error) {
	return r.list(func(e *event.Event) bool { return e.HostID() == hostID }), nil
}

func (r *EventRepository) list(keep func(*event.Event) bool) []*event.Event {
	r.mu.RLock()
	defer r.mu.RUnlock()
	events := make([]*event.Event, 0)
	for _, s := range r.byID {
		if e := event.Rehydrate(s); keep(e) {
			events = append(events, e)
		}
	}
	slices.SortFunc(events, func(a, b *event.Event) int { return a.StartsAt().Compare(b.StartsAt()) })
	return events
}
