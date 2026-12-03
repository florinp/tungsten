package models

import "time"

// PostStatus is whether a post is visible to readers.
type PostStatus string

const (
	PostDraft     PostStatus = "draft"
	PostPublished PostStatus = "published"
)

type Post struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	// Slug is the post's URL segment, generated from the title on create.
	Slug   string     `json:"slug"`
	Body   string     `json:"body"`
	Status PostStatus `json:"status"`
	// PublishedAt is when a published post went live.
	PublishedAt *time.Time `json:"published_at"`
	Featured    bool       `json:"featured"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
