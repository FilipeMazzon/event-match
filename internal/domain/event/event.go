// Package event is the bounded context of the events (concerts, parties...) people attend and swipe at.
package event

import (
	"maps"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"awesomeProject/internal/domain/shared"
)

// SwipeWindowAfterStart is how long after the event starts attendees can still join and swipe
// (the night of the event plus the day after).
const SwipeWindowAfterStart = 24 * time.Hour

// Phase is the lifecycle stage of an event at a given moment.
type Phase string

const (
	PhaseUpcoming Phase = "upcoming" // not started yet, people can join and swipe
	PhaseLive     Phase = "live"     // started, still inside the swipe window
	PhaseClosed   Phase = "closed"   // swipe window is over
)

// Details are the host provided attributes of an event.
type Details struct {
	Title       string
	Description string
	Band        string
	Location    Location
	StartsAt    time.Time // date and hour
}

// Event is the aggregate root of the event context. It owns its attendee list.
type Event struct {
	shared.AggregateRoot

	id          shared.ID
	hostID      shared.ID
	title       string
	description string
	band        string
	location    Location
	startsAt    time.Time
	attendees   map[shared.ID]time.Time // attendee -> joined at
	createdAt   time.Time
}

// Schedule creates a new event hosted by hostID.
func Schedule(id, hostID shared.ID, d Details, now time.Time) (*Event, error) {
	title := strings.TrimSpace(d.Title)
	if n := utf8.RuneCountInString(title); n < 3 || n > 100 {
		return nil, ErrInvalidTitle
	}
	band := strings.TrimSpace(d.Band)
	if n := utf8.RuneCountInString(band); n < 1 || n > 100 {
		return nil, ErrInvalidBand
	}
	description := strings.TrimSpace(d.Description)
	if utf8.RuneCountInString(description) > 2000 {
		return nil, ErrInvalidDescription
	}
	if d.Location.IsZero() {
		return nil, ErrInvalidLocation
	}
	if !d.StartsAt.After(now) {
		return nil, ErrStartsInPast
	}

	e := &Event{
		id:          id,
		hostID:      hostID,
		title:       title,
		description: description,
		band:        band,
		location:    d.Location,
		startsAt:    d.StartsAt.UTC(),
		attendees:   make(map[shared.ID]time.Time),
		createdAt:   now,
	}
	e.Raise(Scheduled{EventID: id, HostID: hostID, StartsAt: e.startsAt, At: now})
	return e, nil
}

func (e *Event) ID() shared.ID        { return e.id }
func (e *Event) HostID() shared.ID    { return e.hostID }
func (e *Event) Title() string        { return e.title }
func (e *Event) Description() string  { return e.description }
func (e *Event) Band() string         { return e.band }
func (e *Event) Location() Location   { return e.location }
func (e *Event) StartsAt() time.Time  { return e.startsAt }
func (e *Event) CreatedAt() time.Time { return e.createdAt }
func (e *Event) AttendeeCount() int   { return len(e.attendees) }
func (e *Event) SwipingClosesAt() time.Time {
	return e.startsAt.Add(SwipeWindowAfterStart)
}

// IsOpenAt reports whether people can still join the event and swipe each other.
func (e *Event) IsOpenAt(now time.Time) bool { return now.Before(e.SwipingClosesAt()) }

// PhaseAt returns the lifecycle stage of the event at the given time.
func (e *Event) PhaseAt(now time.Time) Phase {
	switch {
	case now.Before(e.startsAt):
		return PhaseUpcoming
	case e.IsOpenAt(now):
		return PhaseLive
	default:
		return PhaseClosed
	}
}

// Join registers the user as going to the event. Joining twice is a no-op.
func (e *Event) Join(userID shared.ID, now time.Time) error {
	if !e.IsOpenAt(now) {
		return ErrEventClosed
	}
	if _, ok := e.attendees[userID]; !ok {
		e.attendees[userID] = now
	}
	return nil
}

// Leave removes the user from the attendees. Leaving an event you are not going to is a no-op.
func (e *Event) Leave(userID shared.ID, now time.Time) error {
	if !e.IsOpenAt(now) {
		return ErrEventClosed
	}
	delete(e.attendees, userID)
	return nil
}

// IsAttending reports whether the user is going to the event.
func (e *Event) IsAttending(userID shared.ID) bool {
	_, ok := e.attendees[userID]
	return ok
}

// Attendees returns the attendee ids ordered by join time.
func (e *Event) Attendees() []shared.ID {
	ids := slices.Collect(maps.Keys(e.attendees))
	slices.SortFunc(ids, func(a, b shared.ID) int {
		if c := e.attendees[a].Compare(e.attendees[b]); c != 0 {
			return c
		}
		return strings.Compare(string(a), string(b))
	})
	return ids
}

// Snapshot is the persistence representation of an Event.
type Snapshot struct {
	ID          shared.ID
	HostID      shared.ID
	Title       string
	Description string
	Band        string
	Venue       string
	Address     string
	City        string
	StartsAt    time.Time
	Attendees   map[shared.ID]time.Time
	CreatedAt   time.Time
}

func (e *Event) Snapshot() Snapshot {
	return Snapshot{
		ID:          e.id,
		HostID:      e.hostID,
		Title:       e.title,
		Description: e.description,
		Band:        e.band,
		Venue:       e.location.venue,
		Address:     e.location.address,
		City:        e.location.city,
		StartsAt:    e.startsAt,
		Attendees:   maps.Clone(e.attendees),
		CreatedAt:   e.createdAt,
	}
}

// Rehydrate rebuilds an Event from persisted state.
func Rehydrate(s Snapshot) *Event {
	attendees := maps.Clone(s.Attendees)
	if attendees == nil {
		attendees = make(map[shared.ID]time.Time)
	}
	return &Event{
		id:          s.ID,
		hostID:      s.HostID,
		title:       s.Title,
		description: s.Description,
		band:        s.Band,
		location:    Location{venue: s.Venue, address: s.Address, city: s.City},
		startsAt:    s.StartsAt,
		attendees:   attendees,
		createdAt:   s.CreatedAt,
	}
}
