// Package testapp is a small Laravel for Go app with an admin panel, used by
// the framework's own HTTP tests.
package testapp

import (
	"time"

	"go.laravel.com/db"
)

// User signs in to the panel. Only admins pass its access gate.
type User struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	IsAdmin       bool      `json:"is_admin"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Post is the resource under test.
type Post struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Body     string `json:"body"`
	Status   string `json:"status"`
	Featured bool   `json:"featured"`
	// Slug is generated from the title while it is empty.
	Slug string `json:"slug"`
	// PublishedAt is asked for only when the status is "published".
	PublishedAt *time.Time        `json:"published_at"`
	Tags        db.JSON[[]string] `json:"tags"`
	Links       db.JSON[[]Link]   `json:"links"`
	Aliases     db.JSON[[]string] `json:"aliases"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// Link is one item of a post's links repeater.
type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
	Kind  string `json:"kind"`
	// Icon's options depend on Kind, to test per-item eval patches.
	Icon string `json:"icon"`
}

// Event is created through a wizard.
type Event struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Category is a simple resource: it is created and edited in modals.
type Category struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
