package models

import (
	"time"

	"go.laravel.com/model"
)

// PitchStatus is where a pitch stands.
type PitchStatus string

const (
	PitchNew      PitchStatus = "new"
	PitchAccepted PitchStatus = "accepted"
	PitchDeclined PitchStatus = "declined"
)

// Pitch is a team's idea for a post. It belongs to its team by team_id,
// which the writers' panel sets and scopes by.
type Pitch struct {
	model.Model

	ID        int64       `json:"id"`
	TeamID    int64       `json:"team_id"`
	Title     string      `json:"title"`
	Notes     string      `json:"notes"`
	Status    PitchStatus `json:"status"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}
