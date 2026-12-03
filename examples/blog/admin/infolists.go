package admin

import (
	"strconv"

	"github.com/florinp/tungsten/entry"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/theme"

	"app/models"
)

// Infolist shows a post on its view page. The body is shown as plain text:
// markdown rendering comes with the markdown editor (S14).
func (PostResource) Infolist(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Section("Post").Columns(2).Schema(
			entry.Text("title").Label(lang.Key("posts.fields.title")).ColumnSpanFull(),
			entry.Text("slug").Copyable().FormatUsing(func(_ schema.Context, v any) string { return "/posts/" + v.(string) }),
			entry.Badge("status").
				FormatUsing(func(_ schema.Context, v any) string { return statusLabel(models.PostStatus(v.(string))) }).
				ColorUsing(func(_ schema.Context, v any) theme.Color {
					if v == string(models.PostPublished) {
						return theme.Success
					}
					return theme.Gray
				}),
			entry.Text("author.name").Label("Author").Icon(icon.User).Placeholder("No author"),
			entry.Badge("tags.name").Label("Tags").Color(theme.Info).Placeholder("No tags"),
			entry.Text("published_at").Label("Published").Since().
				VisibleWhen(form.Field("status").Eq(string(models.PostPublished))),
			entry.Boolean("featured"),
			entry.Text("comments_count").Label("Comments"),
			entry.Image("cover").Disk("public").Height(200).Placeholder("No cover").ColumnSpanFull(),
			entry.Text("body").ColumnSpanFull(),
		),
		layout.Section("Comments").Collapsible().Schema(
			entry.Repeatable("comments").HiddenLabel().Grid(2).Placeholder("No comments yet").Schema(
				entry.Text("author").InlineLabel(),
				entry.Boolean("approved").InlineLabel(),
				entry.Text("body").HiddenLabel().ColumnSpanFull(),
			),
		),
	)
}

// Infolist shows a category in the View modal.
func (CategoryResource) Infolist(s *schema.Schema) *schema.Schema {
	return s.Components(
		entry.Text("name"),
		entry.Text("slug").Copyable(),
		entry.Text("description").Placeholder("No description"),
	)
}

// Infolist shows every v1 entry type on the kitchen sink's view page.
func (KitchenSinkResource) Infolist(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Tabs(
			layout.Tab("Basics").Columns(2).Schema(
				entry.Image("avatar").StateFrom(func(c schema.Context) (any, error) {
					k, _ := schema.RecordOf[models.KitchenSink](c)
					return avatar(*k), nil
				}).Circular().Height(64),
				entry.TextOf("headline", func(k models.KitchenSink) string { return k.Name + " (" + k.Category + ")" }),
				entry.Text("email").Icon(icon.Mail).Copyable().
					URL(func(c schema.Context) string { return "mailto:" + c.State.String("email") }),
				entry.Text("website").OpenURLInNewTab().
					URL(func(c schema.Context) string { return c.State.String("website") }),
				entry.Badge("category").ColorUsing(func(_ schema.Context, v any) theme.Color {
					switch v {
					case "tools":
						return theme.Info
					case "garden":
						return theme.Success
					}
					return theme.Warning
				}),
				entry.Icon("priority").Size("lg").
					Icons(map[string]icon.Icon{"low": icon.ArrowDown, "normal": icon.ArrowRight, "high": icon.Flame}).
					Colors(map[string]theme.Color{"low": theme.Gray, "normal": theme.Info, "high": theme.Danger}).
					Tooltip("The priority, as an icon"),
				entry.Boolean("active"),
				entry.Boolean("newsletter").InlineLabel(),
				entry.Color("color").Copyable(),
				entry.Text("price").Money("USD"),
				entry.Text("quantity").Numeric(0).HelperText("Pieces in stock."),
				entry.Text("description").Limit(80).ColumnSpanFull(),
			),
			layout.Tab("Lists").Columns(2).Schema(
				entry.Text("tags").Bulleted().Placeholder("No tags"),
				entry.Badge("features").Color(theme.Success),
				entry.Text("aliases").LimitList(2),
				entry.KeyValue("metadata").KeyLabel("Property").ColumnSpanFull(),
				entry.Repeatable("variants").Grid(2).ColumnSpanFull().Schema(
					entry.Text("label").Label("Variant"),
					entry.Text("sku").Label("SKU").Copyable(),
					entry.Text("price").Money("USD"),
					entry.Text("discount").FormatUsing(func(_ schema.Context, v any) string {
						f, _ := v.(float64)
						return strconv.FormatFloat(f, 'f', -1, 64) + "%"
					}).VisibleWhen(form.Field("kind").Eq("sale")),
				),
			),
			layout.Tab("Schedule").Columns(2).Schema(
				entry.Text("starts_at").DateTime(),
				entry.Text("ends_at").DateTime().Placeholder("Open-ended"),
				entry.Text("launch_date").Date(),
				entry.Text("opening_time").Label("Opens at"),
				entry.Text("created_at").Label("Created").Since(),
			),
			layout.Tab("Custom").Schema(
				// Drawn by the app's own component, registered in
				// resources/js/tungsten.tsx.
				entry.Custom("app.rating-entry", "rating").Props(map[string]any{"max": 5}),
				entry.Text("reference").Copyable(),
			),
		),
	)
}
