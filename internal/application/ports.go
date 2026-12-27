// Package application contains the use cases of the app. Services orchestrate aggregates,
// repositories and ports, while business rules stay in the domain packages.
package application

import (
	"context"
	"time"

	"awesomeProject/internal/domain/shared"
)

// PasswordHasher hashes and verifies passwords.
type PasswordHasher interface {
	Hash(plain string) (string, error)
	// Compare returns an error when plain does not match hash.
	Compare(hash, plain string) error
}

// TokenIssuer issues access tokens for authenticated users.
type TokenIssuer interface {
	Issue(userID shared.ID) (token string, expiresAt time.Time, err error)
}

// EventPublisher publishes domain events once the aggregates that raised them were persisted.
type EventPublisher interface {
	Publish(ctx context.Context, events ...shared.DomainEvent)
}

var (
	ErrInvalidCredentials = shared.Unauthorized("invalid_credentials", "invalid email or password")
	ErrAdminOnly          = shared.Forbidden("admin_only", "only admins can do this")
)
