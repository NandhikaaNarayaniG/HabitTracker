package domain

import "time"

// BadgeRule defines a configurable badge (e.g. streak milestone). Not user-specific.
type BadgeRule struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	StreakMilestone int    `json:"streak_milestone"` // Grant when user's streak reaches this
}

// UserBadge records that a user earned a badge.
type UserBadge struct {
	UserID   string    `json:"user_id"`
	BadgeID  string    `json:"badge_id"`
	EarnedAt time.Time `json:"earned_at"`
}

// BadgeWithEarned extends BadgeRule with earned timestamp for API responses.
type BadgeWithEarned struct {
	BadgeRule
	EarnedAt *time.Time `json:"earned_at,omitempty"`
}
