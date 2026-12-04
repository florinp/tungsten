# Infolists

An infolist shows one record, read-only. A resource with an `Infolist` method gets a view page at `/{panel}/{slug}/{key}`, and its View action opens it. On a simple resource, the View action shows the infolist in a modal.

```go
func (PostResource) Infolist(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Section("Post").Columns(2).Schema(
			entry.Text("title").ColumnSpanFull(),
			entry.Text("slug").Copyable().FormatUsing(func(_ schema.Context, v any) string { return "/posts/" + v.(string) }),
			entry.Badge("status").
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
```

Infolists use the same layouts as forms: sections, grids, tabs, fieldsets and groups.

## Entries

| Constructor | Notable methods |
|---|---|
| `entry.Text(name)` | `FormatUsing`, `Color`, `ColorUsing`, `Icon`, `IconUsing`, `Limit`, `LimitList`, `Bulleted`, `Date`, `DateTime`, `Time`, `DateTimeFormat`, `Since`, `Numeric(decimals)`, `Money("USD")` |
| `entry.Badge(name)` | A text entry drawn as a badge. |
| `entry.TextOf[T](name, fn)` | Text computed from the record: `entry.TextOf("headline", func(k models.KitchenSink) string { return k.Name })`. |
| `entry.Boolean(name)` | A check or cross. |
| `entry.Icon(name)` | `Icons`, `Colors`, `IconUsing`, `ColorUsing`, `Size` |
| `entry.Image(name)` | `Disk`, `Circular`, `Stacked`, `Height`, `Limit`, `AltUsing` |
| `entry.Color(name)` | A colour swatch. |
| `entry.KeyValue(name)` | `KeyLabel`, `ValueLabel` |
| `entry.Repeatable(name)` | `Schema`, `Grid`, `Contained`: one block per item of a list. |
| `entry.Custom(key, name)` | A React entry of your own ([Custom components](./custom-components.md)). |

Every entry has `Label`, `HiddenLabel`, `InlineLabel`, `Placeholder` (shown for an empty value, "—" by default), `HelperText`, `Tooltip`, `URL(fn)`, `OpenURLInNewTab`, `Copyable` and `StateFrom(fn)`, which computes the value:

```go
entry.Image("avatar").StateFrom(func(c schema.Context) (any, error) {
	k, _ := schema.RecordOf[models.KitchenSink](c)
	return avatar(*k), nil
}).Circular().Height(64)
```

A list value, such as a `belongs_to_many` relationship's names, renders as a list.

## Relations and names

An entry name may follow relationships: `author.name`, `tags.name`, `comments.*.body`. The relations an infolist names are loaded for it. `<relation>_count` loads a count. A name that is neither a field nor a relationship of the model is a startup error. A dotted name that reaches a JSON field reads a key inside it, such as `metadata.material`.

## Conditions

Infolists render once on the server. `VisibleWhen` and the other conditions are settled against the record there, and a hidden entry is left out of the page. The page sends each entry's formatted value, not the record, so fields the infolist does not show stay off the page.

## Actions and relation managers

`layout.Actions(...)` places actions in an infolist; they run on the page's record. A view page shows the resource's [relation managers](./resources.md#relation-managers) read-only, and the resource's [header and footer widgets](./widgets.md#resource-page-widgets).

## Markdown and HTML

`entry.Text("body").Markdown()` renders Markdown (with GitHub's tables, strikethrough, task lists and autolinks) to HTML on the server and sanitizes it; raw HTML in the source is dropped. `entry.Text("notes").HTML()` shows HTML from a [rich editor](./forms.md#editors), sanitized the same way. Without either, a text entry shows the value as stored.
