package models

import (
	"time"

	"go.laravel.com/model"
)

// Team is a group of writers: the tenant of the writers' panel at /app.
// Its pages are under /app/{slug}.
type Team struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Members   []User    `json:"members,omitzero" model:"belongs_to_many,table=team_user"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
