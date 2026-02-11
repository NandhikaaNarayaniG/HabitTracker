package repository

import (
	"context"
	"sync"

	"habittracker/backend/internal/domain"
)

// MemoryUserRepository is an in-memory implementation of UserRepository (suitable for dev/testing).
type MemoryUserRepository struct {
	mu    sync.RWMutex
	users map[string]*domain.User
	byID  map[string]*domain.User
}

// NewMemoryUserRepository returns a new in-memory user repository.
func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{
		users: make(map[string]*domain.User),
		byID:  make(map[string]*domain.User),
	}
}

func (r *MemoryUserRepository) Create(ctx context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.users[user.Mobile]; exists {
		return domain.ErrUserAlreadyExists
	}
	r.users[user.Mobile] = user
	r.byID[user.ID] = user
	return nil
}

func (r *MemoryUserRepository) GetByMobile(ctx context.Context, mobile string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.users[mobile]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	return copyUser(u), nil
}

func (r *MemoryUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	return copyUser(u), nil
}

func (r *MemoryUserRepository) Update(ctx context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.users[user.Mobile]
	if !ok {
		return domain.ErrUserNotFound
	}
	existing.MobileVerified = user.MobileVerified
	existing.UpdatedAt = user.UpdatedAt
	existing.Name = user.Name
	existing.NomineeID = user.NomineeID
	
	// Post-login flow fields
	existing.Mode = user.Mode
	existing.NomineeName = user.NomineeName
	existing.NomineeMobile = user.NomineeMobile
	existing.NomineeRelation = user.NomineeRelation
	return nil
}

func copyUser(u *domain.User) *domain.User {
	c := *u
	if u.NomineeID != nil {
		n := *u.NomineeID
		c.NomineeID = &n
	}
	return &c
}
