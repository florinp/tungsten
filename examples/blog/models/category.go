package models

import "time"

// Category groups posts by topic. It is a simple resource in the admin:
// created, edited and viewed in modals on its list page.
type Category struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	// SortOrder places the category in lists; admins drag rows to change it.
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
