// Package memory provides thread-safe in-memory repositories. They store aggregate snapshots
// (never live pointers), so they behave like a real database and can be swapped for one
// (e.g. PostgreSQL) without touching the domain or application layers.
package memory

import (
	"context"
	"sync"

	"awesomeProject/internal/domain/shared"
	"awesomeProject/internal/domain/user"
)

type UserRepository struct {
	mu      sync.RWMutex
	byID    map[shared.ID]user.Snapshot
	byEmail map[user.Email]shared.ID
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		byID:    make(map[shared.ID]user.Snapshot),
		byEmail: make(map[user.Email]shared.ID),
	}
}

func (r *UserRepository) Add(_ context.Context, u *user.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := u.Snapshot()
	if _, taken := r.byEmail[s.Email]; taken {
		return user.ErrEmailTaken
	}
	r.byID[s.ID] = s
	r.byEmail[s.Email] = s.ID
	return nil
}

func (r *UserRepository) Update(_ context.Context, id shared.ID, fn func(u *user.User) error) (*user.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.byID[id]
	if !ok {
		return nil, user.ErrNotFound
	}
	u := user.Rehydrate(current)
	if err := fn(u); err != nil {
		return nil, err
	}
	updated := u.Snapshot()
	if updated.Email != current.Email {
		if owner, taken := r.byEmail[updated.Email]; taken && owner != id {
			return nil, user.ErrEmailTaken
		}
		delete(r.byEmail, current.Email)
		r.byEmail[updated.Email] = id
	}
	r.byID[id] = updated
	return u, nil
}

func (r *UserRepository) FindByID(_ context.Context, id shared.ID) (*user.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.byID[id]
	if !ok {
		return nil, user.ErrNotFound
	}
	return user.Rehydrate(s), nil
}

func (r *UserRepository) FindByEmail(_ context.Context, email user.Email) (*user.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.byEmail[email]
	if !ok {
		return nil, user.ErrNotFound
	}
	return user.Rehydrate(r.byID[id]), nil
}

func (r *UserRepository) FindByIDs(_ context.Context, ids []shared.ID) ([]*user.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	users := make([]*user.User, 0, len(ids))
	seen := make(map[shared.ID]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		if s, ok := r.byID[id]; ok {
			users = append(users, user.Rehydrate(s))
		}
	}
	return users, nil
}
