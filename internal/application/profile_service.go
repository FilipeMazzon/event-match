package application

import (
	"context"
	"strings"
	"time"

	"awesomeProject/internal/domain/shared"
	"awesomeProject/internal/domain/user"
)

// ProfileService handles the onboarding and the dating profile.
type ProfileService struct {
	users     user.Repository
	clock     shared.Clock
	publisher EventPublisher
}

func NewProfileService(users user.Repository, clock shared.Clock, publisher EventPublisher) *ProfileService {
	return &ProfileService{users: users, clock: clock, publisher: publisher}
}

// ProfileInput is the onboarding form.
type ProfileInput struct {
	DisplayName  string   `json:"displayName"`
	BirthDate    string   `json:"birthDate"` // YYYY-MM-DD
	Bio          string   `json:"bio"`
	Gender       string   `json:"gender"`       // man | woman | trans_man | trans_woman
	InterestedIn []string `json:"interestedIn"` // genders the user wants to match with
	Intentions   []string `json:"intentions"`   // hobbies | friendship | dating | casual | serious_relationship
	Hobbies      []string `json:"hobbies"`
	PhotoURL     string   `json:"photoUrl"`
}

// Me returns the current user.
func (s *ProfileService) Me(ctx context.Context, userID shared.ID) (UserView, error) {
	u, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return UserView{}, err
	}
	return toUserView(u, s.clock.Now()), nil
}

// SaveProfile completes the onboarding (first call) or updates the profile.
func (s *ProfileService) SaveProfile(ctx context.Context, userID shared.ID, in ProfileInput) (UserView, error) {
	data, err := in.toProfileData()
	if err != nil {
		return UserView{}, err
	}
	now := s.clock.Now()
	profile, err := user.NewProfile(data, now)
	if err != nil {
		return UserView{}, err
	}

	u, err := s.users.Update(ctx, userID, func(u *user.User) error {
		u.UpdateProfile(profile, now)
		return nil
	})
	if err != nil {
		return UserView{}, err
	}
	s.publisher.Publish(ctx, u.PullEvents()...)
	return toUserView(u, now), nil
}

func (in ProfileInput) toProfileData() (user.ProfileData, error) {
	birthDate, err := time.Parse(time.DateOnly, strings.TrimSpace(in.BirthDate))
	if err != nil {
		return user.ProfileData{}, user.ErrInvalidBirthDate
	}
	gender, err := user.ParseGender(in.Gender)
	if err != nil {
		return user.ProfileData{}, err
	}
	interestedIn, err := parseAll(in.InterestedIn, user.ParseGender)
	if err != nil {
		return user.ProfileData{}, err
	}
	intentions, err := parseAll(in.Intentions, user.ParseIntention)
	if err != nil {
		return user.ProfileData{}, err
	}
	return user.ProfileData{
		DisplayName:  in.DisplayName,
		BirthDate:    birthDate,
		Bio:          in.Bio,
		Gender:       gender,
		InterestedIn: interestedIn,
		Intentions:   intentions,
		Hobbies:      in.Hobbies,
		PhotoURL:     in.PhotoURL,
	}, nil
}

func parseAll[T any](raw []string, parse func(string) (T, error)) ([]T, error) {
	out := make([]T, 0, len(raw))
	for _, r := range raw {
		v, err := parse(r)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}
