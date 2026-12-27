package matching

import "awesomeProject/internal/domain/shared"

var (
	ErrInvalidDirection = shared.Validation("invalid_direction", "direction must be like or dislike")
	ErrSelfSwipe        = shared.Validation("self_swipe", "you cannot swipe yourself")
	ErrNotAttending     = shared.Forbidden("not_attending", "you can only swipe people at an event you are both going to")
	ErrSwipingClosed    = shared.Conflict("swiping_closed", "swiping is closed for this event")
	ErrNotCompatible    = shared.Validation("not_compatible", "this person does not match your preferences")
	ErrAlreadySwiped    = shared.Conflict("already_swiped", "you already swiped this person")
	ErrAlreadyMatched   = shared.Conflict("already_matched", "you are already matched")
	ErrMatchNotFound    = shared.NotFound("match_not_found", "match not found")
)
