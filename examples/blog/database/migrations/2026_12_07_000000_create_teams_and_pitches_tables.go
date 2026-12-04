package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTeamsAndPitchesTables(ctx context.Context) error {
	err := schema.Create(ctx, "teams", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Timestamps()
	})
	if err == nil {
		err = schema.Create(ctx, "team_user", func(table *schema.Blueprint) {
			table.ForeignID("team_id")
			table.ForeignID("user_id")
			table.Primary("team_id", "user_id")
		})
	}
	if err == nil {
		err = schema.Create(ctx, "pitches", func(table *schema.Blueprint) {
			table.ID()
			table.ForeignID("team_id").Index()
			table.String("title")
			table.Text("notes").Default("")
			table.String("status").Default("new")
			table.Timestamps()
		})
	}

	return err
}
