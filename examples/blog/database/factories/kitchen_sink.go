package factories

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

// KitchenSink makes kitchen sinks with every required field filled.
var KitchenSink = factory.New(func(fake *factory.Faker) models.KitchenSink {
	starts := fake.Future(90 * 24 * time.Hour).UTC().Truncate(time.Second)
	ends := starts.Add(time.Duration(fake.Number(1, 48)) * time.Hour)

	return models.KitchenSink{
		Name:     fake.Words(2),
		Email:    fake.Unique().Email(),
		Website:  fake.URL(),
		Price:    float64(fake.Number(100, 99999)) / 100,
		Category: fake.Pick("tools", "garden", "kitchen"),
		Priority: fake.Pick("low", "normal", "high"),
		Color:    fake.Pick("#ef4444", "#f59e0b", "#10b981", "#3b82f6", "#8b5cf6"),
		StartsAt: &starts,
		EndsAt:   &ends,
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
