package user_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"awesomeProject/internal/domain/user"
)

var now = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

func validProfileData() user.ProfileData {
	return user.ProfileData{
		DisplayName:  "  Alex  ",
		BirthDate:    time.Date(1999, 5, 10, 0, 0, 0, 0, time.UTC),
		Gender:       user.GenderWoman,
		InterestedIn: []user.Gender{user.GenderTransMan, user.GenderMan, user.GenderMan},
		Intentions:   []user.Intention{user.IntentionSeriousRelationship, user.IntentionHobbies},
		Hobbies:      []string{" Live   music ", "live music", "", "Hiking"},
	}
}

func TestNewProfileNormalizesInput(t *testing.T) {
	p, err := user.NewProfile(validProfileData(), now)
	if err != nil {
		t.Fatalf("NewProfile: %v", err)
	}
	if p.DisplayName() != "Alex" {
		t.Errorf("DisplayName = %q, want %q", p.DisplayName(), "Alex")
	}
	if want := []user.Gender{user.GenderMan, user.GenderTransMan}; !slices.Equal(p.InterestedIn(), want) {
		t.Errorf("InterestedIn = %v, want %v (deduplicated, canonical order)", p.InterestedIn(), want)
	}
	if want := []user.Intention{user.IntentionHobbies, user.IntentionSeriousRelationship}; !slices.Equal(p.Intentions(), want) {
		t.Errorf("Intentions = %v, want %v", p.Intentions(), want)
	}
	if want := []string{"Live music", "Hiking"}; !slices.Equal(p.Hobbies(), want) {
		t.Errorf("Hobbies = %v, want %v", p.Hobbies(), want)
	}
	if p.AgeAt(now) != 27 {
		t.Errorf("AgeAt = %d, want 27", p.AgeAt(now))
	}
}

func TestNewProfileValidation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*user.ProfileData)
		want   error
	}{
		{"underage", func(d *user.ProfileData) { d.BirthDate = now.AddDate(-17, 0, 0) }, user.ErrUnderage},
		{"no gender preference", func(d *user.ProfileData) { d.InterestedIn = nil }, user.ErrNoPreferences},
		{"nothing to look for", func(d *user.ProfileData) { d.Intentions = nil }, user.ErrNoIntentions},
		{"unknown gender", func(d *user.ProfileData) { d.Gender = "robot" }, user.ErrInvalidGender},
		{"short name", func(d *user.ProfileData) { d.DisplayName = "A" }, user.ErrInvalidDisplayName},
		{"bad photo url", func(d *user.ProfileData) { d.PhotoURL = "javascript:alert(1)" }, user.ErrInvalidPhotoURL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := validProfileData()
			tt.mutate(&d)
			if _, err := user.NewProfile(d, now); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestPromoteToHost(t *testing.T) {
	email, _ := user.NewEmail("someone@test.local")
	u, err := user.Register("user-1", email, "hash", now)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := u.EnsureCanApplyForHost(); !errors.Is(err, user.ErrOnboardingRequired) {
		t.Fatalf("apply before onboarding: err = %v, want ErrOnboardingRequired", err)
	}
	p, _ := user.NewProfile(validProfileData(), now)
	u.UpdateProfile(p, now)
	if err := u.EnsureCanApplyForHost(); err != nil {
		t.Fatalf("apply after onboarding: %v", err)
	}

	u.PromoteToHost(now)
	if u.Role() != user.RoleHost || !u.CanHostEvents() {
		t.Fatalf("role = %s, want host", u.Role())
	}
	if err := u.EnsureCanApplyForHost(); !errors.Is(err, user.ErrAlreadyHost) {
		t.Fatalf("apply as host: err = %v, want ErrAlreadyHost", err)
	}
}
