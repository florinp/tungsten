package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSlugAndPublishedAtToPostsTable(ctx context.Context) error {
	return schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.String("slug").Default("")
		table.Timestamp("published_at").Nullable()
	})
}
