package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	admin, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
		user.IsAdmin = true
	})
	if err != nil {
		return err
	}
	// This admin must set up two-factor authentication at their first
	// sign-in (admin.MustUseMFA).
	if _, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "MFA Admin"
		user.Email = "mfa@example.com"
		user.IsAdmin = true
	}); err != nil {
		return err
	}
	// Only admins write posts: the post form's author select offers them.
	writers, err := factories.User.CreateMany(ctx, 4, factories.Admin)
	if err != nil {
		return err
	}
	authors := append([]models.User{admin}, writers...)

	var tags []models.Tag
	for _, name := range []string{"go", "laravel", "inertia", "react", "tutorial", "release"} {
		tag, err := factories.Tag.Create(ctx, func(t *models.Tag) { t.Name = name })
		if err != nil {
			return err
		}
		tags = append(tags, tag)
	}

	drafts, err := factories.Post.CreateMany(ctx, 30)
	if err != nil {
		return err
	}
	published, err := factories.Post.CreateMany(ctx, 12, factories.Published)
	if err != nil {
		return err
	}
	// Each post gets an author, a tag or two, and up to three comments.
	for i, post := range append(drafts, published...) {
		author := authors[i%len(authors)]
		if err := model.Update(ctx, &post, db.Values{"author_id": author.ID}); err != nil {
			return err
		}
		if err := model.AttachTo(ctx, &post, "tags", tags[i%len(tags)].ID, tags[(i+2)%len(tags)].ID); err != nil {
			return err
		}
		for n := range i % 4 {
			_, err := factories.Comment.Create(ctx, func(c *models.Comment) {
				c.PostID, c.Position, c.Approved = &post.ID, n, n%2 == 0
			})
			if err != nil {
				return err
			}
		}
	}
	for i, name := range []string{"Go", "Laravel", "Design", "Releases"} {
		_, err = factories.Category.Create(ctx, func(c *models.Category) {
			c.Name, c.Slug, c.SortOrder = name, str.Slug(name), i+1
		})
		if err != nil {
			return err
		}
	}
	// The writers' panel has teams: the test user writes for both, the
	// other writers for one each, and each team has its own pitches.
	for i, name := range []string{"Acme", "Globex"} {
		team, err := factories.Team.Create(ctx, func(t *models.Team) { t.Name, t.Slug = name, str.Slug(name) })
		if err != nil {
			return err
		}
		members := []int64{admin.ID, writers[i].ID, writers[i+2].ID}
		if err := model.AttachTo(ctx, &team, "members", members...); err != nil {
			return err
		}
		if _, err := factories.Pitch.CreateMany(ctx, 4+i*3, func(p *models.Pitch) { p.TeamID = team.ID }); err != nil {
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
