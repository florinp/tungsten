package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Tag = factory.New(func(fake *factory.Faker) models.Tag {
	return models.Tag{Name: fake.Unique().Word()}
})

var Comment = factory.New(func(fake *factory.Faker) models.Comment {
	return models.Comment{Author: fake.Name(), Body: fake.Sentence()}
})
