package notification

import (
	"net/http"
	"strconv"

	"habittracker/backend/internal/domain"
	"habittracker/backend/pkg/middleware"
	"habittracker/backend/pkg/response"

	"github.com/go-chi/chi/v5"
)

// Handler exposes notification endpoints (nominee inbox).
type Handler struct {
	svc *Service
}

// NewHandler returns a new notification handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// List handles GET /notifications.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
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
	list, err := h.svc.ListByRecipient(r.Context(), userID, limit, offset)
	if err != nil {
		response.InternalServerError(w, "an error occurred")
		return
	}
	if list == nil {
		list = []*domain.Notification{}
	}
	response.OK(w, map[string]interface{}{"notifications": list})
}

// MarkRead handles PATCH /notifications/:id/read.
func (h *Handler) MarkRead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}
	userID := middleware.UserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "unauthorized")
		return
	}
	id := chi.URLParam(r, "id")
	if id == "" {
		response.BadRequest(w, "notification id required", nil)
		return
	}
	if err := h.svc.MarkRead(r.Context(), id, userID); err != nil {
		response.InternalServerError(w, "an error occurred")
		return
	}
	response.NoContent(w)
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
