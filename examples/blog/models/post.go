package models

import (
	"time"

	"go.laravel.com/model"
)

// PostStatus is whether a post is visible to readers.
type PostStatus string

const (
	PostDraft     PostStatus = "draft"
	PostPublished PostStatus = "published"
)

type Post struct {
	model.Model

	ID    int64  `json:"id"`
	Title string `json:"title"`
	// Slug is the post's URL segment, generated from the title on create.
	Slug   string     `json:"slug"`
	Body   string     `json:"body"`
	Status PostStatus `json:"status"`
	// PublishedAt is when a published post went live.
	PublishedAt *time.Time `json:"published_at"`
	Featured    bool       `json:"featured"`
	// Views counts the post's page views.
	Views int `json:"views"`
	// Cover is the path of the cover image on the public disk.
	Cover    *string `json:"cover"`
	AuthorID *int64  `json:"author_id"`
	Author   *User   `json:"author,omitzero" model:"belongs_to"`
	// Tags are joined through post_tag.
	Tags          []Tag     `json:"tags,omitzero" model:"belongs_to_many"`
	Comments      []Comment `json:"comments,omitzero" model:"has_many"`
	CommentsCount *int      `json:"comments_count,omitzero" model:"count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
