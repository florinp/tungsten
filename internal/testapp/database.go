package testapp

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/factory"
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
			table.Timestamps()
		})
	}},
}

// Users makes users; Admin makes them admins.
var Users = factory.New(func(fake *factory.Faker) User {
	return User{Name: fake.Name(), Email: fake.Unique().Email(), Password: fake.Password()}
})

// Admin is a factory state that makes the user an admin.
func Admin(u *User) { u.IsAdmin = true }

// Posts makes draft posts.
var Posts = factory.New(func(fake *factory.Faker) Post {
	return Post{Title: fake.Sentence(), Body: fake.Paragraph(), Status: "draft"}
})
