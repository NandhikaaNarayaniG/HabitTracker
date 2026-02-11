package domain

import "time"

// User represents the core user entity.
type User struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Mobile         string    `json:"mobile"`
	PasswordHash   string    `json:"-"`
	NomineeID      *string   `json:"nominee_id,omitempty"` // Legacy/Optional linked user
	
	// Post-login flow fields
	Mode            string `json:"mode"`             // "focusive" or "monitored"
	NomineeName     string `json:"nominee_name"`     // For monitored mode
	NomineeMobile   string `json:"nominee_mobile"`   // For monitored mode
	NomineeRelation string `json:"nominee_relation"` // For monitored mode

	// Gamification
	Points int `json:"points"`

	MobileVerified bool      `json:"mobile_verified"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
