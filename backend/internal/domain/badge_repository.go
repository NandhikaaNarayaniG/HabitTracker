package domain

import "context"

// BadgeRepository defines the contract for badge and user-badge persistence.
type BadgeRepository interface {
	// Grant adds a user-badge if not already granted (idempotent).
	Grant(ctx context.Context, userID, badgeID string) error
	// HasBadge returns true if the user has the badge.
	HasBadge(ctx context.Context, userID, badgeID string) (bool, error)
	// ListUserBadges returns raw user-badge records (service merges with BadgeRules for name/description).
	ListUserBadges(ctx context.Context, userID string) ([]*UserBadge, error)
}
