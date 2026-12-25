package models

import (
	"time"

	"go.laravel.com/model"
)

// Category groups posts by topic. It is a simple resource in the admin:
// created, edited and viewed in modals on its list page.
type Category struct {
	model.Model

	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	// SortOrder places the category in lists; admins drag rows to change it.
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
