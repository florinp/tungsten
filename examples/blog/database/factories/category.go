package factories

import (
	"strconv"

	"go.laravel.com/factory"
	"go.laravel.com/str"

	"app/models"
)

var Category = factory.New(func(fake *factory.Faker) models.Category {
	name := fake.Word()

	return models.Category{
		Name:        name,
		Slug:        str.Slug(name) + "-" + strconv.Itoa(fake.Unique().Number(1000, 9999999)),
		Description: fake.Sentence(),
	}
})
