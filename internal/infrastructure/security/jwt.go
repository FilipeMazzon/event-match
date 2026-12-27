package security

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"awesomeProject/internal/domain/shared"
)

const issuer = "eventmatch-api"

// JWTManager issues and verifies HS256 signed access tokens.
// Tokens only carry the user id: roles are always read from the database,
// so a promotion to host takes effect immediately.
type JWTManager struct {
	secret []byte
	ttl    time.Duration
	clock  shared.Clock
}

func NewJWTManager(secret string, ttl time.Duration, clock shared.Clock) (*JWTManager, error) {
	if len(secret) < 32 {
		return nil, errors.New("jwt secret must be at least 32 characters long")
	}
	return &JWTManager{secret: []byte(secret), ttl: ttl, clock: clock}, nil
}

// Issue implements application.TokenIssuer.
func (m *JWTManager) Issue(userID shared.ID) (string, time.Time, error) {
	now := m.clock.Now()
	expiresAt := now.Add(m.ttl)
	claims := jwt.RegisteredClaims{
		Subject:   userID.String(),
		Issuer:    issuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign token: %w", err)
	}
	return token, expiresAt, nil
}

// Verify validates the token and returns the authenticated user id.
func (m *JWTManager) Verify(token string) (shared.ID, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(token, claims,
		func(*jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(m.clock.Now),
	)
	if err != nil {
		return "", err
	}
	if claims.Subject == "" {
		return "", errors.New("token has no subject")
	}
	return shared.ID(claims.Subject), nil
}
