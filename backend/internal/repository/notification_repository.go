package repository

import (
	"context"
	"sync"

	"habittracker/backend/internal/domain"
)

// MemoryNotificationRepository is an in-memory implementation of NotificationRepository.
type MemoryNotificationRepository struct {
	mu            sync.RWMutex
	notifications []*domain.Notification
	byRecipient   map[string][]*domain.Notification
}

// NewMemoryNotificationRepository returns a new in-memory notification repository.
func NewMemoryNotificationRepository() *MemoryNotificationRepository {
	return &MemoryNotificationRepository{
		notifications: nil,
		byRecipient:   make(map[string][]*domain.Notification),
	}
}

func (r *MemoryNotificationRepository) Create(ctx context.Context, n *domain.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.notifications = append(r.notifications, n)
	r.byRecipient[n.RecipientID] = append(r.byRecipient[n.RecipientID], n)
	return nil
}

func (r *MemoryNotificationRepository) ListByRecipient(ctx context.Context, recipientID string, limit, offset int) ([]*domain.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := r.byRecipient[recipientID]
	if list == nil {
		return []*domain.Notification{}, nil
	}
	total := len(list)
	if offset >= total {
		return []*domain.Notification{}, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	out := make([]*domain.Notification, 0, end-offset)
	for i := offset; i < end; i++ {
		out = append(out, copyNotification(list[i]))
	}
	return out, nil
}

func (r *MemoryNotificationRepository) MarkRead(ctx context.Context, id, recipientID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.byRecipient[recipientID]
	for _, n := range list {
		if n.ID == id {
			n.Read = true
			return nil
		}
	}
	return nil
}

func copyNotification(n *domain.Notification) *domain.Notification {
	c := *n
	return &c
}
