package testapp

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/queue"
	"go.laravel.com/schema"
	"go.laravel.com/session"
)

// Migrations create the users, sessions and posts tables.
var Migrations = []db.Migration{
	{Name: "0001_create_users_table", Run: func(ctx context.Context) error {
		err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
			table.ID()
			table.String("name")
			table.String("email").Unique()
			table.String("password")
			table.RememberToken()
			table.Boolean("is_admin").Default(false)
			table.Timestamps()
		})
		if err != nil {
			return err
		}

		return session.CreateTable(ctx)
	}},
	{Name: "0002_create_posts_table", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
			table.ID()
			table.String("title")
			table.Text("body")
			table.String("status").Default("draft")
			table.Boolean("featured").Default(false)
			table.String("slug").Default("")
			table.Timestamp("published_at").Nullable()
			table.JSON("tags").Default("[]")
			table.JSON("links").Default("[]")
			table.JSON("aliases").Default("[]")
			table.Timestamps()
		})
	}},
	{Name: "0003_create_events_table", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "events", func(table *schema.Blueprint) {
			table.ID()
			table.String("name")
			table.Timestamp("starts_at")
			table.Timestamp("ends_at")
			table.Timestamps()
		})
	}},
	{Name: "0004_create_categories_table", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "categories", func(table *schema.Blueprint) {
			table.ID()
			table.String("name").Unique()
			table.String("slug").Default("")
			table.Text("description").Default("")
			table.Timestamps()
		})
	}},
	{Name: "0005_create_articles_tables", Run: func(ctx context.Context) error {
		err := schema.Create(ctx, "articles", func(table *schema.Blueprint) {
			table.ID()
			table.String("title")
			table.ForeignID("author_id").Nullable()
			table.ForeignID("post_id").Nullable()
			table.String("cover").Nullable()
			table.JSON("gallery").Default("[]")
			table.Timestamps()
		})
		if err == nil {
			err = schema.Create(ctx, "comments", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("article_id").Nullable()
				table.Text("body")
				table.Integer("position").Default(0)
				table.Timestamps()
			})
		}
		if err == nil {
			err = schema.Create(ctx, "article_category", func(table *schema.Blueprint) {
				table.ForeignID("article_id")
				table.ForeignID("category_id")
				table.Primary("article_id", "category_id")
			})
		}
		return err
	}},
	// Queued actions run as job batches, tracked in the batch tables.
	{Name: "0006_create_jobs_table", Run: queue.CreateTables},
	TenantMigration,
	PagesMigration,
	OrdersMigration,
}

// Users makes users; Admin makes them admins.
var Users = factory.New(func(fake *factory.Faker) User {
	return User{Name: fake.Name(), Email: fake.Unique().Email(), Password: fake.Password()}
})

// Admin is a factory state that makes the user an admin.
func Admin(u *User) { u.IsAdmin = true }

// Posts makes draft posts.
var Posts = factory.New(func(fake *factory.Faker) Post {
	return Post{Title: fake.Sentence(), Body: fake.Paragraph(), Status: "draft", Tags: db.NewJSON([]string{}), Links: db.NewJSON([]Link{}), Aliases: db.NewJSON([]string{})}
})

// Events makes events a week from now.
var Events = factory.New(func(fake *factory.Faker) Event {
	starts := time.Now().UTC().Add(7 * 24 * time.Hour).Truncate(time.Second)

	return Event{Name: fake.Sentence(), StartsAt: starts, EndsAt: starts.Add(time.Hour)}
})

// Categories makes categories.
var Categories = factory.New(func(fake *factory.Faker) Category {
	name := fake.Unique().Word()

	return Category{Name: name, Slug: name}
})

// Articles makes articles without relations.
var Articles = factory.New(func(fake *factory.Faker) Article {
	return Article{Title: fake.Sentence(), Gallery: db.NewJSON([]string{})}
})

// Comments makes comments.
var Comments = factory.New(func(fake *factory.Faker) Comment {
	return Comment{Body: fake.Sentence()}
})
