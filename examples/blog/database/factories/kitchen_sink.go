package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

// KitchenSink makes kitchen sinks with every required field filled.
var KitchenSink = factory.New(func(fake *factory.Faker) models.KitchenSink {
	return models.KitchenSink{
		Name:     fake.Words(2),
		Email:    fake.Unique().Email(),
		Priority: "normal",
		Active:   true,
		Features: db.NewJSON([]string{}),
		Channels: db.NewJSON([]string{}),
		Tags:     db.NewJSON([]string{}),
		Metadata: db.NewJSON(map[string]string{}),
		Variants: db.NewJSON([]models.KitchenSinkVariant{}),
		Aliases:  db.NewJSON([]string{}),
		Rating:   3,
	}
})
