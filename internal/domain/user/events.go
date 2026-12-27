package user

import (
	"time"

	"awesomeProject/internal/domain/shared"
)

// Registered is raised when a new account is created.
type Registered struct {
	UserID shared.ID
	At     time.Time
}

func (e Registered) EventName() string     { return "user.registered" }
func (e Registered) OccurredAt() time.Time { return e.At }

// Onboarded is raised the first time a user completes their profile.
type Onboarded struct {
	UserID shared.ID
	At     time.Time
}

func (e Onboarded) EventName() string     { return "user.onboarded" }
func (e Onboarded) OccurredAt() time.Time { return e.At }

// PromotedToHost is raised when a user gains permission to create events.
type PromotedToHost struct {
	UserID shared.ID
	At     time.Time
}

func (e PromotedToHost) EventName() string     { return "user.promoted_to_host" }
func (e PromotedToHost) OccurredAt() time.Time { return e.At }
