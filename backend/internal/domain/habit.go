package domain

import "time"

// Habit represents a user's habit to be tracked.
type Habit struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	Name           string    `json:"name"`
	Frequency      string    `json:"frequency"` // "Daily", "Weekly", etc.
	CurrentStreak  int       `json:"current_streak"`
	LastCompleted  *time.Time `json:"last_completed,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
