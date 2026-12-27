// Package httpapi exposes the application use cases as a JSON REST API.
package httpapi

import (
	"log/slog"
	"net/http"

	"awesomeProject/internal/application"
	"awesomeProject/internal/domain/shared"
)

// TokenVerifier validates access tokens and returns the authenticated user id.
type TokenVerifier interface {
	Verify(token string) (shared.ID, error)
}

// Services groups the use cases exposed over HTTP.
type Services struct {
	Auth     *application.AuthService
	Profiles *application.ProfileService
	Hosting  *application.HostingService
	Events   *application.EventService
	Matching *application.MatchingService
}

type Config struct {
	AllowedOrigins []string
	Logger         *slog.Logger
}

// NewRouter wires every route of the API.
func NewRouter(svc Services, tokens TokenVerifier, cfg Config) http.Handler {
	h := &handlers{svc: svc, logger: cfg.Logger}
	auth := authenticate(tokens, h)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.health)

	// Identity & onboarding
	mux.HandleFunc("POST /api/auth/register", h.register)
	mux.HandleFunc("POST /api/auth/login", h.login)
	mux.Handle("GET /api/me", auth(h.me))
	mux.Handle("PUT /api/me/profile", auth(h.saveProfile))

	// Hosting
	mux.Handle("POST /api/host-applications", auth(h.applyForHost))
	mux.Handle("GET /api/host-applications/mine", auth(h.myHostApplications))
	mux.Handle("GET /api/admin/host-applications", auth(h.listHostApplications))
	mux.Handle("POST /api/admin/host-applications/{id}/approve", auth(h.approveHostApplication))
	mux.Handle("POST /api/admin/host-applications/{id}/reject", auth(h.rejectHostApplication))

	// Events
	mux.Handle("GET /api/events", auth(h.listEvents))
	mux.Handle("POST /api/events", auth(h.createEvent))
	mux.Handle("GET /api/events/hosted", auth(h.hostedEvents))
	mux.Handle("GET /api/events/{id}", auth(h.getEvent))
	mux.Handle("POST /api/events/{id}/attendance", auth(h.joinEvent))
	mux.Handle("DELETE /api/events/{id}/attendance", auth(h.leaveEvent))

	// Matching
	mux.Handle("GET /api/events/{id}/pool", auth(h.pool))
	mux.Handle("POST /api/events/{id}/swipes", auth(h.swipe))
	mux.Handle("GET /api/matches", auth(h.matches))

	return recoverPanics(cfg.Logger, logRequests(cfg.Logger, cors(cfg.AllowedOrigins, mux)))
}
