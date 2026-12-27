package hosting

import "awesomeProject/internal/domain/shared"

var (
	ErrNotFound                 = shared.NotFound("host_application_not_found", "host application not found")
	ErrInvalidMotivation        = shared.Validation("invalid_motivation", "tell us why you want to host (20 to 1000 characters)")
	ErrInvalidReviewNote        = shared.Validation("invalid_review_note", "review note must be at most 500 characters")
	ErrInvalidStatus            = shared.Validation("invalid_status", "status must be pending, approved or rejected")
	ErrAlreadyReviewed          = shared.Conflict("application_already_reviewed", "this application was already reviewed")
	ErrPendingApplicationExists = shared.Conflict("pending_application_exists", "you already have a pending host application")
)
