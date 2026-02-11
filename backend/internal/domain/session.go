package domain

import "time"

// SessionState represents the lifecycle state of a focus session.
type SessionState string

const (
	SessionStateStarted  SessionState = "STARTED"
	SessionStateCompleted SessionState = "COMPLETED"
	SessionStateFailed   SessionState = "FAILED"
)

// FocusSession represents a single focus session (focusive or monitored).
type FocusSession struct {
	ID                   string       `json:"id"`
	UserID               string       `json:"user_id"`                 // Owner of the session
	NomineeID            *string      `json:"nominee_id,omitempty"`    // Optional; set for monitored mode
	State                SessionState `json:"state"`
	PlannedDurationMins  *int         `json:"planned_duration_mins,omitempty"` // Optional target
	StartedAt            time.Time    `json:"started_at"`
	EndedAt              *time.Time   `json:"ended_at,omitempty"`
	DurationSeconds      *int         `json:"duration_seconds,omitempty"` // Set when COMPLETED or FAILED
	CreatedAt            time.Time    `json:"created_at"`
	UpdatedAt            time.Time    `json:"updated_at"`
}

// IsActive returns true if the session is in STARTED state.
func (s *FocusSession) IsActive() bool {
	return s.State == SessionStateStarted
}
