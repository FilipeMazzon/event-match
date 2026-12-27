package event

import "awesomeProject/internal/domain/shared"

var (
	ErrNotFound           = shared.NotFound("event_not_found", "event not found")
	ErrInvalidTitle       = shared.Validation("invalid_title", "title must be between 3 and 100 characters")
	ErrInvalidBand        = shared.Validation("invalid_band", "band must be between 1 and 100 characters")
	ErrInvalidDescription = shared.Validation("invalid_description", "description must be at most 2000 characters")
	ErrInvalidLocation    = shared.Validation("invalid_location", "venue and city are required (venue/city up to 120 characters, address up to 200)")
	ErrStartsInPast       = shared.Validation("starts_in_past", "events must start in the future")
	ErrEventClosed        = shared.Conflict("event_closed", "this event is over")
	ErrHostingNotAllowed  = shared.Forbidden("hosting_not_allowed", "only hosts can create events, apply to become a host first")
)
