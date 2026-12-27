package user

import (
	"net/mail"
	"slices"
	"strings"
)

// Email is a normalized e-mail address.
type Email string

// NewEmail validates and normalizes (trim + lower case) an e-mail address.
func NewEmail(raw string) (Email, error) {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	if normalized == "" || len(normalized) > 254 {
		return "", ErrInvalidEmail
	}
	addr, err := mail.ParseAddress(normalized)
	if err != nil || addr.Address != normalized {
		return "", ErrInvalidEmail
	}
	return Email(normalized), nil
}

func (e Email) String() string { return string(e) }

// ValidatePassword enforces the password policy (bcrypt only uses the first 72 bytes).
func ValidatePassword(plain string) error {
	if len(plain) < 8 || len(plain) > 72 {
		return ErrWeakPassword
	}
	return nil
}

// Role defines what a user is allowed to do on the platform.
type Role string

const (
	// RoleUser can join events and swipe other attendees.
	RoleUser Role = "user"
	// RoleHost can additionally create events. Users become hosts through an approved application.
	RoleHost Role = "host"
	// RoleAdmin can do everything, including reviewing host applications.
	RoleAdmin Role = "admin"
)

// Gender is how a person identifies.
type Gender string

const (
	GenderMan        Gender = "man"
	GenderWoman      Gender = "woman"
	GenderTransMan   Gender = "trans_man"
	GenderTransWoman Gender = "trans_woman"
)

// Genders lists every supported gender in display order.
func Genders() []Gender {
	return []Gender{GenderMan, GenderWoman, GenderTransMan, GenderTransWoman}
}

// ParseGender converts raw input into a Gender.
func ParseGender(raw string) (Gender, error) {
	g := Gender(strings.ToLower(strings.TrimSpace(raw)))
	if !slices.Contains(Genders(), g) {
		return "", ErrInvalidGender
	}
	return g, nil
}

// Intention is what a person is looking for on the app.
type Intention string

const (
	IntentionHobbies             Intention = "hobbies"
	IntentionFriendship          Intention = "friendship"
	IntentionDating              Intention = "dating"
	IntentionCasual              Intention = "casual"
	IntentionSeriousRelationship Intention = "serious_relationship"
)

// Intentions lists every supported intention in display order.
func Intentions() []Intention {
	return []Intention{
		IntentionHobbies,
		IntentionFriendship,
		IntentionDating,
		IntentionCasual,
		IntentionSeriousRelationship,
	}
}

// ParseIntention converts raw input into an Intention.
func ParseIntention(raw string) (Intention, error) {
	i := Intention(strings.ToLower(strings.TrimSpace(raw)))
	if !slices.Contains(Intentions(), i) {
		return "", ErrInvalidIntention
	}
	return i, nil
}
