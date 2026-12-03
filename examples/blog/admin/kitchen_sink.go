package admin

import (
	"fmt"
	"time"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/theme"

	"app/models"
)

// KitchenSinkResource shows every v1 form field and layout in one form: a
// wizard whose steps hold sections, grids, fieldsets, tabs and groups.
type KitchenSinkResource struct{}

func (KitchenSinkResource) Configure(c *resource.Config) {
	c.Navigation = resource.Nav{Group: "Examples", Icon: icon.Settings, Sort: 10}
	c.RecordTitle = "name"
}

var cities = map[string][]form.Option{
	"no": {{Value: "oslo", Label: "Oslo"}, {Value: "bergen", Label: "Bergen"}},
	"ro": {{Value: "bucharest", Label: "Bucharest"}, {Value: "cluj", Label: "Cluj-Napoca"}},
	"pt": {{Value: "lisbon", Label: "Lisbon"}, {Value: "porto", Label: "Porto"}},
}

func (KitchenSinkResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Wizard(
			layout.Step("Basics").Description("Text inputs").Icon(icon.Pencil).Schema(
				layout.Section("Identity").Description("Text inputs with types, prefixes and masks.").Aside().Schema(
					form.TextInput("name").Required().MaxLength(120).Autofocus().
						Live(form.Debounce(400*time.Millisecond)),
					layout.Grid(2).Schema(
						form.TextInput("email").Email().Required().PrefixIcon(icon.Mail).Unique(),
						form.TextInput("website").URL().PrefixIcon(icon.Globe).Placeholder("https://example.com"),
						form.TextInput("phone").Tel().Mask("(000) 000-0000").Placeholder("(555) 123-4567"),
						form.TextInput("passphrase").Password().Revealable().MinLength(8).Confirmed().
							HelperText("A demo field: it is stored as typed."),
						form.TextInput("passphrase_confirmation").Password().Dehydrated(false).Label("Confirm passphrase"),
					),
				),
				layout.Section("Pricing").Columns(3).Schema(
					form.TextInput("price").Numeric().MinValue(0).Step(0.01).Prefix("$"),
					form.TextInput("quantity").Integer().MinValue(0).MaxValue(1000).Suffix("pcs"),
					form.Text("summary").ContentUsing(func(c schema.Context) (string, error) {
						return fmt.Sprintf("%s × %.0f = $%.2f", c.State.String("name"), c.State.Float("quantity"), c.State.Float("price")*c.State.Float("quantity")), nil
					}).DependsOn("name", "price", "quantity"),
					form.Textarea("description").Autosize().MaxLength(2000).ColumnSpanFull(),
				),
			),
			layout.Step("Choices").Description("Options and toggles").Icon(icon.Check).Schema(
				layout.Tabs(
					layout.Tab("Pick one").Columns(2).Schema(
						form.Select("category").Options(
							form.Option{Value: "tools", Label: "Tools"},
							form.Option{Value: "garden", Label: "Garden"},
							form.Option{Value: "kitchen", Label: "Kitchen"},
						).Required(),
						form.Radio("priority").Options(
							form.Option{Value: "low", Label: "Low", Description: "Whenever there is time."},
							form.Option{Value: "normal", Label: "Normal", Description: "This week."},
							form.Option{Value: "high", Label: "High", Description: "Today."},
						).Default("normal").Required(),
						form.Select("country").Options(
							form.Option{Value: "no", Label: "Norway"},
							form.Option{Value: "ro", Label: "Romania"},
							form.Option{Value: "pt", Label: "Portugal"},
						),
						// Computed on the server for the chosen country.
						form.Select("city").DependsOn("country").
							OptionsFrom(func(c schema.Context) ([]form.Option, error) {
								return cities[c.State.String("country")], nil
							}).
							VisibleWhen(form.Field("country").Filled()),
						form.ToggleButtons("size").Grouped().Options(
							form.Option{Value: "s", Label: "Small"},
							form.Option{Value: "m", Label: "Medium"},
							form.Option{Value: "l", Label: "Large"},
						),
					),
					layout.Tab("Pick many").Schema(
						form.CheckboxList("features").Columns(2).Searchable().BulkToggleable().Options(
							form.Option{Value: "wifi", Label: "Wi-Fi"},
							form.Option{Value: "parking", Label: "Parking"},
							form.Option{Value: "pool", Label: "Pool", Description: "Open in summer."},
							form.Option{Value: "gym", Label: "Gym"},
						),
						form.ToggleButtons("channels").Multiple().Options(
							form.Option{Value: "email", Label: "Email", Icon: icon.Mail, Color: theme.Info},
							form.Option{Value: "phone", Label: "Phone", Icon: icon.Phone, Color: theme.Success},
							form.Option{Value: "post", Label: "Post", Icon: icon.MapPin, Color: theme.Warning},
						),
						form.TagsInput("tags").Suggestions("new", "sale", "popular").Placeholder("Add a tag"),
					),
					layout.Tab("Flags").Schema(
						form.Toggle("active").Default(true),
						form.Checkbox("newsletter").HelperText("Send the monthly newsletter."),
						layout.Group(
							form.ColorPicker("color").Format(form.Hex),
						).VisibleWhen(form.Field("active").Truthy()),
					),
				),
			),
			layout.Step("Schedule").Description("Dates and times").Icon(icon.Calendar).Schema(
				layout.Fieldset("When").Columns(2).Schema(
					form.DateTimePicker("starts_at"),
					form.DateTimePicker("ends_at").After("starts_at").
						RequiredWhen(form.Field("starts_at").Filled()),
					form.DatePicker("launch_date"),
					form.TimePicker("opening_time"),
				),
			),
			layout.Step("Details").Description("Lists and custom fields").Icon(icon.Settings).Schema(
				layout.Section("Variants").Collapsible().Schema(
					form.Repeater("variants").Grid(2).Collapsible().Cloneable().ItemLabel("label").MaxItems(5).AddLabel("Add variant").Schema(
						form.TextInput("sku").Required().Label("SKU"),
						form.TextInput("label").Required(),
						form.Select("kind").Options(
							form.Option{Value: "regular", Label: "Regular"},
							form.Option{Value: "sale", Label: "On sale"},
						).Default("regular").Required(),
						form.TextInput("price").Numeric().MinValue(0).Prefix("$"),
						form.TextInput("discount").Numeric().MinValue(0).MaxValue(100).Suffix("%").
							VisibleWhen(form.Field("kind").Eq("sale")).
							RequiredWhen(form.Field("kind").Eq("sale")),
					),
					form.Repeater("aliases").Simple(form.TextInput("alias").Required()).AddLabel("Add alias"),
				),
				layout.Section("Extras").Columns(2).Schema(
					form.KeyValue("metadata").KeyLabel("Property").ValueLabel("Value").ColumnSpanFull(),
					// Starts at 0 stars, so the rule also checks a rating the
					// user never touched.
					form.Custom("app.rating", "rating").Props(map[string]any{"max": 5}).
						Default(0).Rules(atLeastOne{}),
					form.Hidden("reference").Default("kitchen-sink"),
				),
			),
		),
	)
}

func (KitchenSinkResource) Table(t *table.Table[models.KitchenSink]) *table.Table[models.KitchenSink] {
	return t.
		Columns(
			t.Text("name").Sortable(),
			t.Text("category").Sortable(),
			t.Text("rating").Sortable(),
		).
		DefaultSort("-created_at").
		RecordActions(t.EditAction(), t.DeleteAction())
}
