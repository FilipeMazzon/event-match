package application

import (
	"time"

	"awesomeProject/internal/domain/event"
	"awesomeProject/internal/domain/hosting"
	"awesomeProject/internal/domain/shared"
	"awesomeProject/internal/domain/user"
)

// Read models returned by the use cases. They never expose aggregates to the outside world.

type ProfileView struct {
	DisplayName  string   `json:"displayName"`
	BirthDate    string   `json:"birthDate"`
	Age          int      `json:"age"`
	Bio          string   `json:"bio"`
	Gender       string   `json:"gender"`
	InterestedIn []string `json:"interestedIn"`
	Intentions   []string `json:"intentions"`
	Hobbies      []string `json:"hobbies"`
	PhotoURL     string   `json:"photoUrl"`
}

type UserView struct {
	ID        string       `json:"id"`
	Email     string       `json:"email"`
	Role      string       `json:"role"`
	Onboarded bool         `json:"onboarded"`
	Profile   *ProfileView `json:"profile,omitempty"`
	CreatedAt time.Time    `json:"createdAt"`
}

// PersonView is what other people see about someone (in the swipe deck and in matches).
type PersonView struct {
	ID               string   `json:"id"`
	DisplayName      string   `json:"displayName"`
	Age              int      `json:"age"`
	Gender           string   `json:"gender"`
	Bio              string   `json:"bio"`
	Intentions       []string `json:"intentions"`
	Hobbies          []string `json:"hobbies"`
	PhotoURL         string   `json:"photoUrl"`
	SharedIntentions []string `json:"sharedIntentions"`
	SharedHobbies    []string `json:"sharedHobbies"`
}

type EventView struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	Band            string    `json:"band"`
	StartsAt        time.Time `json:"startsAt"`
	SwipingClosesAt time.Time `json:"swipingClosesAt"`
	Venue           string    `json:"venue"`
	Address         string    `json:"address"`
	City            string    `json:"city"`
	HostID          string    `json:"hostId"`
	HostName        string    `json:"hostName"`
	AttendeeCount   int       `json:"attendeeCount"`
	Attending       bool      `json:"attending"`
	IsHost          bool      `json:"isHost"`
	Phase           string    `json:"phase"`
}

type MatchView struct {
	ID         string     `json:"id"`
	MatchedAt  time.Time  `json:"matchedAt"`
	EventID    string     `json:"eventId"`
	EventTitle string     `json:"eventTitle"`
	Partner    PersonView `json:"partner"`
}

type SwipeResult struct {
	Direction       string     `json:"direction"`
	Matched         bool       `json:"matched"`
	Match           *MatchView `json:"match,omitempty"`
	ReturnsToPoolAt *time.Time `json:"returnsToPoolAt,omitempty"`
}

type HostApplicationView struct {
	ID             string     `json:"id"`
	UserID         string     `json:"userId"`
	ApplicantName  string     `json:"applicantName"`
	ApplicantEmail string     `json:"applicantEmail"`
	Motivation     string     `json:"motivation"`
	Status         string     `json:"status"`
	ReviewNote     string     `json:"reviewNote"`
	SubmittedAt    time.Time  `json:"submittedAt"`
	ReviewedAt     *time.Time `json:"reviewedAt,omitempty"`
}

func toUserView(u *user.User, now time.Time) UserView {
	v := UserView{
		ID:        u.ID().String(),
		Email:     u.Email().String(),
		Role:      string(u.Role()),
		Onboarded: u.IsOnboarded(),
		CreatedAt: u.CreatedAt(),
	}
	if p, ok := u.Profile(); ok {
		pv := toProfileView(p, now)
		v.Profile = &pv
	}
	return v
}

func toProfileView(p user.Profile, now time.Time) ProfileView {
	return ProfileView{
		DisplayName:  p.DisplayName(),
		BirthDate:    p.BirthDate().Format(time.DateOnly),
		Age:          p.AgeAt(now),
		Bio:          p.Bio(),
		Gender:       string(p.Gender()),
		InterestedIn: toStrings(p.InterestedIn()),
		Intentions:   toStrings(p.Intentions()),
		Hobbies:      toStrings(p.Hobbies()),
		PhotoURL:     p.PhotoURL(),
	}
}

func toPersonView(viewer user.Profile, id shared.ID, p user.Profile, now time.Time) PersonView {
	return PersonView{
		ID:               id.String(),
		DisplayName:      p.DisplayName(),
		Age:              p.AgeAt(now),
		Gender:           string(p.Gender()),
		Bio:              p.Bio(),
		Intentions:       toStrings(p.Intentions()),
		Hobbies:          toStrings(p.Hobbies()),
		PhotoURL:         p.PhotoURL(),
		SharedIntentions: toStrings(p.SharedIntentions(viewer)),
		SharedHobbies:    toStrings(p.SharedHobbies(viewer)),
	}
}

func toEventView(e *event.Event, hostName string, viewerID shared.ID, now time.Time) EventView {
	loc := e.Location()
	return EventView{
		ID:              e.ID().String(),
		Title:           e.Title(),
		Description:     e.Description(),
		Band:            e.Band(),
		StartsAt:        e.StartsAt(),
		SwipingClosesAt: e.SwipingClosesAt(),
		Venue:           loc.Venue(),
		Address:         loc.Address(),
		City:            loc.City(),
		HostID:          e.HostID().String(),
		HostName:        hostName,
		AttendeeCount:   e.AttendeeCount(),
		Attending:       e.IsAttending(viewerID),
		IsHost:          e.HostID() == viewerID,
		Phase:           string(e.PhaseAt(now)),
	}
}

func toHostApplicationView(a *hosting.Application, applicant *user.User) HostApplicationView {
	v := HostApplicationView{
		ID:          a.ID().String(),
		UserID:      a.UserID().String(),
		Motivation:  a.Motivation(),
		Status:      string(a.Status()),
		ReviewNote:  a.ReviewNote(),
		SubmittedAt: a.SubmittedAt(),
	}
	if reviewedAt := a.ReviewedAt(); !reviewedAt.IsZero() {
		v.ReviewedAt = &reviewedAt
	}
	if applicant != nil {
		v.ApplicantEmail = applicant.Email().String()
		v.ApplicantName = displayName(applicant, "")
	}
	return v
}

// displayName returns the profile name of u, or fallback when unknown / not onboarded.
func displayName(u *user.User, fallback string) string {
	if u == nil {
		return fallback
	}
	if p, ok := u.Profile(); ok {
		return p.DisplayName()
	}
	return fallback
}

// toStrings converts string-based enums into a non-nil slice (encoded as [] instead of null).
func toStrings[T ~string](in []T) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = string(v)
	}
	return out
}

func indexUsers(users []*user.User) map[shared.ID]*user.User {
	byID := make(map[shared.ID]*user.User, len(users))
	for _, u := range users {
		byID[u.ID()] = u
	}
	return byID
}
