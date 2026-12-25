package models

import (
	"time"

	"go.laravel.com/model"
)

// Tag labels posts; a post has many tags and a tag many posts.
type Tag struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
