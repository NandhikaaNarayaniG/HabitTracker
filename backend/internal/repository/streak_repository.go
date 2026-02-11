package repository

import (
	"context"
	"sort"
	"sync"
)

// MemoryStreakRepository stores user daily completions (idempotent per user+date).
type MemoryStreakRepository struct {
	mu    sync.RWMutex
	days  map[string]map[string]struct{} // userID -> set of dates
}

// NewMemoryStreakRepository returns a new in-memory streak repository.
func NewMemoryStreakRepository() *MemoryStreakRepository {
	return &MemoryStreakRepository{
		days: make(map[string]map[string]struct{}),
	}
}

func (r *MemoryStreakRepository) AddCompletion(ctx context.Context, userID, date string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.days[userID] == nil {
		r.days[userID] = make(map[string]struct{})
	}
	r.days[userID][date] = struct{}{}
	return nil
}

func (r *MemoryStreakRepository) GetCompletionDates(ctx context.Context, userID string) ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	set := r.days[userID]
	if len(set) == 0 {
		return []string{}, nil
	}
	dates := make([]string, 0, len(set))
	for d := range set {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	return dates, nil
}
