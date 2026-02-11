package domain

import "context"

// SessionRepository defines the contract for focus session persistence.
type SessionRepository interface {
	Create(ctx context.Context, session *FocusSession) error
	GetByID(ctx context.Context, id string) (*FocusSession, error)
	Update(ctx context.Context, session *FocusSession) error
	GetActiveByUserID(ctx context.Context, userID string) (*FocusSession, error)
	ListByUserID(ctx context.Context, userID string, limit, offset int) ([]*FocusSession, error)
}
