package shared

import "time"

// DomainEvent is something meaningful that happened in the domain (e.g. "match created").
type DomainEvent interface {
	EventName() string
	OccurredAt() time.Time
}

// AggregateRoot collects the domain events raised by an aggregate until the
// application layer publishes them (after the aggregate was persisted).
type AggregateRoot struct {
	events []DomainEvent
}

// Raise records a domain event.
func (a *AggregateRoot) Raise(e DomainEvent) { a.events = append(a.events, e) }

// PullEvents returns the recorded events and clears them.
func (a *AggregateRoot) PullEvents() []DomainEvent {
	events := a.events
	a.events = nil
	return events
}
