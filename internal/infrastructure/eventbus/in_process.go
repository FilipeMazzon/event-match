// Package eventbus contains domain event publishers.
package eventbus

import (
	"context"
	"log/slog"

	"awesomeProject/internal/domain/shared"
)

// Handler reacts to a published domain event (e.g. send a push notification on a new match).
type Handler func(ctx context.Context, e shared.DomainEvent)

// InProcess is a synchronous in-process publisher. Every event is logged and dispatched to
// the handlers subscribed to its name. Replace it with a message broker (NATS, Kafka...) when needed.
type InProcess struct {
	logger   *slog.Logger
	handlers map[string][]Handler
}

func NewInProcess(logger *slog.Logger) *InProcess {
	return &InProcess{logger: logger, handlers: make(map[string][]Handler)}
}

// Subscribe registers a handler for the event name (e.g. "matching.match_created").
// It must be called during startup, before the publisher is used.
func (b *InProcess) Subscribe(eventName string, h Handler) {
	b.handlers[eventName] = append(b.handlers[eventName], h)
}

// Publish implements application.EventPublisher.
func (b *InProcess) Publish(ctx context.Context, events ...shared.DomainEvent) {
	for _, e := range events {
		b.logger.InfoContext(ctx, "domain event", "name", e.EventName(), "payload", e)
		for _, h := range b.handlers[e.EventName()] {
			h(ctx, e)
		}
	}
}
