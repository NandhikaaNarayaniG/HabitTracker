package streak

import (
	"context"
	"time"

	"habittracker/backend/internal/domain"
)

// Service handles daily streak tracking (idempotent per user per day).
type Service struct {
	repo domain.StreakRepository
}

// NewService returns a new streak service.
func NewService(repo domain.StreakRepository) *Service {
	return &Service{repo: repo}
}

// RecordCompletion records that the user completed at least one session on the given date.
// Idempotent: multiple completions on the same day do not change streak count.
func (s *Service) RecordCompletion(ctx context.Context, userID, date string) error {
	return s.repo.AddCompletion(ctx, userID, date)
}

// GetStreak returns current and longest streak for the user.
func (s *Service) GetStreak(ctx context.Context, userID string) (*domain.StreakResult, error) {
	dates, err := s.repo.GetCompletionDates(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(dates) == 0 {
		return &domain.StreakResult{CurrentStreak: 0, LongestStreak: 0}, nil
	}
	current := computeCurrentStreak(dates)
	longest := computeLongestStreak(dates)
	return &domain.StreakResult{CurrentStreak: current, LongestStreak: longest}, nil
}

// computeCurrentStreak: consecutive days ending at "today" or at the latest completion date.
func computeCurrentStreak(dates []string) int {
	today := time.Now().UTC().Format("2006-01-02")
	latest := dates[len(dates)-1]
	ref := latest
	if latest > today {
		ref = today
	}
	set := make(map[string]struct{})
	for _, d := range dates {
		set[d] = struct{}{}
	}
	count := 0
	for {
		expected := dateAdd(ref, -count)
		if _, ok := set[expected]; !ok {
			break
		}
		count++
	}
	return count
}

// computeLongestStreak: longest run of consecutive days in the sorted list.
func computeLongestStreak(dates []string) int {
	if len(dates) == 0 {
		return 0
	}
	max := 1
	run := 1
	for i := 1; i < len(dates); i++ {
		if dateDelta(dates[i], dates[i-1]) == 1 {
			run++
			if run > max {
				max = run
			}
		} else {
			run = 1
		}
	}
	return max
}

func dateAdd(date string, days int) string {
	t, _ := time.Parse("2006-01-02", date)
	t = t.AddDate(0, 0, days)
	return t.Format("2006-01-02")
}

func dateDelta(a, b string) int {
	ta, _ := time.Parse("2006-01-02", a)
	tb, _ := time.Parse("2006-01-02", b)
	return int(ta.Sub(tb).Hours() / 24)
}
