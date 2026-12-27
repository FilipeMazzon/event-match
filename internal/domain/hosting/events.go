package hosting

import (
	"time"

	"awesomeProject/internal/domain/shared"
)

// Submitted is raised when a user applies to become a host.
type Submitted struct {
	ApplicationID shared.ID
	UserID        shared.ID
	At            time.Time
}

func (e Submitted) EventName() string     { return "hosting.application_submitted" }
func (e Submitted) OccurredAt() time.Time { return e.At }

// Approved is raised when an admin approves a host application.
type Approved struct {
	ApplicationID shared.ID
	UserID        shared.ID
	ReviewerID    shared.ID
	At            time.Time
}

func (e Approved) EventName() string     { return "hosting.application_approved" }
func (e Approved) OccurredAt() time.Time { return e.At }

// Rejected is raised when an admin rejects a host application.
type Rejected struct {
	ApplicationID shared.ID
	UserID        shared.ID
	ReviewerID    shared.ID
	At            time.Time
}

func (e Rejected) EventName() string     { return "hosting.application_rejected" }
func (e Rejected) OccurredAt() time.Time { return e.At }
