package badge

import (
	"net/http"

	"habittracker/backend/internal/domain"
	"habittracker/backend/pkg/middleware"
	"habittracker/backend/pkg/response"
)

// Handler exposes badge endpoints.
type Handler struct {
	svc *Service
}

// NewHandler returns a new badge handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ListMine handles GET /badges (current user's earned badges).
func (h *Handler) ListMine(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}
	userID := middleware.UserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "unauthorized")
		return
	}
	list, err := h.svc.ListUserBadges(r.Context(), userID)
	if err != nil {
		response.InternalServerError(w, "an error occurred")
		return
	}
	if list == nil {
		list = []*domain.BadgeWithEarned{}
	}
	response.OK(w, map[string]interface{}{"badges": list})
}

// ListRules handles GET /badges/rules (configurable badge rules, read-only).
func (h *Handler) ListRules(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}
	userID := middleware.UserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "unauthorized")
		return
	}
	rules := h.svc.GetRules()
	if rules == nil {
		rules = []domain.BadgeRule{}
	}
	response.OK(w, map[string]interface{}{"rules": rules})
}
