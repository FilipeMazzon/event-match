package user

import "awesomeProject/internal/domain/shared"

var (
	ErrNotFound           = shared.NotFound("user_not_found", "user not found")
	ErrEmailTaken         = shared.Conflict("email_taken", "this email is already registered")
	ErrInvalidEmail       = shared.Validation("invalid_email", "email is invalid")
	ErrWeakPassword       = shared.Validation("weak_password", "password must be between 8 and 72 characters")
	ErrInvalidDisplayName = shared.Validation("invalid_display_name", "display name must be between 2 and 40 characters")
	ErrInvalidBirthDate   = shared.Validation("invalid_birth_date", "birth date is invalid (expected YYYY-MM-DD)")
	ErrUnderage           = shared.Validation("underage", "you must be at least 18 years old")
	ErrBioTooLong         = shared.Validation("bio_too_long", "bio must be at most 500 characters")
	ErrInvalidGender      = shared.Validation("invalid_gender", "gender must be one of: man, woman, trans_man, trans_woman")
	ErrNoPreferences      = shared.Validation("missing_preferences", "select at least one gender you want to match with")
	ErrInvalidIntention   = shared.Validation("invalid_intention", "looking for must be one of: hobbies, friendship, dating, casual, serious_relationship")
	ErrNoIntentions       = shared.Validation("missing_intentions", "select at least one thing you are looking for")
	ErrInvalidHobby       = shared.Validation("invalid_hobby", "each hobby must be at most 30 characters")
	ErrTooManyHobbies     = shared.Validation("too_many_hobbies", "you can list at most 15 hobbies")
	ErrInvalidPhotoURL    = shared.Validation("invalid_photo_url", "photo URL must be a valid http(s) URL")
	ErrOnboardingRequired = shared.Forbidden("onboarding_required", "complete your profile first")
	ErrAlreadyHost        = shared.Conflict("already_host", "you can already host events")
)
