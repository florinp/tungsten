package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTagsAndCommentsTables(ctx context.Context) error {
	err := schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.ForeignID("author_id").Nullable()
		table.String("cover").Nullable()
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
