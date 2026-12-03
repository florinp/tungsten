package models

import "time"

// Comment is a reader's comment on a post. A comment whose post was
// removed keeps a null post_id, so it can be moved to another post.
type Comment struct {
	ID       int64  `json:"id"`
	PostID   *int64 `json:"post_id"`
	Author   string `json:"author"`
	Body     string `json:"body"`
	Position int    `json:"position"`
	// Approved comments are shown to readers.
	Approved  bool      `json:"approved"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
