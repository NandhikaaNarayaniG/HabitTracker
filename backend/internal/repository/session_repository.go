package repository

import (
	"context"
	"sync"

	"habittracker/backend/internal/domain"
)

// MemorySessionRepository is an in-memory implementation of SessionRepository.
type MemorySessionRepository struct {
	mu       sync.RWMutex
	sessions map[string]*domain.FocusSession
	byUser   map[string][]*domain.FocusSession // userID -> sessions (newest first for history)
}

// NewMemorySessionRepository returns a new in-memory session repository.
func NewMemorySessionRepository() *MemorySessionRepository {
	return &MemorySessionRepository{
		sessions: make(map[string]*domain.FocusSession),
		byUser:   make(map[string][]*domain.FocusSession),
	}
}

func (r *MemorySessionRepository) Create(ctx context.Context, session *domain.FocusSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[session.ID] = session
	r.byUser[session.UserID] = append([]*domain.FocusSession{session}, r.byUser[session.UserID]...)
	return nil
}

func (r *MemorySessionRepository) GetByID(ctx context.Context, id string) (*domain.FocusSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.sessions[id]
	if !ok {
		return nil, domain.ErrSessionNotFound
	}
	return copySession(s), nil
}

func (r *MemorySessionRepository) Update(ctx context.Context, session *domain.FocusSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.sessions[session.ID]; !ok {
		return domain.ErrSessionNotFound
	}
	r.sessions[session.ID] = session
	// Update in byUser slice
	list := r.byUser[session.UserID]
	for i, s := range list {
		if s.ID == session.ID {
			list[i] = session
			break
		}
	}
	return nil
}

func (r *MemorySessionRepository) GetActiveByUserID(ctx context.Context, userID string) (*domain.FocusSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := r.byUser[userID]
	for _, s := range list {
		if s.State == domain.SessionStateStarted {
			return copySession(s), nil
		}
	}
	return nil, domain.ErrSessionNotFound
}

func (r *MemorySessionRepository) ListByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.FocusSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := r.byUser[userID]
	if list == nil {
		return []*domain.FocusSession{}, nil
	}
	total := len(list)
	if offset >= total {
		return []*domain.FocusSession{}, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	page := list[offset:end]
	out := make([]*domain.FocusSession, len(page))
	for i, s := range page {
		out[i] = copySession(s)
	}
	return out, nil
}

func copySession(s *domain.FocusSession) *domain.FocusSession {
	c := *s
	if s.NomineeID != nil {
		n := *s.NomineeID
		c.NomineeID = &n
	}
	if s.EndedAt != nil {
		t := *s.EndedAt
		c.EndedAt = &t
	}
	if s.DurationSeconds != nil {
		d := *s.DurationSeconds
		c.DurationSeconds = &d
	}
	if s.PlannedDurationMins != nil {
		p := *s.PlannedDurationMins
		c.PlannedDurationMins = &p
	}
	return &c
}
