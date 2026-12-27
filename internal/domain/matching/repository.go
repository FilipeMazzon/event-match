package matching

import (
	"context"

	"awesomeProject/internal/domain/shared"
)

// SwipeRepository persists the latest decision of each swiper about each target.
type SwipeRepository interface {
	// Save stores the decision, replacing any previous decision of the swiper about the target.
	Save(ctx context.Context, s Swipe) error
	// Find returns the swiper's decision about the target, if any.
	Find(ctx context.Context, swiperID, targetID shared.ID) (Swipe, bool, error)
	// ListBySwiper returns every decision made by the swiper.
	ListBySwiper(ctx context.Context, swiperID shared.ID) ([]Swipe, error)
}

// MatchRepository persists matches.
type MatchRepository interface {
	// Add stores a new match. It returns ErrAlreadyMatched when the pair is already matched.
	Add(ctx context.Context, m *Match) error
	// FindByPair returns ErrMatchNotFound when the pair is not matched.
	FindByPair(ctx context.Context, a, b shared.ID) (*Match, error)
	// ListByUser returns the user's matches, newest first.
	ListByUser(ctx context.Context, userID shared.ID) ([]*Match, error)
}
