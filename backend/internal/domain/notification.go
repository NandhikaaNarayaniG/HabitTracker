package domain

import "time"

// Notification represents a simulated notification (e.g. to nominee when a monitored session fails).
type Notification struct {
	ID           string    `json:"id"`
	RecipientID  string    `json:"recipient_id"`  // Nominee user ID
	ActorID      string    `json:"actor_id"`     // User who triggered (e.g. failed session)
	SessionID    string    `json:"session_id"`
	Message      string    `json:"message"`
	Read         bool      `json:"read"`
	CreatedAt    time.Time `json:"created_at"`
}
