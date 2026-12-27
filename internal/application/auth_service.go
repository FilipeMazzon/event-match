package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"awesomeProject/internal/domain/shared"
	"awesomeProject/internal/domain/user"
)

// AuthService handles registration, login and the bootstrap admin account.
type AuthService struct {
	users     user.Repository
	hasher    PasswordHasher
	tokens    TokenIssuer
	clock     shared.Clock
	publisher EventPublisher
	dummyHash func() string
}

func NewAuthService(users user.Repository, hasher PasswordHasher, tokens TokenIssuer, clock shared.Clock, publisher EventPublisher) *AuthService {
	return &AuthService{
		users:     users,
		hasher:    hasher,
		tokens:    tokens,
		clock:     clock,
		publisher: publisher,
		// Used to spend the same time on unknown e-mails as on wrong passwords (prevents user enumeration).
		dummyHash: sync.OnceValue(func() string {
			hash, _ := hasher.Hash("timing-attack-protection")
			return hash
		}),
	}
}

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResult struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
	User      UserView  `json:"user"`
}

// Register creates a regular user account and signs it in.
func (s *AuthService) Register(ctx context.Context, in Credentials) (AuthResult, error) {
	email, err := user.NewEmail(in.Email)
	if err != nil {
		return AuthResult{}, err
	}
	if err := user.ValidatePassword(in.Password); err != nil {
		return AuthResult{}, err
	}
	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return AuthResult{}, fmt.Errorf("hash password: %w", err)
	}

	now := s.clock.Now()
	u, err := user.Register(shared.NewID(), email, hash, now)
	if err != nil {
		return AuthResult{}, err
	}
	if err := s.users.Add(ctx, u); err != nil {
		return AuthResult{}, err
	}
	s.publisher.Publish(ctx, u.PullEvents()...)
	return s.signIn(u, now)
}

// Login verifies the credentials and issues a new token.
func (s *AuthService) Login(ctx context.Context, in Credentials) (AuthResult, error) {
	email, err := user.NewEmail(in.Email)
	if err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}
	u, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, user.ErrNotFound) {
		_ = s.hasher.Compare(s.dummyHash(), in.Password)
		return AuthResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return AuthResult{}, err
	}
	if err := s.hasher.Compare(u.PasswordHash(), in.Password); err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}
	return s.signIn(u, s.clock.Now())
}

// EnsureAdmin creates the administrator account, or grants admin rights if the e-mail already exists.
func (s *AuthService) EnsureAdmin(ctx context.Context, rawEmail, password string) (shared.ID, error) {
	email, err := user.NewEmail(rawEmail)
	if err != nil {
		return "", err
	}
	now := s.clock.Now()

	existing, err := s.users.FindByEmail(ctx, email)
	if err == nil {
		_, err = s.users.Update(ctx, existing.ID(), func(u *user.User) error {
			u.GrantAdmin(now)
			return nil
		})
		return existing.ID(), err
	}
	if !errors.Is(err, user.ErrNotFound) {
		return "", err
	}

	if err := user.ValidatePassword(password); err != nil {
		return "", err
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	u, err := user.Register(shared.NewID(), email, hash, now)
	if err != nil {
		return "", err
	}
	u.GrantAdmin(now)
	if err := s.users.Add(ctx, u); err != nil {
		return "", err
	}
	s.publisher.Publish(ctx, u.PullEvents()...)
	return u.ID(), nil
}

func (s *AuthService) signIn(u *user.User, now time.Time) (AuthResult, error) {
	token, expiresAt, err := s.tokens.Issue(u.ID())
	if err != nil {
		return AuthResult{}, fmt.Errorf("issue token: %w", err)
	}
	return AuthResult{Token: token, ExpiresAt: expiresAt, User: toUserView(u, now)}, nil
}
