package otp

import (
	"crypto/rand"
	"math/big"
	"time"
)

const (
	OTPLength = 6
	OTPTTL   = 5 * time.Minute
)

// Service handles OTP generation and verification.
type Service struct {
	store Store
	ttl   time.Duration
}

// NewService returns a new OTP service.
func NewService(store Store) *Service {
	return &Service{store: store, ttl: OTPTTL}
}

// Generate creates a 6-digit OTP for the given mobile and stores it.
func (s *Service) Generate(mobile string) (string, error) {
	code, err := generateNumericOTP(OTPLength)
	if err != nil {
		return "", err
	}
	if err := s.store.Set(mobile, code, s.ttl); err != nil {
		return "", err
	}
	return code, nil
}

// Verify checks the OTP for the given mobile and deletes it on success.
func (s *Service) Verify(mobile, code string) (bool, error) {
	stored, ok := s.store.Get(mobile)
	if !ok {
		return false, nil
	}
	if stored != code {
		return false, nil
	}
	_ = s.store.Delete(mobile)
	return true, nil
}

func generateNumericOTP(length int) (string, error) {
	const digits = "0123456789"
	b := make([]byte, length)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		b[i] = digits[n.Int64()]
	}
	return string(b), nil
}

// FormatOTPForLog avoids logging full OTP in production; use for dev only.
func FormatOTPForLog(otp string) string {
	if len(otp) <= 2 {
		return "**"
	}
	return otp[:2] + "****"
}
