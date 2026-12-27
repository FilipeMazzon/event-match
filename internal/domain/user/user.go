// Package user is the Identity & Profile bounded context: accounts, roles and the dating profile.
package user

import (
	"errors"
	"time"

	"awesomeProject/internal/domain/shared"
)

// User is the aggregate root of the identity & profile context.
type User struct {
	shared.AggregateRoot

	id           shared.ID
	email        Email
	passwordHash string
	role         Role
	profile      *Profile // nil until onboarding is completed
	createdAt    time.Time
	updatedAt    time.Time
}

// Register creates a new regular user account.
func Register(id shared.ID, email Email, passwordHash string, now time.Time) (*User, error) {
	if id.IsZero() || email == "" || passwordHash == "" {
		return nil, errors.New("user: id, email and password hash are required")
	}
	u := &User{
		id:           id,
		email:        email,
		passwordHash: passwordHash,
		role:         RoleUser,
		createdAt:    now,
		updatedAt:    now,
	}
	u.Raise(Registered{UserID: id, At: now})
	return u, nil
}

func (u *User) ID() shared.ID        { return u.id }
func (u *User) Email() Email         { return u.email }
func (u *User) PasswordHash() string { return u.passwordHash }
func (u *User) Role() Role           { return u.role }
func (u *User) CreatedAt() time.Time { return u.createdAt }
func (u *User) IsOnboarded() bool    { return u.profile != nil }
func (u *User) IsAdmin() bool        { return u.role == RoleAdmin }

// CanHostEvents reports whether the user may create events (hosts and admins).
func (u *User) CanHostEvents() bool { return u.role == RoleHost || u.role == RoleAdmin }

// Profile returns the dating profile, if onboarding was completed.
func (u *User) Profile() (Profile, bool) {
	if u.profile == nil {
		return Profile{}, false
	}
	return *u.profile, true
}

// UpdateProfile replaces the dating profile. The first call completes the onboarding.
func (u *User) UpdateProfile(p Profile, now time.Time) {
	firstTime := u.profile == nil
	u.profile = &p
	u.updatedAt = now
	if firstTime {
		u.Raise(Onboarded{UserID: u.id, At: now})
	}
}

// EnsureCanApplyForHost checks that the user may submit a host application.
func (u *User) EnsureCanApplyForHost() error {
	if u.CanHostEvents() {
		return ErrAlreadyHost
	}
	if !u.IsOnboarded() {
		return ErrOnboardingRequired
	}
	return nil
}

// PromoteToHost grants permission to create events. It is idempotent and never downgrades admins.
func (u *User) PromoteToHost(now time.Time) {
	if u.CanHostEvents() {
		return
	}
	u.role = RoleHost
	u.updatedAt = now
	u.Raise(PromotedToHost{UserID: u.id, At: now})
}

// GrantAdmin makes the user an administrator (used to bootstrap the platform).
func (u *User) GrantAdmin(now time.Time) {
	if u.role == RoleAdmin {
		return
	}
	u.role = RoleAdmin
	u.updatedAt = now
}

// Snapshot is the persistence representation of a User (memento).
type Snapshot struct {
	ID           shared.ID
	Email        Email
	PasswordHash string
	Role         Role
	Profile      *ProfileData
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Snapshot exports the aggregate state for persistence.
func (u *User) Snapshot() Snapshot {
	s := Snapshot{
		ID:           u.id,
		Email:        u.email,
		PasswordHash: u.passwordHash,
		Role:         u.role,
		CreatedAt:    u.createdAt,
		UpdatedAt:    u.updatedAt,
	}
	if u.profile != nil {
		data := u.profile.Data()
		s.Profile = &data
	}
	return s
}

// Rehydrate rebuilds a User from persisted state.
func Rehydrate(s Snapshot) *User {
	u := &User{
		id:           s.ID,
		email:        s.Email,
		passwordHash: s.PasswordHash,
		role:         s.Role,
		createdAt:    s.CreatedAt,
		updatedAt:    s.UpdatedAt,
	}
	if s.Profile != nil {
		p := RehydrateProfile(*s.Profile)
		u.profile = &p
	}
	return u
}
