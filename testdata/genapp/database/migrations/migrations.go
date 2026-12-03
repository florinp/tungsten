package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
	"go.laravel.com/session"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "2026_12_01_000000_create_posts_table", Run: createPostsTable},
}

func createUsersTable(ctx context.Context) error {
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
}

func createPostsTable(ctx context.Context) error {
	err := schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.String("slug")
		table.Text("body")
		table.String("status")
		table.Timestamp("published_at").Nullable()
		table.Boolean("featured").Default(false)
		table.String("cover").Nullable()
		table.ForeignID("author_id").Nullable()
		table.Timestamps()
	})
	if err == nil {
		err = schema.Create(ctx, "tags", func(table *schema.Blueprint) {
			table.ID()
			table.String("name").Unique()
			table.Timestamps()
		})
	}
	if err == nil {
		err = schema.Create(ctx, "post_tag", func(table *schema.Blueprint) {
			table.ForeignID("post_id")
			table.ForeignID("tag_id")
			table.Primary("post_id", "tag_id")
		})
	}
	if err == nil {
		err = schema.Create(ctx, "comments", func(table *schema.Blueprint) {
			table.ID()
			table.ForeignID("post_id").Nullable()
			table.String("author")
			table.Text("body")
			table.Integer("position").Default(0)
			table.Boolean("approved").Default(false)
			table.Timestamps()
		})
	}

	return err
}
