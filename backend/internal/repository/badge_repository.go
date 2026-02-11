package repository

import (
	"context"
	"sync"
	"time"

	"habittracker/backend/internal/domain"
)

// MemoryBadgeRepository stores user badges. Badge rules are provided by config, not stored here.
type MemoryBadgeRepository struct {
	mu         sync.RWMutex
	userBadges map[string]map[string]*domain.UserBadge // userID -> badgeID -> UserBadge
}

// NewMemoryBadgeRepository returns a new in-memory badge repository.
func NewMemoryBadgeRepository() *MemoryBadgeRepository {
	return &MemoryBadgeRepository{
		userBadges: make(map[string]map[string]*domain.UserBadge),
	}
}

func (r *MemoryBadgeRepository) Grant(ctx context.Context, userID, badgeID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.userBadges[userID] == nil {
		r.userBadges[userID] = make(map[string]*domain.UserBadge)
	}
	if _, exists := r.userBadges[userID][badgeID]; exists {
		return nil // idempotent
	}
	ub := &domain.UserBadge{UserID: userID, BadgeID: badgeID, EarnedAt: time.Now()}
	r.userBadges[userID][badgeID] = ub
	return nil
}

func (r *MemoryBadgeRepository) HasBadge(ctx context.Context, userID, badgeID string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.userBadges[userID] == nil {
		return false, nil
	}
	_, ok := r.userBadges[userID][badgeID]
	return ok, nil
}

func (r *MemoryBadgeRepository) ListUserBadges(ctx context.Context, userID string) ([]*domain.UserBadge, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	badges := r.userBadges[userID]
	if len(badges) == 0 {
		return []*domain.UserBadge{}, nil
	}
	out := make([]*domain.UserBadge, 0, len(badges))
	for _, ub := range badges {
		c := *ub
		out = append(out, &c)
	}
	return out, nil
}
