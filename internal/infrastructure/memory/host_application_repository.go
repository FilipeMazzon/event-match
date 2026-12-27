package memory

import (
	"context"
	"slices"
	"sync"

	"awesomeProject/internal/domain/hosting"
	"awesomeProject/internal/domain/shared"
)

type HostApplicationRepository struct {
	mu   sync.RWMutex
	byID map[shared.ID]hosting.Snapshot
}

func NewHostApplicationRepository() *HostApplicationRepository {
	return &HostApplicationRepository{byID: make(map[shared.ID]hosting.Snapshot)}
}

func (r *HostApplicationRepository) Add(_ context.Context, a *hosting.Application) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := a.Snapshot()
	r.byID[s.ID] = s
	return nil
}

func (r *HostApplicationRepository) Update(_ context.Context, id shared.ID, fn func(a *hosting.Application) error) (*hosting.Application, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.byID[id]
	if !ok {
		return nil, hosting.ErrNotFound
	}
	a := hosting.Rehydrate(current)
	if err := fn(a); err != nil {
		return nil, err
	}
	r.byID[id] = a.Snapshot()
	return a, nil
}

func (r *HostApplicationRepository) FindByID(_ context.Context, id shared.ID) (*hosting.Application, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.byID[id]
	if !ok {
		return nil, hosting.ErrNotFound
	}
	return hosting.Rehydrate(s), nil
}

func (r *HostApplicationRepository) ListByUser(_ context.Context, userID shared.ID) ([]*hosting.Application, error) {
	list := r.filter(func(s hosting.Snapshot) bool { return s.UserID == userID })
	slices.SortFunc(list, func(a, b *hosting.Application) int { return b.SubmittedAt().Compare(a.SubmittedAt()) })
	return list, nil
}

func (r *HostApplicationRepository) ListByStatus(_ context.Context, status hosting.Status) ([]*hosting.Application, error) {
	list := r.filter(func(s hosting.Snapshot) bool { return s.Status == status })
	slices.SortFunc(list, func(a, b *hosting.Application) int { return a.SubmittedAt().Compare(b.SubmittedAt()) })
	return list, nil
}

func (r *HostApplicationRepository) filter(keep func(hosting.Snapshot) bool) []*hosting.Application {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*hosting.Application, 0)
	for _, s := range r.byID {
		if keep(s) {
			list = append(list, hosting.Rehydrate(s))
		}
	}
	return list
}
