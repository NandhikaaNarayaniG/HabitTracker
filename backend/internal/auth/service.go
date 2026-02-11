package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"
	 "log"


	"habittracker/backend/internal/domain"
	"habittracker/backend/internal/otp"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	bcryptCost     = 12
	jwtExpiryHours = 24
)

// Service holds business logic for authentication.
type Service struct {
	userRepo domain.UserRepository
	otpSvc   *otp.Service
	jwtSecret []byte
}

// NewService returns a new auth service.
func NewService(userRepo domain.UserRepository, otpSvc *otp.Service, jwtSecret []byte) *Service {
	return &Service{
		userRepo:  userRepo,
		otpSvc:   otpSvc,
		jwtSecret: jwtSecret,
	}
}

// RegisterInput is the input for user registration.
type RegisterInput struct {
	Name     string `json:"name" validate:"required,min=1,max=100"`
	Mobile   string `json:"mobile" validate:"required,len=10"`
	Password string `json:"password" validate:"required,min=8"`
}

// RegisterResult is returned after successful registration (OTP sent).
type RegisterResult struct {
	Message string `json:"message"`
	Mobile  string `json:"mobile"`
	// OTP returned only in dev for testing; omit in production.
	OTP string `json:"otp,omitempty"`
}

// Register creates a user and sends OTP to the given mobile.
func (s *Service) Register(ctx context.Context, in RegisterInput) (*RegisterResult, error) {
	_, err := s.userRepo.GetByMobile(ctx, in.Mobile)
	if err == nil {
		return nil, domain.ErrUserAlreadyExists
	}
	if !errors.Is(err, domain.ErrUserNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcryptCost)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	user := &domain.User{
		ID:             generateID(),
		Name:           in.Name,
		Mobile:         in.Mobile,
		PasswordHash:   string(hash),
		MobileVerified: false,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	code, err := s.otpSvc.Generate(in.Mobile)
	if err != nil {
		return nil, err
	}

	
	log.Printf("DEV OTP for %s: %s", in.Mobile, code)



	// In production: send code via SMS gateway; do not return in response.
	result := &RegisterResult{
		Message: "OTP sent to mobile number",
		Mobile:  in.Mobile,
	}
	// Expose OTP for development/testing when jwtSecret is empty or a dev flag is set.
	if len(s.jwtSecret) == 0 {
		result.OTP = code
	}
	return result, nil
}

// VerifyOTPInput is the input for OTP verification.
type VerifyOTPInput struct {
	Mobile string `json:"mobile" validate:"required,len=10"`
	OTP    string `json:"otp" validate:"required,len=6"`
}

// VerifyOTP verifies the OTP and marks the user's mobile as verified.
func (s *Service) VerifyOTP(ctx context.Context, in VerifyOTPInput) error {
	ok, err := s.otpSvc.Verify(in.Mobile, in.OTP)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrInvalidOTP
	}

	user, err := s.userRepo.GetByMobile(ctx, in.Mobile)
	if err != nil {
		return err
	}
	user.MobileVerified = true
	user.UpdatedAt = time.Now()
	return s.userRepo.Update(ctx, user)
}

// LoginInput is the input for login.
type LoginInput struct {
	Mobile   string `json:"mobile" validate:"required,len=10"`
	Password string `json:"password" validate:"required"`
}

// Claims holds JWT claims.
type Claims struct {
	UserID string `json:"user_id"`
	Mobile string `json:"mobile"`
	jwt.RegisteredClaims
}

// LoginResult is returned on successful login.
type LoginResult struct {
	Token string       `json:"token"`
	User  *domain.User `json:"user"`
}

// Login authenticates the user and returns a JWT and user info.
func (s *Service) Login(ctx context.Context, in LoginInput) (*LoginResult, error) {
	user, err := s.userRepo.GetByMobile(ctx, in.Mobile)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}
	if !user.MobileVerified {
		return nil, domain.ErrMobileNotVerified
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	exp := time.Now().Add(jwtExpiryHours * time.Hour)
	claims := &Claims{
		UserID: user.ID,
		Mobile: user.Mobile,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   user.ID,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return nil, err
	}

	// Don't expose password hash in response
	user.PasswordHash = ""
	return &LoginResult{Token: tokenString, User: user}, nil
}

func generateID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
