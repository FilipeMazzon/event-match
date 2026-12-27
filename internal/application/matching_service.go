package application

import (
	"context"
	"errors"
	"strings"

	"awesomeProject/internal/domain/event"
	"awesomeProject/internal/domain/matching"
	"awesomeProject/internal/domain/shared"
	"awesomeProject/internal/domain/user"
)

// MatchingService handles the swipe deck, swipes and matches.
type MatchingService struct {
	users     user.Repository
	events    event.Repository
	swipes    matching.SwipeRepository
	matches   matching.MatchRepository
	clock     shared.Clock
	publisher EventPublisher
}

func NewMatchingService(
	users user.Repository,
	events event.Repository,
	swipes matching.SwipeRepository,
	matches matching.MatchRepository,
	clock shared.Clock,
	publisher EventPublisher,
) *MatchingService {
	return &MatchingService{users: users, events: events, swipes: swipes, matches: matches, clock: clock, publisher: publisher}
}

type SwipeInput struct {
	TargetID  string `json:"targetId"`
	Direction string `json:"direction"` // like | dislike
}

// Pool returns the people the viewer can swipe at the event.
func (s *MatchingService) Pool(ctx context.Context, viewerID, eventID shared.ID) ([]PersonView, error) {
	viewer, err := s.users.FindByID(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	viewerProfile, ok := viewer.Profile()
	if !ok {
		return nil, user.ErrOnboardingRequired
	}
	ev, err := s.events.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	if !ev.IsAttending(viewerID) {
		return nil, matching.ErrNotAttending
	}
	if !ev.IsOpenAt(now) {
		return nil, matching.ErrSwipingClosed
	}

	// Decisions are global: a swipe made at another event counts here too.
	swipes, err := s.swipes.ListBySwiper(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	previous := make(map[shared.ID]matching.Swipe, len(swipes))
	for _, sw := range swipes {
		previous[sw.TargetID()] = sw
	}

	matches, err := s.matches.ListByUser(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	matched := make(map[shared.ID]bool, len(matches))
	for _, m := range matches {
		if partnerID, ok := m.PartnerOf(viewerID); ok {
			matched[partnerID] = true
		}
	}

	attendeeIDs := ev.Attendees()
	attendees, err := s.users.FindByIDs(ctx, attendeeIDs)
	if err != nil {
		return nil, err
	}
	byID := indexUsers(attendees)

	pool := make([]PersonView, 0)
	for _, id := range attendeeIDs {
		candidate, ok := byID[id]
		if !ok {
			continue
		}
		var prev *matching.Swipe
		if sw, ok := previous[id]; ok {
			prev = &sw
		}
		if !matching.InPool(ev, viewer, candidate, prev, matched[id], now) {
			continue
		}
		candidateProfile, _ := candidate.Profile()
		pool = append(pool, toPersonView(viewerProfile, candidate.ID(), candidateProfile, now))
	}
	return pool, nil
}

// Swipe records a like or dislike at the event. A like answered by a like (from any event) creates a match.
func (s *MatchingService) Swipe(ctx context.Context, swiperID, eventID shared.ID, in SwipeInput) (SwipeResult, error) {
	direction, err := matching.ParseDirection(in.Direction)
	if err != nil {
		return SwipeResult{}, err
	}
	targetID := shared.ID(strings.TrimSpace(in.TargetID))

	swiper, err := s.users.FindByID(ctx, swiperID)
	if err != nil {
		return SwipeResult{}, err
	}
	target, err := s.users.FindByID(ctx, targetID)
	if err != nil {
		return SwipeResult{}, err
	}
	ev, err := s.events.FindByID(ctx, eventID)
	if err != nil {
		return SwipeResult{}, err
	}
	now := s.clock.Now()

	var previous *matching.Swipe
	if sw, found, err := s.swipes.Find(ctx, swiperID, targetID); err != nil {
		return SwipeResult{}, err
	} else if found {
		previous = &sw
	}

	swipe, err := matching.Decide(ev, swiper, target, previous, direction, now)
	if err != nil {
		return SwipeResult{}, err
	}
	if err := s.swipes.Save(ctx, swipe); err != nil {
		return SwipeResult{}, err
	}

	result := SwipeResult{Direction: string(direction)}
	if !swipe.IsLike() {
		returnsAt := swipe.ReturnsToPoolAt()
		result.ReturnsToPoolAt = &returnsAt
		return result, nil
	}

	// The like back may have happened at a different event: matches are cross-event.
	reverse, found, err := s.swipes.Find(ctx, targetID, swiperID)
	if err != nil {
		return SwipeResult{}, err
	}
	if !found || !matching.IsMutualLike(swipe, reverse) {
		return result, nil
	}

	match, err := matching.NewMatch(shared.NewID(), swiperID, targetID, eventID, now)
	if err != nil {
		return SwipeResult{}, err
	}
	if err := s.matches.Add(ctx, match); err != nil {
		if !errors.Is(err, matching.ErrAlreadyMatched) {
			return SwipeResult{}, err
		}
		// Both people liked each other at the same time: the other request created the match.
		if match, err = s.matches.FindByPair(ctx, swiperID, targetID); err != nil {
			return SwipeResult{}, err
		}
	} else {
		s.publisher.Publish(ctx, match.PullEvents()...)
	}

	views, err := s.matchViews(ctx, swiper, []*matching.Match{match})
	if err != nil {
		return SwipeResult{}, err
	}
	result.Matched = true
	if len(views) == 1 {
		result.Match = &views[0]
	}
	return result, nil
}

// Matches returns every match of the user, newest first, across all events.
func (s *MatchingService) Matches(ctx context.Context, userID shared.ID) ([]MatchView, error) {
	viewer, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	matches, err := s.matches.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.matchViews(ctx, viewer, matches)
}

func (s *MatchingService) matchViews(ctx context.Context, viewer *user.User, matches []*matching.Match) ([]MatchView, error) {
	partnerIDs := make([]shared.ID, 0, len(matches))
	eventIDs := make([]shared.ID, 0, len(matches))
	for _, m := range matches {
		if partnerID, ok := m.PartnerOf(viewer.ID()); ok {
			partnerIDs = append(partnerIDs, partnerID)
		}
		eventIDs = append(eventIDs, m.EventID())
	}
	partners, err := s.users.FindByIDs(ctx, partnerIDs)
	if err != nil {
		return nil, err
	}
	events, err := s.events.FindByIDs(ctx, eventIDs)
	if err != nil {
		return nil, err
	}
	partnersByID := indexUsers(partners)
	eventTitles := make(map[shared.ID]string, len(events))
	for _, e := range events {
		eventTitles[e.ID()] = e.Title()
	}

	viewerProfile, _ := viewer.Profile()
	now := s.clock.Now()
	views := make([]MatchView, 0, len(matches))
	for _, m := range matches {
		partnerID, _ := m.PartnerOf(viewer.ID())
		partner, ok := partnersByID[partnerID]
		if !ok {
			continue
		}
		partnerProfile, ok := partner.Profile()
		if !ok {
			continue
		}
		views = append(views, MatchView{
			ID:         m.ID().String(),
			MatchedAt:  m.CreatedAt(),
			EventID:    m.EventID().String(),
			EventTitle: eventTitles[m.EventID()],
			Partner:    toPersonView(viewerProfile, partner.ID(), partnerProfile, now),
		})
	}
	return views, nil
}
