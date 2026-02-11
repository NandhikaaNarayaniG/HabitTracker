package otp

import (
	"sync"
	"time"
)

// StoredOTP holds OTP value and expiry.
type StoredOTP struct {
	Code      string
	ExpiresAt time.Time
}

// Store defines the contract for OTP storage (in-memory for now; swap for Redis in production).
type Store interface {
	Set(mobile, code string, ttl time.Duration) error
	Get(mobile string) (string, bool)
	Delete(mobile string) error
}

type memoryStore struct {
	mu   sync.RWMutex
	otps map[string]StoredOTP
}

// NewMemoryStore returns an in-memory OTP store.
func NewMemoryStore() Store {
	return &memoryStore{otps: make(map[string]StoredOTP)}
}

func (s *memoryStore) Set(mobile, code string, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.otps[mobile] = StoredOTP{Code: code, ExpiresAt: time.Now().Add(ttl)}
	return nil
}

func (s *memoryStore) Get(mobile string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	stored, ok := s.otps[mobile]
	if !ok || time.Now().After(stored.ExpiresAt) {
		return "", false
	}
	return stored.Code, true
}

func (s *memoryStore) Delete(mobile string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.otps, mobile)
	return nil
}
