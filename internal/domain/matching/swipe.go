// Package matching is the core bounded context: swipes, the candidate pool and matches.
//
// Ubiquitous language:
//   - Swipe: a person's decision (like / dislike) about another attendee, made at an event.
//   - Pool: the people a user can still swipe at an event.
//   - Match: two people liked each other. Likes are cross-event: a like at one event and a
//     like back at another event still create a match.
//   - Dislikes are cross-event too: the person disappears from your pool at every event, but
//     only for one month. After that they return to the pool.
package matching

import (
	"strings"
	"time"

	"awesomeProject/internal/domain/shared"
)

// Direction is the decision of a swipe.
type Direction string

const (
	Like    Direction = "like"
	Dislike Direction = "dislike"
)

// ParseDirection converts raw input into a Direction.
func ParseDirection(raw string) (Direction, error) {
	switch d := Direction(strings.ToLower(strings.TrimSpace(raw))); d {
	case Like, Dislike:
		return d, nil
	default:
		return "", ErrInvalidDirection
	}
}

// DislikeExpiry returns when a dislike made at swipedAt stops hiding the person: one month later.
func DislikeExpiry(swipedAt time.Time) time.Time { return swipedAt.AddDate(0, 1, 0) }

// Swipe is the latest decision of a swiper about a target. Decisions are global (not per event):
// the event id only records where the decision was made.
type Swipe struct {
	swiperID  shared.ID
	targetID  shared.ID
	eventID   shared.ID
	direction Direction
	swipedAt  time.Time
}

// RehydrateSwipe rebuilds a swipe from persisted state.
func RehydrateSwipe(swiperID, targetID, eventID shared.ID, direction Direction, swipedAt time.Time) Swipe {
	return Swipe{swiperID: swiperID, targetID: targetID, eventID: eventID, direction: direction, swipedAt: swipedAt}
}

func (s Swipe) SwiperID() shared.ID  { return s.swiperID }
func (s Swipe) TargetID() shared.ID  { return s.targetID }
func (s Swipe) EventID() shared.ID   { return s.eventID }
func (s Swipe) Direction() Direction { return s.direction }
func (s Swipe) SwipedAt() time.Time  { return s.swipedAt }
func (s Swipe) IsLike() bool         { return s.direction == Like }

// ReturnsToPoolAt is when a disliked person comes back to the swiper's pool (zero for likes).
func (s Swipe) ReturnsToPoolAt() time.Time {
	if s.direction != Dislike {
		return time.Time{}
	}
	return DislikeExpiry(s.swipedAt)
}

// HidesTargetAt reports whether the target is out of the swiper's pool at the given time.
// Likes are final (the target either already matched or may still like back),
// dislikes only hide the target for one month.
func (s Swipe) HidesTargetAt(now time.Time) bool {
	switch s.direction {
	case Like:
		return true
	case Dislike:
		return now.Before(s.ReturnsToPoolAt())
	default:
		return false
	}
}
