package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
		user.IsAdmin = true
	})
	if err != nil {
		return err
	}

	_, err = factories.Post.CreateMany(ctx, 30)
	if err != nil {
		return err
	}
	_, err = factories.Post.CreateMany(ctx, 12, factories.Published)
	if err != nil {
		return err
	}
	for _, name := range []string{"Go", "Laravel", "Design", "Releases"} {
		_, err = factories.Category.Create(ctx, func(c *models.Category) {
			c.Name, c.Slug = name, str.Slug(name)
		})
		if err != nil {
			return err
		}
	}
	_, err = factories.KitchenSink.CreateMany(ctx, 18)
	if err != nil {
		return err
	}
	// Some have no start or end, and are inactive, for the table's filters.
	_, err = factories.KitchenSink.CreateMany(ctx, 6, func(k *models.KitchenSink) {
		k.StartsAt, k.EndsAt, k.Active = nil, nil, false
	})

	return err
}
