package factories

import (
	"strconv"

	"go.laravel.com/factory"
	"go.laravel.com/str"

	"app/models"
)

var Team = factory.New(func(fake *factory.Faker) models.Team {
	name := fake.Company()

	return models.Team{Name: name, Slug: str.Slug(name) + "-" + strconv.Itoa(fake.Unique().Number(1000, 9999999))}
})

// Pitch makes new pitches; set TeamID.
var Pitch = factory.New(func(fake *factory.Faker) models.Pitch {
	return models.Pitch{Title: fake.Sentence(), Notes: fake.Paragraph(), Status: models.PitchNew}
})
