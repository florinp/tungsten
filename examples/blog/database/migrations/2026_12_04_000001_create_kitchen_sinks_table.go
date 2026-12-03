package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The kitchen sink holds one column per v1 form field, to show every field
// and layout in one resource.
func createKitchenSinksTable(ctx context.Context) error {
	return schema.Create(ctx, "kitchen_sinks", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Default("")
		table.String("website").Default("")
		table.String("phone").Default("")
		table.String("passphrase").Default("")
		table.Float("price").Default(0)
		table.Integer("quantity").Default(0)
		table.Text("description").Default("")
		table.String("category").Default("")
		table.String("country").Default("")
		table.String("city").Default("")
		table.String("priority").Default("normal")
		table.Boolean("newsletter").Default(false)
		table.Boolean("active").Default(true)
		table.JSON("features").Default("[]")
		table.String("size").Default("")
		table.JSON("channels").Default("[]")
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("ends_at").Nullable()
		table.String("launch_date").Default("")
		table.String("opening_time").Default("")
		table.JSON("tags").Default("[]")
		table.JSON("metadata").Default("{}")
		table.String("color").Default("")
		table.String("reference").Default("")
		table.JSON("variants").Default("[]")
		table.JSON("aliases").Default("[]")
		table.Integer("rating").Default(0)
		table.Timestamps()
	})
}
