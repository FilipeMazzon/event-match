package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"awesomeProject/internal/application"
	"awesomeProject/internal/domain/shared"
	"awesomeProject/internal/domain/user"
)

type handlers struct {
	svc    Services
	logger *slog.Logger
}

// authedHandler is a handler that runs for an authenticated user.
type authedHandler func(w http.ResponseWriter, r *http.Request, userID shared.ID)

func (h *handlers) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- Identity & onboarding ---

func (h *handlers) register(w http.ResponseWriter, r *http.Request) {
	var in application.Credentials
	if !h.decode(w, r, &in) {
		return
	}
	res, err := h.svc.Auth.Register(r.Context(), in)
	h.respond(w, r, http.StatusCreated, res, err)
}

func (h *handlers) login(w http.ResponseWriter, r *http.Request) {
	var in application.Credentials
	if !h.decode(w, r, &in) {
		return
	}
	res, err := h.svc.Auth.Login(r.Context(), in)
	h.respond(w, r, http.StatusOK, res, err)
}

func (h *handlers) me(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	res, err := h.svc.Profiles.Me(r.Context(), userID)
	if errors.Is(err, user.ErrNotFound) {
		err = errUnauthenticated // valid token for an account that no longer exists
	}
	h.respond(w, r, http.StatusOK, res, err)
}

func (h *handlers) saveProfile(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	var in application.ProfileInput
	if !h.decode(w, r, &in) {
		return
	}
	res, err := h.svc.Profiles.SaveProfile(r.Context(), userID, in)
	h.respond(w, r, http.StatusOK, res, err)
}

// --- Hosting ---

func (h *handlers) applyForHost(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	var in application.HostApplicationInput
	if !h.decode(w, r, &in) {
		return
	}
	res, err := h.svc.Hosting.Apply(r.Context(), userID, in)
	h.respond(w, r, http.StatusCreated, res, err)
}

func (h *handlers) myHostApplications(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	res, err := h.svc.Hosting.Mine(r.Context(), userID)
	h.respond(w, r, http.StatusOK, res, err)
}

func (h *handlers) listHostApplications(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	res, err := h.svc.Hosting.List(r.Context(), userID, r.URL.Query().Get("status"))
	h.respond(w, r, http.StatusOK, res, err)
}

func (h *handlers) approveHostApplication(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	var in application.ReviewInput
	if !h.decode(w, r, &in) {
		return
	}
	res, err := h.svc.Hosting.Approve(r.Context(), userID, pathID(r), in)
	h.respond(w, r, http.StatusOK, res, err)
}

func (h *handlers) rejectHostApplication(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	var in application.ReviewInput
	if !h.decode(w, r, &in) {
		return
	}
	res, err := h.svc.Hosting.Reject(r.Context(), userID, pathID(r), in)
	h.respond(w, r, http.StatusOK, res, err)
}

// --- Events ---

func (h *handlers) listEvents(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	res, err := h.svc.Events.ListOpen(r.Context(), userID)
	h.respond(w, r, http.StatusOK, res, err)
}

func (h *handlers) createEvent(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	var in application.CreateEventInput
	if !h.decode(w, r, &in) {
		return
	}
	res, err := h.svc.Events.Create(r.Context(), userID, in)
	h.respond(w, r, http.StatusCreated, res, err)
}

func (h *handlers) hostedEvents(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	res, err := h.svc.Events.Hosted(r.Context(), userID)
	h.respond(w, r, http.StatusOK, res, err)
}

func (h *handlers) getEvent(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	res, err := h.svc.Events.Get(r.Context(), userID, pathID(r))
	h.respond(w, r, http.StatusOK, res, err)
}

func (h *handlers) joinEvent(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	res, err := h.svc.Events.Join(r.Context(), userID, pathID(r))
	h.respond(w, r, http.StatusOK, res, err)
}

func (h *handlers) leaveEvent(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	res, err := h.svc.Events.Leave(r.Context(), userID, pathID(r))
	h.respond(w, r, http.StatusOK, res, err)
}

// --- Matching ---

func (h *handlers) pool(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	res, err := h.svc.Matching.Pool(r.Context(), userID, pathID(r))
	h.respond(w, r, http.StatusOK, res, err)
}

func (h *handlers) swipe(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	var in application.SwipeInput
	if !h.decode(w, r, &in) {
		return
	}
	res, err := h.svc.Matching.Swipe(r.Context(), userID, pathID(r), in)
	h.respond(w, r, http.StatusOK, res, err)
}

func (h *handlers) matches(w http.ResponseWriter, r *http.Request, userID shared.ID) {
	res, err := h.svc.Matching.Matches(r.Context(), userID)
	h.respond(w, r, http.StatusOK, res, err)
}
