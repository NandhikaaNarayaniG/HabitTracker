package streak

import (
	"net/http"

	"habittracker/backend/pkg/middleware"
	"habittracker/backend/pkg/response"
)

// Handler exposes streak endpoints.
type Handler struct {
	svc *Service
}

// NewHandler returns a new streak handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Get handles GET /streak (current user's streak).
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}
	userID := middleware.UserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "unauthorized")
		return
	}
	res, err := h.svc.GetStreak(r.Context(), userID)
	if err != nil {
		response.InternalServerError(w, "an error occurred")
		return
	}
	response.OK(w, res)
}
