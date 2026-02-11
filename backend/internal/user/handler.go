package user

import (
	"encoding/json"
	"net/http"

	"habittracker/backend/internal/domain"
	"habittracker/backend/pkg/middleware"
	"habittracker/backend/pkg/response"
)

// Handler exposes user profile endpoints (e.g. nominee linking).
type Handler struct {
	svc *Service
}

// NewHandler returns a new user handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// GetMe handles GET /users/me.
func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}
	userID := middleware.UserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "unauthorized")
		return
	}
	user, err := h.svc.GetByID(r.Context(), userID)
	if err != nil {
		if err == domain.ErrUserNotFound {
			response.NotFound(w, "user not found")
			return
		}
		response.InternalServerError(w, "an error occurred")
		return
	}
	response.OK(w, user)
}

// LinkNominee handles PATCH /users/me/nominee.
func (h *Handler) LinkNominee(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}
	userID := middleware.UserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "unauthorized")
		return
	}
	var body struct {
		NomineeID *string `json:"nominee_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.BadRequest(w, "invalid request body", nil)
		return
	}
	user, err := h.svc.LinkNominee(r.Context(), LinkNomineeInput{UserID: userID, NomineeID: body.NomineeID})
	if err != nil {
		if err == domain.ErrNomineeNotFound {
			response.NotFound(w, "nominee user not found")
			return
		}
		response.InternalServerError(w, "an error occurred")
		return
	}
	response.OK(w, user)
}

// UpdateMode handles POST /users/mode.
func (h *Handler) UpdateMode(w http.ResponseWriter, r *http.Request) {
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
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.BadRequest(w, "invalid request body", nil)
		return
	}
	if body.Mode != "focusive" && body.Mode != "monitored" {
		response.UnprocessableEntity(w, "invalid mode", map[string]string{"mode": "must be focusive or monitored"})
		return
	}
	user, err := h.svc.UpdateMode(r.Context(), userID, body.Mode)
	if err != nil {
		if err == domain.ErrUserNotFound {
			response.NotFound(w, "user not found")
			return
		}
		response.InternalServerError(w, "an error occurred")
		return
	}
	response.OK(w, user)
}

// UpdateNominee handles POST /users/nominee.
func (h *Handler) UpdateNominee(w http.ResponseWriter, r *http.Request) {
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
		Name     string `json:"name"`
		Mobile   string `json:"mobile"`
		Relation string `json:"relation"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.BadRequest(w, "invalid request body", nil)
		return
	}
	if body.Name == "" || body.Mobile == "" || body.Relation == "" {
		response.UnprocessableEntity(w, "missing fields", map[string]string{"error": "name, mobile and relation are required"})
		return
	}
	user, err := h.svc.UpdateNominee(r.Context(), userID, body.Name, body.Mobile, body.Relation)
	if err != nil {
		if err == domain.ErrUserNotFound {
			response.NotFound(w, "user not found")
			return
		}
		response.InternalServerError(w, "an error occurred")
		return
	}
	response.OK(w, user)
}
