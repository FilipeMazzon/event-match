package memory

import (
	"context"
	"slices"
	"sync"

	"awesomeProject/internal/domain/matching"
	"awesomeProject/internal/domain/shared"
)

// SwipeRepository keeps the latest decision of each swiper about each target.
type SwipeRepository struct {
	mu       sync.RWMutex
	bySwiper map[shared.ID]map[shared.ID]matching.Swipe // swiper -> target -> decision
}

func NewSwipeRepository() *SwipeRepository {
	return &SwipeRepository{bySwiper: make(map[shared.ID]map[shared.ID]matching.Swipe)}
}

func (r *SwipeRepository) Save(_ context.Context, s matching.Swipe) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	targets, ok := r.bySwiper[s.SwiperID()]
	if !ok {
		targets = make(map[shared.ID]matching.Swipe)
		r.bySwiper[s.SwiperID()] = targets
	}
	targets[s.TargetID()] = s
	return nil
}

func (r *SwipeRepository) Find(_ context.Context, swiperID, targetID shared.ID) (matching.Swipe, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.bySwiper[swiperID][targetID]
	return s, ok, nil
}

func (r *SwipeRepository) ListBySwiper(_ context.Context, swiperID shared.ID) ([]matching.Swipe, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	swipes := make([]matching.Swipe, 0, len(r.bySwiper[swiperID]))
	for _, s := range r.bySwiper[swiperID] {
		swipes = append(swipes, s)
	}
	return swipes, nil
}

// MatchRepository stores matches with a uniqueness constraint on the pair of people.
type MatchRepository struct {
	mu     sync.RWMutex
	byPair map[string]matching.MatchSnapshot
	byUser map[shared.ID][]string // user -> pair keys
}

func NewMatchRepository() *MatchRepository {
	return &MatchRepository{
		byPair: make(map[string]matching.MatchSnapshot),
		byUser: make(map[shared.ID][]string),
	}
}

func (r *MatchRepository) Add(_ context.Context, m *matching.Match) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := m.PairKey()
	if _, exists := r.byPair[key]; exists {
		return matching.ErrAlreadyMatched
	}
	s := m.Snapshot()
	r.byPair[key] = s
	r.byUser[s.UserA] = append(r.byUser[s.UserA], key)
	r.byUser[s.UserB] = append(r.byUser[s.UserB], key)
	return nil
}

func (r *MatchRepository) FindByPair(_ context.Context, a, b shared.ID) (*matching.Match, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.byPair[matching.PairKey(a, b)]
	if !ok {
		return nil, matching.ErrMatchNotFound
	}
	return matching.RehydrateMatch(s), nil
}

func (r *MatchRepository) ListByUser(_ context.Context, userID shared.ID) ([]*matching.Match, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	matches := make([]*matching.Match, 0, len(r.byUser[userID]))
	for _, key := range r.byUser[userID] {
		matches = append(matches, matching.RehydrateMatch(r.byPair[key]))
	}
	slices.SortFunc(matches, func(a, b *matching.Match) int { return b.CreatedAt().Compare(a.CreatedAt()) })
	return matches, nil
}
