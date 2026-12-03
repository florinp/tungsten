package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Post = factory.New(func(fake *factory.Faker) models.Post {
	return models.Post{
		Title:  fake.Sentence(),
		Body:   fake.Paragraph(),
		Status: models.PostDraft,
	}
})

// Published makes the post published.
func Published(post *models.Post) {
	post.Status = models.PostPublished
}
