package application

import (
	"context"
	"time"

	"awesomeProject/internal/domain/event"
	"awesomeProject/internal/domain/shared"
	"awesomeProject/internal/domain/user"
)

const fallbackHostName = "Event host"

// EventService handles creating, listing, joining and leaving events.
type EventService struct {
	users     user.Repository
	events    event.Repository
	clock     shared.Clock
	publisher EventPublisher
}

func NewEventService(users user.Repository, events event.Repository, clock shared.Clock, publisher EventPublisher) *EventService {
	return &EventService{users: users, events: events, clock: clock, publisher: publisher}
}

type CreateEventInput struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Band        string    `json:"band"`
	StartsAt    time.Time `json:"startsAt"` // RFC 3339 date and hour
	Venue       string    `json:"venue"`
	Address     string    `json:"address"`
	City        string    `json:"city"`
}

// Create schedules a new event (hosts and admins only).
func (s *EventService) Create(ctx context.Context, hostID shared.ID, in CreateEventInput) (EventView, error) {
	host, err := s.users.FindByID(ctx, hostID)
	if err != nil {
		return EventView{}, err
	}
	if !host.CanHostEvents() {
		return EventView{}, event.ErrHostingNotAllowed
	}
	location, err := event.NewLocation(in.Venue, in.Address, in.City)
	if err != nil {
		return EventView{}, err
	}

	now := s.clock.Now()
	ev, err := event.Schedule(shared.NewID(), hostID, event.Details{
		Title:       in.Title,
		Description: in.Description,
		Band:        in.Band,
		Location:    location,
		StartsAt:    in.StartsAt,
	}, now)
	if err != nil {
		return EventView{}, err
	}
	if err := s.events.Add(ctx, ev); err != nil {
		return EventView{}, err
	}
	s.publisher.Publish(ctx, ev.PullEvents()...)
	return toEventView(ev, displayName(host, fallbackHostName), hostID, now), nil
}

// ListOpen returns the upcoming and live events.
func (s *EventService) ListOpen(ctx context.Context, viewerID shared.ID) ([]EventView, error) {
	events, err := s.events.ListOpen(ctx, s.clock.Now())
	if err != nil {
		return nil, err
	}
	return s.views(ctx, viewerID, events)
}

// Hosted returns the events created by the host.
func (s *EventService) Hosted(ctx context.Context, hostID shared.ID) ([]EventView, error) {
	events, err := s.events.ListByHost(ctx, hostID)
	if err != nil {
		return nil, err
	}
	return s.views(ctx, hostID, events)
}

// Get returns a single event.
func (s *EventService) Get(ctx context.Context, viewerID, eventID shared.ID) (EventView, error) {
	ev, err := s.events.FindByID(ctx, eventID)
	if err != nil {
		return EventView{}, err
	}
	return s.view(ctx, viewerID, ev)
}

// Join marks the user as going to the event so they can swipe the other attendees.
func (s *EventService) Join(ctx context.Context, userID, eventID shared.ID) (EventView, error) {
	attendee, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return EventView{}, err
	}
	if !attendee.IsOnboarded() {
		return EventView{}, user.ErrOnboardingRequired
	}
	now := s.clock.Now()
	ev, err := s.events.Update(ctx, eventID, func(e *event.Event) error {
		return e.Join(userID, now)
	})
	if err != nil {
		return EventView{}, err
	}
	return s.view(ctx, userID, ev)
}

// Leave removes the user from the event attendees.
func (s *EventService) Leave(ctx context.Context, userID, eventID shared.ID) (EventView, error) {
	now := s.clock.Now()
	ev, err := s.events.Update(ctx, eventID, func(e *event.Event) error {
		return e.Leave(userID, now)
	})
	if err != nil {
		return EventView{}, err
	}
	return s.view(ctx, userID, ev)
}

func (s *EventService) view(ctx context.Context, viewerID shared.ID, ev *event.Event) (EventView, error) {
	views, err := s.views(ctx, viewerID, []*event.Event{ev})
	if err != nil {
		return EventView{}, err
	}
	return views[0], nil
}

func (s *EventService) views(ctx context.Context, viewerID shared.ID, events []*event.Event) ([]EventView, error) {
	hostIDs := make([]shared.ID, 0, len(events))
	for _, e := range events {
		hostIDs = append(hostIDs, e.HostID())
	}
	hosts, err := s.users.FindByIDs(ctx, hostIDs)
	if err != nil {
		return nil, err
	}
	byID := indexUsers(hosts)

	now := s.clock.Now()
	views := make([]EventView, 0, len(events))
	for _, e := range events {
		views = append(views, toEventView(e, displayName(byID[e.HostID()], fallbackHostName), viewerID, now))
	}
	return views, nil
}
