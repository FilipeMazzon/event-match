package hosting

import (
	"context"

	"awesomeProject/internal/domain/shared"
)

// Repository persists host applications.
type Repository interface {
	Add(ctx context.Context, a *Application) error
	// Update atomically loads the application, applies fn and stores the result.
	Update(ctx context.Context, id shared.ID, fn func(a *Application) error) (*Application, error)
	FindByID(ctx context.Context, id shared.ID) (*Application, error)
	// ListByUser returns the user's applications, newest first.
	ListByUser(ctx context.Context, userID shared.ID) ([]*Application, error)
	// ListByStatus returns applications with the given status, oldest first.
	ListByStatus(ctx context.Context, status Status) ([]*Application, error)
}
