# Forms

A resource's `Form` method lists the components of its create and edit form. Fields bind to state paths, which match the model's JSON field names. Layouts group fields.

```go
func (PostResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Section("Post").Columns(2).Schema(
			form.TextInput("title").Required().MaxLength(255),
			form.TextInput("slug").Required().MaxLength(255).Unique().Prefix("/posts/"),
			form.Select("status").Options(postStatuses...).Default("draft").Required(),
			form.DateTimePicker("published_at").Label("Published at").
				VisibleWhen(form.Field("status").Eq("published")).
				RequiredWhen(form.Field("status").Eq("published")),
			form.Textarea("body").Rows(8).ColumnSpanFull(),
			form.Toggle("featured").HelperText("Featured posts are shown first on the home page."),
		),
	)
}

var postStatuses = []form.Option{
	{Value: "draft", Label: "Draft"},
	{Value: "published", Label: "Published"},
}
```

A field whose name is not a field of the model is a startup error, unless it is `Dehydrated(false)` or a relationship.

## Fields

| Constructor | Notable methods |
|---|---|
| `form.TextInput(name)` | `Email`, `URL`, `Tel`, `Password`, `Revealable`, `Numeric`, `Integer`, `MinValue`, `MaxValue`, `Step`, `MinLength`, `MaxLength`, `Prefix`, `Suffix`, `PrefixIcon`, `SuffixIcon`, `Mask("(000) 000-0000")`, `Regex`, `Confirmed`, `Autocomplete`, `Placeholder` |
| `form.Textarea(name)` | `Rows`, `Autosize`, `MinLength`, `MaxLength`, `Placeholder` |
| `form.Select(name)` | `Options`, `OptionsFrom`, `Relationship`, `RelationshipQuery`, `OptionsQuery`, `Searchable`, `Preload`, `Multiple`, `Placeholder` |
| `form.Radio(name)` | `Options`, `OptionsFrom`, `Boolean`, `Inline` |
| `form.CheckboxList(name)` | `Options`, `OptionsFrom`, `Relationship`, `Columns`, `Searchable`, `BulkToggleable`, `MinItems`, `MaxItems` |
| `form.ToggleButtons(name)` | `Options`, `OptionsFrom`, `Multiple`, `Grouped` |
| `form.Checkbox(name)` | `Accepted` |
| `form.Toggle(name)` | |
| `form.DateTimePicker(name)`, `form.DatePicker(name)`, `form.TimePicker(name)` | `MinDate`, `MaxDate`, `Seconds`, `Native`, `FirstDayOfWeek`, `After`, `AfterOrEqual`, `Before`, `BeforeOrEqual` |
| `form.ColorPicker(name)` | `Format(form.Hex)` |
| `form.TagsInput(name)` | `Suggestions`, `SplitKeys`, `MaxItems`, `Placeholder` |
| `form.KeyValue(name)` | `KeyLabel`, `ValueLabel`, `KeyPlaceholder`, `ValuePlaceholder`, `AddLabel`, `Addable`, `Deletable`, `EditableKeys` |
| `form.Repeater(name)` | See [Repeaters](#repeaters). |
| `form.FileUpload(name)` | See [File uploads](#file-uploads). |
| `form.RichEditor(name)`, `form.MarkdownEditor(name)`, `form.CodeEditor(name)` | See [Editors](#editors). Opt-in. |
| `form.Builder(name)` | See [Builder](#builder). Opt-in. |
| `form.Hidden(name)` | |
| `form.Text(name)` | Read-only text: `Content`, `ContentUsing(fn)`. Not saved. |
| `form.Custom(key, name)` | A React field of your own ([Custom components](./custom-components.md)). |

Every field has `Label`, `HiddenLabel`, `HelperText`, `Hint`, `Default`, `ReadOnly`, `Autofocus`, `Required`, `RequiredWhen`, `Rules`, `ValidationMessage`, `Unique`, `Dehydrated`, `Live` and `AfterStateUpdated`. The default label is the name in words: `published_at` is "Published at".

`form.Option` has `Value`, `Label`, `Description`, `Icon` and `Color`.

## Layouts

| Constructor | Notable methods |
|---|---|
| `layout.Section(heading)` | `Description`, `Icon`, `Aside`, `Collapsible`, `Collapsed`, `Compact`, `Columns`, `ColumnsAt`, `Schema` |
| `layout.Grid(n)`, `layout.GridAt(schema.Grid{Default: 1, MD: 2})` | `Schema` |
| `layout.Fieldset(legend)` | `Columns`, `Schema` |
| `layout.Group(components...)` | `Columns` |
| `layout.Tabs(layout.Tab(label)...)` | `Vertical`; a tab has `Icon`, `Badge`, `Columns`, `Schema` |
| `layout.Wizard(layout.Step(label)...)` | `Skippable`, `StartOn`, `SubmitLabel`; a step has `Description`, `Icon`, `Columns`, `Schema` |
| `layout.Actions(actions...)` | A row of [actions](./actions.md) inside the form. |
| `layout.Custom(key)` | A React layout of your own. |

Every component has `ColumnSpan`, `ColumnSpanAt`, `ColumnSpanFull` and `ColumnStart`. A wizard validates each step on the server before the next one opens.

## Conditions

Conditions show, hide, disable or require components from other fields' values. They run in the browser as the user types, and again on the server on submit.

```go
form.DateTimePicker("ends_at").After("starts_at").
	RequiredWhen(form.Field("starts_at").Filled())

layout.Group(form.ColorPicker("color")).VisibleWhen(form.Field("active").Truthy())
```

`form.Field(path)` has `Eq`, `Ne`, `In`, `NotIn`, `Gt`, `Gte`, `Lt`, `Lte`, `Filled`, `Blank`, `Truthy`, `Falsy` and `Matches`. Combine them with `And`, `Or` and `Not`. Components take `VisibleWhen`, `HiddenWhen`, `DisabledWhen` and `RequiredWhen` (fields), plus `VisibleOn(schema.Create)`, `HiddenOn`, `DisabledOn` and `Disabled`. `VisibleUsing(fn)`, `HiddenUsing(fn)` and `DisabledUsing(fn)` run a Go function on the server instead. A field that `VisibleUsing` hides, by itself or through a container around it, is left out of the page, and its saved value is not sent to the browser and not overwritten on save.

A hidden or disabled field is neither validated nor saved.

## Validation

Builder methods declare rules: `Required`, `MaxLength`, `Email`, `Unique`, the date comparisons, and the options of a select. Static options only accept their own values; options from `OptionsFrom` are computed again on submit. `Unique` ignores the record being edited.

Add Laravel for Go rules with `Rules`, and replace a rule's message with `ValidationMessage`:

```go
form.TextInput("slug").Required().Unique().
	Regex(`^[a-z0-9]+(?:-[a-z0-9]+)*$`).
	ValidationMessage("regex", "The slug may only hold lowercase letters, digits and dashes.")

form.Custom("app.rating", "rating").Default(0).Rules(atLeastOne{})
```

```go
// atLeastOne requires a number of at least 1, such as a rating of one star.
type atLeastOne struct{}

func (atLeastOne) Validate(_ context.Context, f validation.Field) error {
	if n, ok := f.Value.(float64); ok && n >= 1 {
		return nil
	}

	return f.Fail("The :attribute field needs at least one star.")
}
```

Messages come from the framework's catalogue and follow the request's locale ([Translations](./i18n.md)). `Dehydrated(false)` validates a field but never saves it, such as a password confirmation.

## Live fields

A live field sends its changes to the server, which runs its `AfterStateUpdated` hook and re-renders what depends on it. The slug follows the title, with one request when the title loses focus:

```go
form.TextInput("title").Required().
	Live(form.OnBlur()).
	AfterStateUpdated(func(c schema.Context, set schema.Setter) error {
		if c.Operation == schema.Create {
			set.Value("slug", str.Slug(c.State.String("title")))
		}
		return nil
	}),
```

`Live()` sends every change; `Live(form.OnBlur())` and `Live(form.Debounce(400*time.Millisecond))` send fewer. `set.Value` and `set.Clear` write other fields.

Options and text can follow other fields with `DependsOn`:

```go
form.Select("city").DependsOn("country").
	OptionsFrom(func(c schema.Context) ([]form.Option, error) {
		return cities[c.State.String("country")], nil
	}).
	VisibleWhen(form.Field("country").Filled())
```

`schema.Context` carries the `Operation` (`schema.Create`, `schema.Edit`, `schema.View`), the `State`, the `Record` (read it with `schema.RecordOf[T](c)`) and the repeater item's `Scope`.

## Relationships

```go
form.Select("author_id").Label("Author").Relationship("author", "name").Searchable().
	RelationshipQuery(func(_ context.Context, q *db.Query) *db.Query {
		return q.Where("users.is_admin", "=", true)
	}),
form.Select("tags").Relationship("tags", "name").Multiple().Searchable(),
```

`Relationship(name, titleField)` binds a select or checkbox list to a model relationship. A single select sets a `belongs_to` foreign key. `Multiple()` syncs a `belongs_to_many` pivot table. `Searchable()` searches on the server as the user types. `RelationshipQuery` narrows the choices, and the narrowed query also validates the submitted keys.

## Repeaters

A repeater edits a list of items. Without a relationship it saves to a JSON column:

```go
form.Repeater("variants").Grid(2).Collapsible().Cloneable().ItemLabel("label").MaxItems(5).AddLabel("Add variant").Schema(
	form.TextInput("sku").Required().Label("SKU"),
	form.TextInput("label").Required(),
	form.TextInput("discount").Numeric().
		VisibleWhen(form.Field("kind").Eq("sale")),
),
form.Repeater("aliases").Simple(form.TextInput("alias").Required()).AddLabel("Add alias"),
```

`Simple(field)` stores a list of plain values. Conditions inside an item read the item's own fields. With `RelationshipOf`, the items are the records of a `has_many` relationship:

```go
form.Repeater("comments").RelationshipOf[models.Comment]("comments").OrderColumn("position").
	ItemLabel("author").Collapsible().Grid(2).
	Schema(
		form.TextInput("author").Required().MaxLength(100),
		form.Toggle("approved"),
		form.Textarea("body").Required().ColumnSpanFull(),
	)
```

Other methods: `MinItems`, `Addable`, `Deletable`, `Reorderable`.

## Editors

The rich, markdown and code editors and the builder are opt-in: their UI isn't in a plain install, because the editors bring large libraries. Install the ones you use:

```sh
laravel tungsten:install --with rich-editor,markdown-editor,code-editor,builder
```

Each editor's library loads only on pages that show it. A field whose UI is not installed shows a note with the command, and [`tungsten:doctor`](./commands.md#tungsten-doctor) lists what a panel is missing.

```go
form.RichEditor("notes").MaxLength(2000).Placeholder("Write something…"),
form.MarkdownEditor("body").Rows(12),
form.CodeEditor("config").Language(wire.CodeJSON).Height(120, 320),
```

- **Rich editor** (Tiptap). The value is HTML. The server sanitizes it before saving and before showing a saved value, keeping only what the toolbar can make: paragraphs, headings, bold, italic, underline, strike, code, lists, quotes, code blocks and links. `Toolbar(...)` and `DisableToolbarButtons(...)` choose the buttons (`"bold"`, `"italic"`, `"underline"`, `"strike"`, `"code"`, `"h2"`, `"h3"`, `"bulletList"`, `"orderedList"`, `"blockquote"`, `"codeBlock"`, `"link"`, `"undo"`, `"redo"`, with `form.ToolbarSeparator` between groups). `Required`, `MinLength` and `MaxLength` count the text, not the markup, so an empty paragraph is empty.
- **Markdown editor**. A textarea with a formatting toolbar and a preview tab. The value is the Markdown. Show it with `entry.Text(name).Markdown()` or `t.Text(name).Markdown()`, which render it to sanitized HTML on the server.
- **Code editor** (CodeMirror). `Language` takes `wire.CodeCSS`, `CodeGo`, `CodeHTML`, `CodeJavaScript`, `CodeJSON`, `CodeMarkdown`, `CodePHP`, `CodePython`, `CodeSQL`, `CodeTypeScript`, `CodeXML` or `CodeYAML`; JSON must also parse. Other methods: `Wrap`, `LineNumbers(false)`, `Height(min, max)`.

Show rich editor HTML with `entry.Text(name).HTML()` or `t.Text(name).HTML()`.

## Builder

A builder edits a list of blocks, each kind with its own fields. It saves to a JSON column as a list of `{"type": ..., "data": {...}}`:

```go
form.Builder("content").Collapsible().Cloneable().AddLabel("Add block").Blocks(
	form.Block("heading").Icon(icon.Pencil).ItemLabel("text").Grid(2).Schema(
		form.TextInput("text").Required(),
		form.Select("level").Options(form.Option{Value: "h2", Label: "Heading 2"}, form.Option{Value: "h3", Label: "Heading 3"}).Default("h2"),
	),
	form.Block("paragraph").Schema(form.RichEditor("text").Required()),
	form.Block("callout").MaxItems(1).Schema(form.Textarea("message").Required()),
)
```

```go
type Block struct {
	Type string         `json:"type"`
	Data map[string]any `json:"data"`
}

Content db.JSON[[]Block] `json:"content"`
```

The user adds blocks from a menu and moves, clones, deletes and folds them; `ItemLabel` names a field whose value titles the block. Fields in a block behave as in a repeater item: conditions and live fields read their own block, and errors show at the field (`content.2.data.text`). The server keeps only the fields of known blocks, and refuses an unknown block type or more blocks of a kind than its `MaxItems`. Other methods: `MinItems`, `MaxItems`, `Addable`, `Deletable`, `Reorderable`, `Collapsed`.

## File uploads

```go
form.FileUpload("cover").Image().Directory("covers").MaxSize(2048).Openable().ColumnSpanFull()
```

Each file is uploaded as soon as it is picked, validated and staged on the panel's upload disk, so it survives a failed submit. Saving the form moves it to `Directory` on `Disk` (the `public` disk by default) and saves its path. With `Multiple()` the column holds a list of paths, such as `db.JSON[[]string]`.

Other methods: `Disk`, `MinFiles`, `MaxFiles`, `AcceptedTypes`, `MinSize`, `Reorderable`, `Downloadable`, `PreserveFilenames` and `DeleteReplaced`. `PreserveFilenames` keeps the name the file was uploaded with, cleaned, but its extension always comes from the type detected from the file's contents. A file upload can't sit inside a repeater item or a builder block; the schema check refuses it. Staged files no form saved are deleted after a day by the `tungsten:prune-uploads` task.
