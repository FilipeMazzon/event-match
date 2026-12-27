// Package hosting is the bounded context where users apply to become event hosts and admins review them.
package hosting

import (
	"strings"
	"time"
	"unicode/utf8"

	"awesomeProject/internal/domain/shared"
)

// Status is the review state of a host application.
type Status string

const (
	StatusPending  Status = "pending"
	StatusApproved Status = "approved"
	StatusRejected Status = "rejected"
)

// ParseStatus converts raw input into a Status. Empty input defaults to pending.
func ParseStatus(raw string) (Status, error) {
	switch s := Status(strings.ToLower(strings.TrimSpace(raw))); s {
	case "":
		return StatusPending, nil
	case StatusPending, StatusApproved, StatusRejected:
		return s, nil
	default:
		return "", ErrInvalidStatus
	}
}

const (
	minMotivationLength = 20
	maxMotivationLength = 1000
	maxReviewNoteLength = 500
)

// Application is a user's request to become an event host. Admins approve or reject it.
type Application struct {
	shared.AggregateRoot

	id          shared.ID
	userID      shared.ID
	motivation  string
	status      Status
	reviewerID  shared.ID
	reviewNote  string
	submittedAt time.Time
	reviewedAt  time.Time
}

// EnsureCanSubmit enforces that a user has at most one pending application at a time.
func EnsureCanSubmit(previous []*Application) error {
	for _, a := range previous {
		if a.IsPending() {
			return ErrPendingApplicationExists
		}
	}
	return nil
}

// Submit creates a new pending application.
func Submit(id, userID shared.ID, motivation string, now time.Time) (*Application, error) {
	motivation = strings.TrimSpace(motivation)
	if n := utf8.RuneCountInString(motivation); n < minMotivationLength || n > maxMotivationLength {
		return nil, ErrInvalidMotivation
	}
	a := &Application{
		id:          id,
		userID:      userID,
		motivation:  motivation,
		status:      StatusPending,
		submittedAt: now,
	}
	a.Raise(Submitted{ApplicationID: id, UserID: userID, At: now})
	return a, nil
}

// Approve accepts the application. The applicant must then be promoted to host.
func (a *Application) Approve(reviewerID shared.ID, note string, now time.Time) error {
	if err := a.review(reviewerID, note, now); err != nil {
		return err
	}
	a.status = StatusApproved
	a.Raise(Approved{ApplicationID: a.id, UserID: a.userID, ReviewerID: reviewerID, At: now})
	return nil
}

// Reject declines the application.
func (a *Application) Reject(reviewerID shared.ID, note string, now time.Time) error {
	if err := a.review(reviewerID, note, now); err != nil {
		return err
	}
	a.status = StatusRejected
	a.Raise(Rejected{ApplicationID: a.id, UserID: a.userID, ReviewerID: reviewerID, At: now})
	return nil
}

func (a *Application) review(reviewerID shared.ID, note string, now time.Time) error {
	if a.status != StatusPending {
		return ErrAlreadyReviewed
	}
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > maxReviewNoteLength {
		return ErrInvalidReviewNote
	}
	a.reviewerID = reviewerID
	a.reviewNote = note
	a.reviewedAt = now
	return nil
}

func (a *Application) ID() shared.ID          { return a.id }
func (a *Application) UserID() shared.ID      { return a.userID }
func (a *Application) Motivation() string     { return a.motivation }
func (a *Application) Status() Status         { return a.status }
func (a *Application) IsPending() bool        { return a.status == StatusPending }
func (a *Application) ReviewerID() shared.ID  { return a.reviewerID }
func (a *Application) ReviewNote() string     { return a.reviewNote }
func (a *Application) SubmittedAt() time.Time { return a.submittedAt }
func (a *Application) ReviewedAt() time.Time  { return a.reviewedAt }

// Snapshot is the persistence representation of an Application.
type Snapshot struct {
	ID          shared.ID
	UserID      shared.ID
	Motivation  string
	Status      Status
	ReviewerID  shared.ID
	ReviewNote  string
	SubmittedAt time.Time
	ReviewedAt  time.Time
}

func (a *Application) Snapshot() Snapshot {
	return Snapshot{
		ID:          a.id,
		UserID:      a.userID,
		Motivation:  a.motivation,
		Status:      a.status,
		ReviewerID:  a.reviewerID,
		ReviewNote:  a.reviewNote,
		SubmittedAt: a.submittedAt,
		ReviewedAt:  a.reviewedAt,
	}
}

// Rehydrate rebuilds an Application from persisted state.
func Rehydrate(s Snapshot) *Application {
	return &Application{
		id:          s.ID,
		userID:      s.UserID,
		motivation:  s.Motivation,
		status:      s.Status,
		reviewerID:  s.ReviewerID,
		reviewNote:  s.ReviewNote,
		submittedAt: s.SubmittedAt,
		reviewedAt:  s.ReviewedAt,
	}
}
