package event

import (
	"time"

	"awesomeProject/internal/domain/shared"
)

// Scheduled is raised when a host creates an event.
type Scheduled struct {
	EventID  shared.ID
	HostID   shared.ID
	StartsAt time.Time
	At       time.Time
}

func (e Scheduled) EventName() string     { return "event.scheduled" }
func (e Scheduled) OccurredAt() time.Time { return e.At }
