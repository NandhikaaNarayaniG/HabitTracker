package domain

import "context"

// NotificationRepository defines the contract for notification persistence.
type NotificationRepository interface {
	Create(ctx context.Context, n *Notification) error
	ListByRecipient(ctx context.Context, recipientID string, limit, offset int) ([]*Notification, error)
	MarkRead(ctx context.Context, id, recipientID string) error
}
