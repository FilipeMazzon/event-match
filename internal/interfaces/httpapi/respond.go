package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"awesomeProject/internal/domain/shared"
)

const maxBodyBytes = 1 << 20 // 1 MiB

type errorResponse struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the client may have gone away, nothing left to do
}

// decode reads the JSON body into dst. An empty body is accepted (dst keeps its zero value).
func (h *handlers) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil && !errors.Is(err, io.EOF) {
		h.fail(w, r, shared.Validation("invalid_json", "request body is not valid JSON: "+err.Error()))
		return false
	}
	return true
}

func (h *handlers) respond(w http.ResponseWriter, r *http.Request, status int, v any, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, status, v)
}

// fail translates domain/application errors into HTTP responses. Unknown errors become 500s.
func (h *handlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	var domainErr *shared.Error
	if errors.As(err, &domainErr) {
		writeJSON(w, statusFor(domainErr.Kind), errorResponse{Error: errorDetail{Code: domainErr.Code, Message: domainErr.Message}})
		return
	}
	h.logger.ErrorContext(r.Context(), "unexpected error", "method", r.Method, "path", r.URL.Path, "error", err)
	writeJSON(w, http.StatusInternalServerError, errorResponse{Error: errorDetail{Code: "internal_error", Message: "something went wrong"}})
}

func statusFor(kind shared.ErrorKind) int {
	switch kind {
	case shared.KindValidation:
		return http.StatusUnprocessableEntity
	case shared.KindNotFound:
		return http.StatusNotFound
	case shared.KindConflict:
		return http.StatusConflict
	case shared.KindForbidden:
		return http.StatusForbidden
	case shared.KindUnauthorized:
		return http.StatusUnauthorized
	default:
		return http.StatusInternalServerError
	}
}

func pathID(r *http.Request) shared.ID { return shared.ID(r.PathValue("id")) }
