package domain

import "context"

// StreakRepository defines the contract for daily completion / streak persistence.
type StreakRepository interface {
	// AddCompletion records a completion for the given user and date (idempotent: same date is no-op for streak count).
	AddCompletion(ctx context.Context, userID, date string) error
	// GetCompletionDates returns all dates (YYYY-MM-DD) for the user, ascending (oldest first).
	GetCompletionDates(ctx context.Context, userID string) ([]string, error)
}
