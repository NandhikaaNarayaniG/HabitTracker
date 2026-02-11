package session

import (
	"encoding/json"
	"net/http"
	"strconv"

	"habittracker/backend/internal/domain"
	"habittracker/backend/pkg/middleware"
	"habittracker/backend/pkg/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

// Handler exposes focus session HTTP endpoints (thin controller).
type Handler struct {
	svc      *Service
	validate *validator.Validate
}

// NewHandler returns a new session handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc, validate: validator.New()}
}

// Start handles POST /sessions (start a focus session).
func (h *Handler) Start(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}
	userID := middleware.UserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "unauthorized")
		return
	}

	var body struct {
		NomineeID           *string `json:"nominee_id,omitempty"`
		PlannedDurationMins *int    `json:"planned_duration_mins,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		body = struct {
			NomineeID           *string `json:"nominee_id,omitempty"`
			PlannedDurationMins *int    `json:"planned_duration_mins,omitempty"`
		}{}
	}

	in := StartInput{
		UserID:              userID,
		NomineeID:           body.NomineeID,
		PlannedDurationMins: body.PlannedDurationMins,
	}
	session, err := h.svc.Start(r.Context(), in)
	if err != nil {
		h.writeSessionError(w, err)
		return
	}
	response.Created(w, session)
}

// Complete handles POST /sessions/{id}/complete.
func (h *Handler) Complete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}
	userID := middleware.UserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "unauthorized")
		return
	}
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		response.BadRequest(w, "session id required", nil)
		return
	}

	session, err := h.svc.Complete(r.Context(), CompleteInput{UserID: userID, SessionID: sessionID})
	if err != nil {
		h.writeSessionError(w, err)
		return
	}
	response.OK(w, session)
}

// Fail handles POST /sessions/{id}/fail.
func (h *Handler) Fail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}
	userID := middleware.UserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "unauthorized")
		return
	}
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		response.BadRequest(w, "session id required", nil)
		return
	}

	session, err := h.svc.Fail(r.Context(), FailInput{UserID: userID, SessionID: sessionID})
	if err != nil {
		h.writeSessionError(w, err)
		return
	}
	response.OK(w, session)
}

// GetActive handles GET /sessions/active.
func (h *Handler) GetActive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}
	userID := middleware.UserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "unauthorized")
		return
	}

	session, err := h.svc.GetActive(r.Context(), userID)
	if err != nil {
		if err == domain.ErrSessionNotFound {
			response.NotFound(w, "no active session")
			return
		}
		response.InternalServerError(w, "an error occurred")
		return
	}
	response.OK(w, session)
}

// GetByID handles GET /sessions/{id}.
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}
	userID := middleware.UserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "unauthorized")
		return
	}
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		response.BadRequest(w, "session id required", nil)
		return
	}

	session, err := h.svc.GetByID(r.Context(), userID, sessionID)
	if err != nil {
		h.writeSessionError(w, err)
		return
	}
	response.OK(w, session)
}

// ListHistory handles GET /sessions?limit=20&offset=0.
func (h *Handler) ListHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}
	userID := middleware.UserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "unauthorized")
		return
	}
	limit := parseIntQuery(r, "limit", 20)
	offset := parseIntQuery(r, "offset", 0)

	sessions, err := h.svc.ListHistory(r.Context(), ListHistoryInput{UserID: userID, Limit: limit, Offset: offset})
	if err != nil {
		response.InternalServerError(w, "an error occurred")
		return
	}
	if sessions == nil {
		sessions = []*domain.FocusSession{}
	}
	response.OK(w, map[string]interface{}{"sessions": sessions})
}

func (h *Handler) writeSessionError(w http.ResponseWriter, err error) {
	switch {
	case err == domain.ErrSessionNotFound:
		response.NotFound(w, "session not found")
	case err == domain.ErrSessionNotActive:
		response.BadRequest(w, "session is not active", nil)
	case err == domain.ErrActiveSessionExists:
		response.Conflict(w, "you already have an active focus session")
	default:
		response.InternalServerError(w, "an error occurred")
	}
}

func parseIntQuery(r *http.Request, key string, defaultVal int) int {
	s := r.URL.Query().Get(key)
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < 0 {
		return defaultVal
	}
	return v
}
