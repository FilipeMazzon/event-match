package user

import (
	"context"

	"awesomeProject/internal/domain/shared"
)

// Repository persists User aggregates.
type Repository interface {
	// Add stores a new user. It returns ErrEmailTaken when the e-mail is already registered.
	Add(ctx context.Context, u *User) error
	// Update atomically loads the user, applies fn and stores the result.
	// It returns ErrNotFound when the user does not exist.
	Update(ctx context.Context, id shared.ID, fn func(u *User) error) (*User, error)
	// FindByID returns ErrNotFound when the user does not exist.
	FindByID(ctx context.Context, id shared.ID) (*User, error)
	// FindByEmail returns ErrNotFound when no user owns the e-mail.
	FindByEmail(ctx context.Context, email Email) (*User, error)
	// FindByIDs returns the existing users among ids; unknown ids are skipped.
	FindByIDs(ctx context.Context, ids []shared.ID) ([]*User, error)
}
