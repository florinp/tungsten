package factories

import (
	"strconv"
	"time"

	"go.laravel.com/factory"
	"go.laravel.com/str"

	"app/models"
)

var Post = factory.New(func(fake *factory.Faker) models.Post {
	title := fake.Sentence()

	return models.Post{
		Title: title,
		Slug:  str.Slug(title) + "-" + strconv.Itoa(fake.Unique().Number(1000, 9999999)),
		// Markdown, as the admin's markdown editor writes it.
		Body:   fake.Paragraph() + "\n\n- **" + fake.Word() + "**: " + fake.Sentence() + "\n- " + fake.Sentence(),
		Status: models.PostDraft,
		Views:  fake.Number(0, 5000),
	}
})

// Published makes the post published a day ago.
func Published(post *models.Post) {
	at := time.Now().UTC().Add(-24 * time.Hour).Truncate(time.Second)
	post.Status = models.PostPublished
	post.PublishedAt = &at
}
