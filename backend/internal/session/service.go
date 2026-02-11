package session

import (
	"context"
	"errors"
	"time"

	"habittracker/backend/internal/domain"

	"crypto/rand"
	"encoding/hex"
)

// NotificationSender is implemented by the notification service for failure alerts (optional).
type NotificationSender interface {
	NotifyNominee(ctx context.Context, recipientID, actorID, sessionID, message string) error
}

// StreakRecorder is implemented by the streak service for idempotent daily tracking (optional).
type StreakRecorder interface {
	RecordCompletion(ctx context.Context, userID, date string) error
	GetStreak(ctx context.Context, userID string) (*domain.StreakResult, error)
}

// BadgeGranter is implemented by the badge service for streak milestones (optional).
type BadgeGranter interface {
	CheckAndGrantStreakBadges(ctx context.Context, userID string, currentStreak int) error
}

// Service holds business logic for focus sessions.
type Service struct {
	sessionRepo   domain.SessionRepository
	userRepo      domain.UserRepository // Optional; for default nominee on start
	notification  NotificationSender   // Optional; nil disables nominee notifications
	streak        StreakRecorder        // Optional; nil disables streak/badge
	badge         BadgeGranter         // Optional; nil disables badge grants
}

// NewService returns a new focus session service. Optional deps can be nil.
func NewService(sessionRepo domain.SessionRepository, userRepo domain.UserRepository, notification NotificationSender, streak StreakRecorder, badge BadgeGranter) *Service {
	return &Service{
		sessionRepo:  sessionRepo,
		userRepo:     userRepo,
		notification: notification,
		streak:       streak,
		badge:        badge,
	}
}

// StartInput is the input for starting a focus session.
type StartInput struct {
	UserID              string  `json:"-"` // Set from auth context
	NomineeID           *string `json:"nominee_id,omitempty"`   // Optional; monitored mode
	PlannedDurationMins *int    `json:"planned_duration_mins,omitempty"`
}

// Start begins a new focus session (focusive or monitored). Returns error if user already has an active session.
func (s *Service) Start(ctx context.Context, in StartInput) (*domain.FocusSession, error) {
	active, err := s.sessionRepo.GetActiveByUserID(ctx, in.UserID)
	if err == nil && active != nil {
		return nil, domain.ErrActiveSessionExists
	}
	if err != nil && !errors.Is(err, domain.ErrSessionNotFound) {
		return nil, err
	}

	nomineeID := in.NomineeID
	if nomineeID == nil && s.userRepo != nil {
		if u, err := s.userRepo.GetByID(ctx, in.UserID); err == nil && u.NomineeID != nil {
			nomineeID = u.NomineeID
		}
	}

	now := time.Now()
	session := &domain.FocusSession{
		ID:                  generateSessionID(),
		UserID:              in.UserID,
		NomineeID:           nomineeID,
		State:               domain.SessionStateStarted,
		PlannedDurationMins: in.PlannedDurationMins,
		StartedAt:           now,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

// CompleteInput is the input for completing a session.
type CompleteInput struct {
	UserID    string `json:"-"` // From auth context
	SessionID string `json:"session_id" validate:"required"`
}

// Complete marks a session as COMPLETED and sets duration.
func (s *Service) Complete(ctx context.Context, in CompleteInput) (*domain.FocusSession, error) {
	session, err := s.sessionRepo.GetByID(ctx, in.SessionID)
	if err != nil {
		return nil, err
	}
	if session.UserID != in.UserID {
		return nil, domain.ErrSessionNotFound
	}
	if session.State != domain.SessionStateStarted {
		return nil, domain.ErrSessionNotActive
	}

	now := time.Now()
	dur := int(now.Sub(session.StartedAt).Seconds())
	session.State = domain.SessionStateCompleted
	session.EndedAt = &now
	session.DurationSeconds = &dur
	session.UpdatedAt = now
	if err := s.sessionRepo.Update(ctx, session); err != nil {
		return nil, err
	}
	// Idempotent streak + configurable badge grants (no user-specific logic)
	if s.streak != nil {
		date := now.UTC().Format("2006-01-02")
		_ = s.streak.RecordCompletion(ctx, in.UserID, date)
		if res, err := s.streak.GetStreak(ctx, in.UserID); err == nil && s.badge != nil {
			_ = s.badge.CheckAndGrantStreakBadges(ctx, in.UserID, res.CurrentStreak)
		}
	}
	return session, nil
}

// FailInput is the input for failing a session.
type FailInput struct {
	UserID    string `json:"-"` // From auth context
	SessionID string `json:"session_id" validate:"required"`
}

// Fail marks a session as FAILED and sets duration.
func (s *Service) Fail(ctx context.Context, in FailInput) (*domain.FocusSession, error) {
	session, err := s.sessionRepo.GetByID(ctx, in.SessionID)
	if err != nil {
		return nil, err
	}
	if session.UserID != in.UserID {
		return nil, domain.ErrSessionNotFound
	}
	if session.State != domain.SessionStateStarted {
		return nil, domain.ErrSessionNotActive
	}

	now := time.Now()
	dur := int(now.Sub(session.StartedAt).Seconds())
	session.State = domain.SessionStateFailed
	session.EndedAt = &now
	session.DurationSeconds = &dur
	session.UpdatedAt = now
	if err := s.sessionRepo.Update(ctx, session); err != nil {
		return nil, err
	}
	// Simulated nominee notification on monitored session failure
	if s.notification != nil && session.NomineeID != nil {
		_ = s.notification.NotifyNominee(ctx, *session.NomineeID, session.UserID, session.ID, "A monitored focus session has failed.")
	}
	return session, nil
}

// GetActive returns the current active (STARTED) session for the user, if any.
func (s *Service) GetActive(ctx context.Context, userID string) (*domain.FocusSession, error) {
	return s.sessionRepo.GetActiveByUserID(ctx, userID)
}

// ListHistoryInput is the input for listing session history.
type ListHistoryInput struct {
	UserID string `json:"-"`
	Limit  int    `json:"limit"`  // Default 20
	Offset int    `json:"offset"` // Default 0
}

// ListHistory returns focus session history for the user (paginated).
func (s *Service) ListHistory(ctx context.Context, in ListHistoryInput) ([]*domain.FocusSession, error) {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if in.Offset < 0 {
		in.Offset = 0
	}
	return s.sessionRepo.ListByUserID(ctx, in.UserID, limit, in.Offset)
}

// GetByID returns a session by ID if it belongs to the user.
func (s *Service) GetByID(ctx context.Context, userID, sessionID string) (*domain.FocusSession, error) {
	session, err := s.sessionRepo.GetByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session.UserID != userID {
		return nil, domain.ErrSessionNotFound
	}
	return session, nil
}

func generateSessionID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
