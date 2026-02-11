package auth

import (
	"encoding/json"
	"net/http"

	"habittracker/backend/internal/domain"
	"habittracker/backend/pkg/response"

	"github.com/go-playground/validator/v10"
)

// Handler exposes auth HTTP endpoints (thin controller).
type Handler struct {
	svc      *Service
	validate *validator.Validate
}

// NewHandler returns a new auth handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc, validate: validator.New()}
}

// Register handles POST /auth/register.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}

	var in RegisterInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.BadRequest(w, "invalid request body", nil)
		return
	}

	if err := h.validate.Struct(&in); err != nil {
		details := validationDetails(err)
		response.UnprocessableEntity(w, "validation failed", details)
		return
	}

	result, err := h.svc.Register(r.Context(), in)
	if err != nil {
		h.writeAuthError(w, err)
		return
	}

	response.Created(w, result)
}

// VerifyOTP handles POST /auth/verify-otp.
func (h *Handler) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}

	var in VerifyOTPInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.BadRequest(w, "invalid request body", nil)
		return
	}

	if err := h.validate.Struct(&in); err != nil {
		details := validationDetails(err)
		response.UnprocessableEntity(w, "validation failed", details)
		return
	}

	if err := h.svc.VerifyOTP(r.Context(), in); err != nil {
		h.writeAuthError(w, err)
		return
	}

	response.OK(w, map[string]string{"message": "mobile number verified successfully"})
}

// Login handles POST /auth/login.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
		return
	}

	var in LoginInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.BadRequest(w, "invalid request body", nil)
		return
	}

	if err := h.validate.Struct(&in); err != nil {
		details := validationDetails(err)
		response.UnprocessableEntity(w, "validation failed", details)
		return
	}

	result, err := h.svc.Login(r.Context(), in)
	if err != nil {
		h.writeAuthError(w, err)
		return
	}

	response.OK(w, result)
}

func (h *Handler) writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case err == domain.ErrUserAlreadyExists:
		response.Conflict(w, "user with this mobile number already exists")
	case err == domain.ErrInvalidCredentials:
		response.Unauthorized(w, "invalid mobile number or password")
	case err == domain.ErrMobileNotVerified:
		response.Forbidden(w, "mobile number not verified; please verify OTP first")
	case err == domain.ErrInvalidOTP:
		response.BadRequest(w, "invalid or expired OTP", nil)
	case err == domain.ErrUserNotFound:
		response.NotFound(w, "user not found")
	default:
		response.InternalServerError(w, "an error occurred")
	}
}

func validationDetails(err error) map[string]string {
	details := make(map[string]string)
	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, e := range ve {
			details[e.Field()] = e.Tag()
		}
	}
	return details
}
