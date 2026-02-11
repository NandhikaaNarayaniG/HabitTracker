package notification

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"habittracker/backend/internal/domain"
)

// Service handles simulated nominee notifications (e.g. on monitored session failure).
type Service struct {
	repo domain.NotificationRepository
}

// NewService returns a new notification service.
func NewService(repo domain.NotificationRepository) *Service {
	return &Service{repo: repo}
}

// NotifyNominee creates a notification for the nominee (simulated; no push/email).
func (s *Service) NotifyNominee(ctx context.Context, recipientID, actorID, sessionID, message string) error {
	n := &domain.Notification{
		ID:          generateID(),
		RecipientID: recipientID,
		ActorID:     actorID,
		SessionID:   sessionID,
		Message:     message,
		Read:        false,
		CreatedAt:   time.Now(),
	}
	return s.repo.Create(ctx, n)
}

// ListByRecipient returns notifications for the given user (e.g. nominee inbox).
func (s *Service) ListByRecipient(ctx context.Context, recipientID string, limit, offset int) ([]*domain.Notification, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.ListByRecipient(ctx, recipientID, limit, offset)
}

// MarkRead marks a notification as read (only for the recipient).
func (s *Service) MarkRead(ctx context.Context, id, recipientID string) error {
	return s.repo.MarkRead(ctx, id, recipientID)
}

func generateID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
