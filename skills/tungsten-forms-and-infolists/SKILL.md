---
name: tungsten-forms-and-infolists
description: Builds Tungsten resource forms, modal forms and infolists in Go: fields, layouts, conditions, validation, live fields, relationship selects, repeaters, builders, file uploads, editors and view-page entries. Use when writing or changing a Form, Infolist, action Schema or custom page form.
---

# Tungsten Forms & Infolists

Read `<docs>/forms.md` and `<docs>/infolists.md` (locate via `.agents/skills/writing-tungsten-panels/scripts/docs-path.sh`) for every field, entry and layout method.

## Core Rules & Footguns

- A field's name is a state path matching the model's JSON field name (`published_at`, not `PublishedAt`). A name that is neither a model field nor a relationship is a startup error; mark helper fields `Dehydrated(false)` (validated, never saved), or use `form.Text` for read-only text.
- Declare rules on the field: `Required`, `MaxLength`, `Email`, `Unique`, `After("starts_at")`, select options. Add Laravel for Go rules with `Rules(...)` and reword one with `ValidationMessage("regex", "...")`. Don't re-validate the same input by hand in a callback.
- `Unique()` ignores the record being edited and, in a tenant panel, checks within the tenant.
- Static `Options` accept only their own values. `OptionsFrom` is computed again on submit, so it validates too.
- A hidden or disabled field is neither validated nor saved. A field `VisibleUsing` hides is also left off the page, and its stored value is never sent to the browser or overwritten.
- Prefer client conditions (`VisibleWhen(form.Field("status").Eq("published"))`) over live fields: they cost no request. Use `VisibleUsing(fn)` only when the decision needs server data, such as the user's role.
- Keep live fields cheap: `Live(form.OnBlur())` or `Live(form.Debounce(400*time.Millisecond))` rather than `Live()` on a text input.
- Read the record in a callback with `rec, ok := schema.RecordOf[T](c)`; `ok` is false on create. Branch on `c.Operation` (`schema.Create`, `schema.Edit`, `schema.View`).
- Money and exact decimals are `numeric.Decimal` on the model with `form.TextInput(x).Numeric()`, never `float64`.

## Layout

Group fields with `layout.Section`, `layout.Grid`, `layout.Tabs`, `layout.Fieldset`, `layout.Group` or `layout.Wizard`. Set columns on the container (`Columns(2)`) and spans on the components (`ColumnSpanFull()`). Wizards validate each step on the server before the next opens.

```go
func (PostResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Section("Post").Columns(2).Schema(
			form.TextInput("title").Required().MaxLength(255).
				Live(form.OnBlur()).
				AfterStateUpdated(func(c schema.Context, set schema.Setter) error {
					if c.Operation == schema.Create {
						set.Value("slug", str.Slug(c.State.String("title")))
					}
					return nil
				}),
			form.TextInput("slug").Required().MaxLength(255).Unique().
				Regex(`^[a-z0-9]+(?:-[a-z0-9]+)*$`).
				ValidationMessage("regex", "The slug may only hold lowercase letters, digits and dashes."),
			form.Select("status").Options(postStatuses...).Default("draft").Required(),
			form.DateTimePicker("published_at").
				VisibleWhen(form.Field("status").Eq("published")).
				RequiredWhen(form.Field("status").Eq("published")),
			form.Select("author_id").Label("Author").Relationship("author", "name").Searchable(),
			form.Select("tags").Relationship("tags", "name").Multiple().Searchable(),
			form.Textarea("body").Rows(8).ColumnSpanFull(),
		),
	)
}
```

## Relationships

- `Relationship(name, titleField)` on a select or checkbox list. A single select sets a `belongs_to` foreign key (name the field after the key, `author_id`); `Multiple()` syncs a `belongs_to_many` pivot (name it after the relationship, `tags`).
- `RelationshipQuery` narrows the choices and the accepted keys together. Use it rather than filtering options by hand.
- A `has_many` relationship is edited with `form.Repeater(name).RelationshipOf[Child](name)` inside the form, or a relation manager under it (`resources.md#relation-managers`). Pick a relation manager when the children are many or have their own actions.

## Repeaters, Builders, Uploads, Editors

- `form.Repeater(name).Schema(...)` saves a JSON column (`db.JSON[[]T]`); `Simple(field)` stores plain values. Conditions inside an item read the item's own fields.
- `form.Builder(name).Blocks(form.Block("heading").Schema(...))` saves a JSON list of `{"type", "data"}`.
- `form.FileUpload(name).Image().Directory("covers")` stages each file as it is picked and moves it on save. With `Multiple()` the column is `db.JSON[[]string]`. A file upload can't sit inside a repeater item or builder block.
- `RichEditor`, `MarkdownEditor`, `CodeEditor` and `Builder` are opt-in: `laravel tungsten:install --with rich-editor,markdown-editor,code-editor,builder`. Show their values with `entry.Text(x).HTML()` or `.Markdown()`, which sanitize on the server.

## Custom Fields

When no field fits, use `form.Custom("app.rating", "rating")`: a real field with validation, conditions and `Live`, drawn by a React component registered in `resources/js/tungsten.tsx` (`tungsten-frontend` skill).

## Infolists

An `Infolist` method gives the resource a view page. Entries mirror columns and use the same layouts as forms:

```go
func (PostResource) Infolist(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Section("Post").Columns(2).Schema(
			entry.Text("title").ColumnSpanFull(),
			entry.Badge("status").ColorUsing(func(_ schema.Context, v any) theme.Color {
				if v == string(models.PostPublished) {
					return theme.Success
				}
				return theme.Gray
			}),
			entry.Text("author.name").Label("Author").Placeholder("No author"),
			entry.Badge("tags.name").Label("Tags"),
			entry.Text("comments_count").Label("Comments"),
			entry.Text("body").Markdown().ColumnSpanFull(),
		),
	)
}
```

- Names follow relationships (`author.name`, `comments.*.body`) and load them; `<relation>_count` loads a count.
- The page sends each entry's formatted value, not the record, so fields the infolist doesn't show stay private. Use `StateFrom(fn)` or `entry.TextOf[T](name, fn)` for computed values rather than adding fields to the model.
- Conditions are settled on the server once; a hidden entry is left out.

## Modal and Page Forms

Action `Schema(...)` and custom page `Form(...)` take the same components. The validated state arrives as `c.Data` (actions) or `state` (page `Save`). A page form may not use live fields, file uploads, actions or server-searched selects. Return a `*web.InputError` from a page's `Save` to put errors on fields.
