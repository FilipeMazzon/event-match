package matching

import (
	"time"

	"awesomeProject/internal/domain/shared"
)

// MatchCreated is raised when two people liked each other.
type MatchCreated struct {
	MatchID shared.ID
	UserA   shared.ID
	UserB   shared.ID
	EventID shared.ID
	At      time.Time
}

func (e MatchCreated) EventName() string     { return "matching.match_created" }
func (e MatchCreated) OccurredAt() time.Time { return e.At }

// Match is created when two people liked each other, at the same event or at different events.
type Match struct {
	shared.AggregateRoot

	id        shared.ID
	userA     shared.ID // userA < userB, so a pair has a single representation
	userB     shared.ID
	eventID   shared.ID // event where the second like happened
	createdAt time.Time
}

// NewMatch creates a match between a and b, completed at the given event.
func NewMatch(id, a, b, eventID shared.ID, now time.Time) (*Match, error) {
	if a == b {
		return nil, ErrSelfSwipe
	}
	userA, userB := orderPair(a, b)
	m := &Match{id: id, userA: userA, userB: userB, eventID: eventID, createdAt: now}
	m.Raise(MatchCreated{MatchID: id, UserA: userA, UserB: userB, EventID: eventID, At: now})
	return m, nil
}

// PairKey identifies a pair of people regardless of the order of the ids.
func PairKey(a, b shared.ID) string {
	x, y := orderPair(a, b)
	return string(x) + "|" + string(y)
}

func orderPair(a, b shared.ID) (shared.ID, shared.ID) {
	if b < a {
		return b, a
	}
	return a, b
}

func (m *Match) ID() shared.ID        { return m.id }
func (m *Match) EventID() shared.ID   { return m.eventID }
func (m *Match) CreatedAt() time.Time { return m.createdAt }
func (m *Match) PairKey() string      { return PairKey(m.userA, m.userB) }
func (m *Match) Users() (shared.ID, shared.ID) {
	return m.userA, m.userB
}

// PartnerOf returns the other person of the match.
func (m *Match) PartnerOf(userID shared.ID) (shared.ID, bool) {
	switch userID {
	case m.userA:
		return m.userB, true
	case m.userB:
		return m.userA, true
	default:
		return "", false
	}
}

// MatchSnapshot is the persistence representation of a Match.
type MatchSnapshot struct {
	ID        shared.ID
	UserA     shared.ID
	UserB     shared.ID
	EventID   shared.ID
	CreatedAt time.Time
}

func (m *Match) Snapshot() MatchSnapshot {
	return MatchSnapshot{ID: m.id, UserA: m.userA, UserB: m.userB, EventID: m.eventID, CreatedAt: m.createdAt}
}

// RehydrateMatch rebuilds a Match from persisted state.
func RehydrateMatch(s MatchSnapshot) *Match {
	return &Match{id: s.ID, userA: s.UserA, userB: s.UserB, eventID: s.EventID, createdAt: s.CreatedAt}
}
