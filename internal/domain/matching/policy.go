package matching

import (
	"time"

	"awesomeProject/internal/domain/event"
	"awesomeProject/internal/domain/user"
)

// Compatible reports whether two people can appear in each other's pool:
// both must be interested in the other's gender and they must look for at least one common thing
// (hobbies, friendship, dating, casual or a serious relationship).
func Compatible(a, b user.Profile) bool {
	return a.IsInterestedIn(b.Gender()) &&
		b.IsInterestedIn(a.Gender()) &&
		len(a.SharedIntentions(b)) > 0
}

// InPool reports whether candidate should be shown to viewer at the event:
//   - the event is still open and both are going to it;
//   - both completed onboarding and are compatible;
//   - they are not matched yet;
//   - viewer's previous decision about candidate (made at ANY event) does not hide them:
//     likes are final, dislikes expire after one month.
func InPool(ev *event.Event, viewer, candidate *user.User, previous *Swipe, matched bool, now time.Time) bool {
	if viewer.ID() == candidate.ID() || matched {
		return false
	}
	if !ev.IsOpenAt(now) || !ev.IsAttending(viewer.ID()) || !ev.IsAttending(candidate.ID()) {
		return false
	}
	if previous != nil && previous.HidesTargetAt(now) {
		return false
	}
	viewerProfile, ok := viewer.Profile()
	if !ok {
		return false
	}
	candidateProfile, ok := candidate.Profile()
	if !ok {
		return false
	}
	return Compatible(viewerProfile, candidateProfile)
}

// Decide validates a swipe made at an event and returns the decision to persist.
// previous is the swiper's latest decision about the target, made at any event (nil if none).
func Decide(ev *event.Event, swiper, target *user.User, previous *Swipe, dir Direction, now time.Time) (Swipe, error) {
	if dir != Like && dir != Dislike {
		return Swipe{}, ErrInvalidDirection
	}
	if swiper.ID() == target.ID() {
		return Swipe{}, ErrSelfSwipe
	}
	swiperProfile, ok := swiper.Profile()
	if !ok {
		return Swipe{}, user.ErrOnboardingRequired
	}
	if !ev.IsOpenAt(now) {
		return Swipe{}, ErrSwipingClosed
	}
	if !ev.IsAttending(swiper.ID()) || !ev.IsAttending(target.ID()) {
		return Swipe{}, ErrNotAttending
	}
	targetProfile, ok := target.Profile()
	if !ok || !Compatible(swiperProfile, targetProfile) {
		return Swipe{}, ErrNotCompatible
	}
	if previous != nil && previous.HidesTargetAt(now) {
		return Swipe{}, ErrAlreadySwiped
	}
	return Swipe{
		swiperID:  swiper.ID(),
		targetID:  target.ID(),
		eventID:   ev.ID(),
		direction: dir,
		swipedAt:  now,
	}, nil
}

// IsMutualLike reports whether a swipe and the target's decision about the swiper form a match.
// Likes are not tied to an event, so the like back may have happened at any event.
func IsMutualLike(s, reverse Swipe) bool {
	return s.IsLike() && reverse.IsLike() &&
		s.swiperID == reverse.targetID &&
		s.targetID == reverse.swiperID
}
