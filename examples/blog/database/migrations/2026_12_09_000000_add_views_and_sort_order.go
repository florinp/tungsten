package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addViewsAndSortOrder adds the posts' view count, which the posts table
// summarizes, and the categories' order, which admins drag rows to change.
func addViewsAndSortOrder(ctx context.Context) error {
	err := schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.Integer("views").Default(0)
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "categories", func(table *schema.Blueprint) {
		table.Integer("sort_order").Default(0)
	})
}
