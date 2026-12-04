package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addContentToKitchenSinksTable(ctx context.Context) error {
	return schema.Alter(ctx, "kitchen_sinks", func(table *schema.Blueprint) {
		table.Text("notes").Default("")
		table.Text("config").Default("")
		table.JSON("content").Default("[]")
	})
}
