package user

import (
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// MinimumAge is the minimum age to use the app.
	MinimumAge = 18

	maxAge            = 120
	minNameLength     = 2
	maxNameLength     = 40
	maxBioLength      = 500
	maxHobbies        = 15
	maxHobbyLength    = 30
	maxPhotoURLLength = 500
)

// ProfileData carries raw profile attributes in and out of the Profile value object.
type ProfileData struct {
	DisplayName  string
	BirthDate    time.Time
	Bio          string
	Gender       Gender
	InterestedIn []Gender    // genders this person wants to match with
	Intentions   []Intention // what this person is looking for
	Hobbies      []string
	PhotoURL     string
}

// Profile is the immutable dating profile collected during onboarding.
type Profile struct {
	data ProfileData
}

// NewProfile validates and normalizes onboarding data.
func NewProfile(d ProfileData, now time.Time) (Profile, error) {
	name := strings.TrimSpace(d.DisplayName)
	if n := utf8.RuneCountInString(name); n < minNameLength || n > maxNameLength {
		return Profile{}, ErrInvalidDisplayName
	}

	if d.BirthDate.IsZero() || d.BirthDate.After(now) {
		return Profile{}, ErrInvalidBirthDate
	}
	birthDate := time.Date(d.BirthDate.Year(), d.BirthDate.Month(), d.BirthDate.Day(), 0, 0, 0, 0, time.UTC)
	switch age := ageAt(birthDate, now); {
	case age < MinimumAge:
		return Profile{}, ErrUnderage
	case age > maxAge:
		return Profile{}, ErrInvalidBirthDate
	}

	bio := strings.TrimSpace(d.Bio)
	if utf8.RuneCountInString(bio) > maxBioLength {
		return Profile{}, ErrBioTooLong
	}

	if !slices.Contains(Genders(), d.Gender) {
		return Profile{}, ErrInvalidGender
	}

	interestedIn, err := normalizeEnum(d.InterestedIn, Genders(), ErrInvalidGender, ErrNoPreferences)
	if err != nil {
		return Profile{}, err
	}

	intentions, err := normalizeEnum(d.Intentions, Intentions(), ErrInvalidIntention, ErrNoIntentions)
	if err != nil {
		return Profile{}, err
	}

	hobbies, err := normalizeHobbies(d.Hobbies)
	if err != nil {
		return Profile{}, err
	}

	photoURL, err := normalizePhotoURL(d.PhotoURL)
	if err != nil {
		return Profile{}, err
	}

	return Profile{data: ProfileData{
		DisplayName:  name,
		BirthDate:    birthDate,
		Bio:          bio,
		Gender:       d.Gender,
		InterestedIn: interestedIn,
		Intentions:   intentions,
		Hobbies:      hobbies,
		PhotoURL:     photoURL,
	}}, nil
}

// RehydrateProfile rebuilds a profile from persisted data without re-validating it.
func RehydrateProfile(d ProfileData) Profile {
	return Profile{data: cloneProfileData(d)}
}

// Data returns a copy of the profile attributes (used for persistence).
func (p Profile) Data() ProfileData { return cloneProfileData(p.data) }

func (p Profile) DisplayName() string          { return p.data.DisplayName }
func (p Profile) BirthDate() time.Time         { return p.data.BirthDate }
func (p Profile) Bio() string                  { return p.data.Bio }
func (p Profile) Gender() Gender               { return p.data.Gender }
func (p Profile) InterestedIn() []Gender       { return slices.Clone(p.data.InterestedIn) }
func (p Profile) Intentions() []Intention      { return slices.Clone(p.data.Intentions) }
func (p Profile) Hobbies() []string            { return slices.Clone(p.data.Hobbies) }
func (p Profile) PhotoURL() string             { return p.data.PhotoURL }
func (p Profile) AgeAt(now time.Time) int      { return ageAt(p.data.BirthDate, now) }
func (p Profile) IsInterestedIn(g Gender) bool { return slices.Contains(p.data.InterestedIn, g) }

// SharedIntentions returns what both people are looking for.
func (p Profile) SharedIntentions(other Profile) []Intention {
	common := make([]Intention, 0, len(p.data.Intentions))
	for _, i := range p.data.Intentions {
		if slices.Contains(other.data.Intentions, i) {
			common = append(common, i)
		}
	}
	return common
}

// SharedHobbies returns the hobbies both people have in common (case-insensitive).
func (p Profile) SharedHobbies(other Profile) []string {
	theirs := make(map[string]bool, len(other.data.Hobbies))
	for _, h := range other.data.Hobbies {
		theirs[strings.ToLower(h)] = true
	}
	common := make([]string, 0)
	for _, h := range p.data.Hobbies {
		if theirs[strings.ToLower(h)] {
			common = append(common, h)
		}
	}
	return common
}

func ageAt(birthDate, now time.Time) int {
	years := now.Year() - birthDate.Year()
	if now.Month() < birthDate.Month() || (now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		years--
	}
	return years
}

// normalizeEnum validates every value, removes duplicates and returns them in canonical order.
func normalizeEnum[T comparable](in, allowed []T, errInvalid, errEmpty error) ([]T, error) {
	if len(in) == 0 {
		return nil, errEmpty
	}
	selected := make(map[T]bool, len(in))
	for _, v := range in {
		if !slices.Contains(allowed, v) {
			return nil, errInvalid
		}
		selected[v] = true
	}
	out := make([]T, 0, len(selected))
	for _, v := range allowed {
		if selected[v] {
			out = append(out, v)
		}
	}
	return out, nil
}

func normalizeHobbies(in []string) ([]string, error) {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, h := range in {
		h = strings.Join(strings.Fields(h), " ")
		if h == "" {
			continue
		}
		if utf8.RuneCountInString(h) > maxHobbyLength {
			return nil, ErrInvalidHobby
		}
		key := strings.ToLower(h)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, h)
	}
	if len(out) > maxHobbies {
		return nil, ErrTooManyHobbies
	}
	return out, nil
}

func normalizePhotoURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if len(raw) > maxPhotoURLLength {
		return "", ErrInvalidPhotoURL
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", ErrInvalidPhotoURL
	}
	return raw, nil
}

func cloneProfileData(d ProfileData) ProfileData {
	d.InterestedIn = slices.Clone(d.InterestedIn)
	d.Intentions = slices.Clone(d.Intentions)
	d.Hobbies = slices.Clone(d.Hobbies)
	return d
}
