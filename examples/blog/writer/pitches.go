package writer

import (
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/theme"

	"app/models"
)

// PitchResource is a team's post ideas. Pitches have a team_id column, so
// the panel scopes them to the team in the URL and sets the team of new
// ones: nothing here mentions teams.
type PitchResource struct{}

func (PitchResource) Configure(c *resource.Config) {
	c.Navigation = resource.Nav{Icon: icon.Star}
	c.RecordTitle = "title"
}

var pitchStatuses = []form.Option{
	{Value: string(models.PitchNew), Label: "New"},
	{Value: string(models.PitchAccepted), Label: "Accepted"},
	{Value: string(models.PitchDeclined), Label: "Declined"},
}

func (PitchResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		// Unique within the team: two teams may pitch the same title.
		form.TextInput("title").Required().MaxLength(255).Unique(),
		form.Select("status").Options(pitchStatuses...).Default(string(models.PitchNew)).Required(),
		form.Textarea("notes").Rows(5).ColumnSpanFull(),
	)
}

func (PitchResource) Table(t *table.Table[models.Pitch]) *table.Table[models.Pitch] {
	return t.
		Columns(
			t.Text("title").Searchable().Sortable(),
			t.Badge("status").Color(func(p models.Pitch) theme.Color {
				switch p.Status {
				case models.PitchAccepted:
					return theme.Success
				case models.PitchDeclined:
					return theme.Danger
				}
				return theme.Gray
			}),
			t.DateTime("created_at").Sortable(),
		).
		Filters(t.SelectFilter("status").Options(pitchStatuses...)).
		RecordActions(t.EditAction(), t.DeleteAction()).
		BulkActions(t.DeleteBulkAction()).
		DefaultSort("-created_at")
}

// Can lets a team's writers do anything with its pitches: the panel has
// already checked the user belongs to the team.
func (PitchResource) Can(resource.Context, resource.Ability, *models.Pitch) error { return nil }
