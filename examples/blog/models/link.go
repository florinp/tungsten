package models

// Link is a bookmark kept by the link service, an HTTP API outside the
// blog's database (services/linkapi). The admin lists and edits links
// through an HTTP-backed data source (admin/links.go).
type Link struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	URL    string `json:"url"`
	Tag    string `json:"tag"`
	Clicks int    `json:"clicks"`
}
