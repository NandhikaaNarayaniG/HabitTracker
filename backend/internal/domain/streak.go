package domain

// UserDailyCompletion records that a user completed at least one focus session on a given day.
// Date is in "2006-01-02" format (UTC). One row per user per day; idempotent for streak.
type UserDailyCompletion struct {
	UserID string `json:"user_id"`
	Date   string `json:"date"` // YYYY-MM-DD
}

// StreakResult is the result of streak computation.
type StreakResult struct {
	CurrentStreak  int `json:"current_streak"`  // Consecutive days ending at latest activity
	LongestStreak  int `json:"longest_streak"`  // All-time longest
}
