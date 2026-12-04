# Subsystem: Infolists

An **infolist** is a read-only schema that displays a record: the resource's view page, `ViewAction` modals, and computed read-only values inside forms. Infolists use the same schema container and layouts as forms (`schemas.md`). Their leaves are **entries** (`entry.*`) instead of fields. An entry's state comes from the record (dot notation reaches loaded relations) or from a typed Go callback, and the server formats it into display values, the same way table cells are formatted (`tables.md`).

**Status**

| Feature | Status | Reason |
|---|---|---|
| Entries: Text, Badge, Icon, Image, Boolean, Color, KeyValue, Repeatable, Custom | v1 | 00 |
| Same layouts as forms (Section, Grid, Tabs, Fieldset, Group) | v1 | One component model (ADR-001) |
| View page; read-only `ViewAction` modal | v1 | `resources-and-pages.md`, `actions.md` |
| Entries in forms for computed values (`StateFrom` + `DependsOn`) | v1 | ADR-002 "What goes where" |
| `Copyable`, `URL`, tooltips, labels inline | v1 | Cheap |
| Fallback: a view page enabled through `Pages` without an infolist shows the form disabled | v1 | Filament behaviour (research/filament.md §9). By default the view page exists only with `WithInfolist` (ADR-011) |
| Inline entry actions (prefix and suffix actions) | later | 00 |
| CodeEntry (syntax highlighting) | later | Needs a highlighter. shadcn has `code-block` (research/shadcn.md §5), to be evaluated after v1 |
| Lazy entry state | later | Deferred props make it possible; no v1 need |
| `ViewEntry` (Blade) | dropped | `entry.Custom(key, name)` |

## Responsibilities

- Entry builders and their serialization (`entry.*` node types).
- Resolve each entry's state from the record: the JSON name path, including loaded relations (`author.name`), or `StateFrom(fn)`.
- Format values on the server (dates in the panel timezone and locale, numbers, money, limits), so the client only renders strings and tokens.
- Declare the relations entries need, so `Find` eager-loads them (ADR-006 §1, "Eager loading").

**Not responsible for:** editing (`forms.md`), or page authorization (`resources-and-pages.md`).

## Go API sketch

Entries are not generic over `T`, because schemas are reused outside resources (ADR-005). A callback that needs the typed record uses `schema.RecordOf[T]`. To keep the common case short, `entry.TextOf[T]` offers a typed callback built on top of it.

```go
package entry

type EntryBase[S any] struct {
	schema.ComponentBase[S]
	/* name, label, ... */
}

func (b *EntryBase[S]) Label(s string) S
func (b *EntryBase[S]) HiddenLabel() S
func (b *EntryBase[S]) InlineLabel() S
func (b *EntryBase[S]) Placeholder(s string) S                // shown when the state is blank; default "—"
func (b *EntryBase[S]) HelperText(s string) S
func (b *EntryBase[S]) Tooltip(s string) S
func (b *EntryBase[S]) URL(fn func(c schema.Context) string) S
func (b *EntryBase[S]) OpenInNewTab() S
func (b *EntryBase[S]) StateFrom(fn func(c schema.Context) (any, error)) S   // computed; may DependsOn(...) in forms
func (b *EntryBase[S]) Copyable() S

func Text(name string) *TextEntry               // .FormatUsing(fn), .Limit(n), .Markdown(), .Money(cur), .Numeric(d),
                                                // .Date(), .DateTime(), .Since(), .List(), .Bulleted(), .Color(c), .Icon(i)
func TextOf[T any](name string, fn func(rec T) string) *TextEntry  // typed formatter via schema.RecordOf[T]
func Badge(name string) *TextEntry              // Text with badge styling; .ColorUsing(func(c schema.Context, v any) theme.Color)
func Icon(name string) *IconEntry               // .Icons(map[string]icon.Name), .Colors(map[string]theme.Color)
func Boolean(name string) *IconEntry            // check / x
func Image(name string) *ImageEntry             // .Disk(d), .Circular(), .Square(), .Height(px), .Stacked(), .Limit(n)
func Color(name string) *ColorEntry
func KeyValue(name string) *KeyValueEntry       // .KeyLabel(s), .ValueLabel(s)
func Repeatable(name string) *RepeatableEntry   // .Schema(entries...), .Grid(n), .Contained(bool); children read item state
func Custom(component, name string) *CustomEntry // .Props(any); React component from defineAdmin
```

**Usage:**

```go
func (PostResource) Infolist(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Section("Post").Columns(2).Schema(
			entry.Text("title"),
			entry.Badge("status").ColorUsing(func(c schema.Context, v any) theme.Color {
				if v == string(models.PostPublished) { return theme.Success }
				return theme.Gray
			}),
			entry.Text("author.name").Label("Author"),
			entry.Text("published_at").DateTime().Placeholder("Not published"),
			entry.Text("body").Markdown().ColumnSpanFull(),
		),
		layout.Section("Comments").Schema(
			entry.Repeatable("comments").Schema(
				entry.Text("author_name").Label("By"),
				entry.Text("body"),
			),
		),
	)
}
```

A computed value inside a form (ADR-002):

```go
entry.Text("total").Label("Total").
	StateFrom(func(c schema.Context) (any, error) {
		return money.Format(c.State.Float("quantity") * c.State.Float("unit_price")), nil
	}).
	DependsOn("quantity", "unit_price")
```

`money.Format` here is the app's own helper.

## Wire / TypeScript

Node types: `entry.text` (badge, date and money variants via props), `entry.icon`, `entry.image`, `entry.color`, `entry.key-value`, `entry.repeatable`, and `custom`.

```ts
export interface EntryBaseProps extends ComponentLayout {
    name: string; label: string; hiddenLabel: boolean; inlineLabel: boolean;
    helperText?: string; tooltip?: string; copyable: boolean; placeholder: string;
}
// The formatted display value travels in the node, not in data.record, because formatting happens on the server.
export interface EntryValue {
    text?: string; html?: string;                 // html only for Markdown(), sanitized on the server
    items?: EntryValue[];                         // List()
    color?: SemanticColor; icon?: IconName; badge?: boolean;
    url?: string; newTab?: boolean;
    image?: { src: string; alt?: string; circular?: boolean }[];
    raw?: string | number | boolean | null;       // for copy-to-clipboard
}
export interface TextEntryProps extends EntryBaseProps { value: EntryValue }
export interface KeyValueEntryProps extends EntryBaseProps { keyLabel: string; valueLabel: string; rows: { key: string; value: string }[] }
export interface RepeatableEntryProps extends EntryBaseProps { grid: number; contained: boolean; items: WireNode[][] }  // one rendered child list per item
```

**Why values live in props.** For a view page, `page.body` already holds each entry's formatted `value`. `data.record` is still sent so custom entries can read raw state. For entries inside a form with `DependsOn`, `/-/eval` returns a `patch` that replaces the node and its `value` (ADR-002).

**React contract.** Each entry component receives `{ node: WireNode<P> }`. Core hooks: `useCopy()` (clipboard plus a toast), `<EntryLayout node>`, which renders the label and value with shadcn `Field` styling in read-only mode, and `useVisible(node)`. Markdown HTML is rendered with `dangerouslySetInnerHTML` only after server-side sanitizing.

## shadcn components

- `field` (`Field`, `FieldLabel`, `FieldDescription`; horizontal for inline labels)
- `badge`
- `avatar` (circular images)
- `tooltip`
- `button` (copy)
- `table` (key-value)
- `card` (repeatable entries, contained)
- `separator`
- `item` (list display)

Typography for Markdown uses shadcn typography styles (a docs page, not a registry item; research/shadcn.md §5). The registry ships a `prose.css` snippet instead.

**Gap:** a Markdown renderer on the server. A Go Markdown library plus an HTML sanitizer are needed (candidates `github.com/yuin/goldmark` and `github.com/microcosm-cc/bluemonday`; both UNVERIFIED for 2026 maintenance). The client stays library-free.

## Server behaviour

1. **Startup:** check entry names against `T`'s field map and relation paths (ADR-006 §2). Collect the relations referenced (`author.name` needs `author`, `comments.*` needs `comments`) into the view page's eager-load list.
2. **Load:** `Source.Find` with `With(...)` of those relations (https://laravel.com/go/docs/model-relationships#eager-loading), through the resource scope. Then `Can(View, rec)` (ADR-010).
3. **State:** `json.Marshal(rec)` gives `data.record`. Relations that were not loaded are omitted via `omitzero` (https://laravel.com/go/docs/models#serializing-models).
4. **Format:** each entry reads its path from that state (or runs `StateFrom`), then formats it:
   - dates use `Timezone` and the locale (ADR-012);
   - numbers use `x/text/number`;
   - Markdown is rendered and sanitized.
5. **Visibility:** `VisibleUsing` on the server, `VisibleWhen` in the browser (ADR-002), as for any component.
6. **Without `WithInfolist`:** the view page renders the form schema with `Disabled()` and the edit-mode fill (`resources-and-pages.md`).

## Dependencies

- **Subsystems:** `schemas.md` (container, layouts), `resources-and-pages.md` (view page, `ViewAction`), `tables.md` (shared formatting helpers: one `format` package serves cells and entries), `theming-and-i18n.md` (colours, locale formatting).
- **ADRs:** 001, 002, 005, 006, 012.
- **Laravel for Go:** `model.Query[T]().With(...)` (src: model/load.go:52), `storage.TemporaryURL` for private images (https://laravel.com/go/docs/filesystem#temporary-urls), and JSON model serialization (https://laravel.com/go/docs/models#serializing-models).

## Testing

`tungstentest.View(slug, key)`:

- `AssertEntry("status", "Published")` compares the formatted text
- `AssertEntryHidden("published_at")`
- `AssertEntryColor("status", theme.Success)`
- `AssertRepeatableCount("comments", 3)`

`ViewAction` modals are covered by `MountAction("view", key).AssertEntry(...)`.

## Open questions

1. **Should entries be generic (`entry.Text[T]`) to type their callbacks?** Recommended: no. Keep schemas non-generic (ADR-005) and offer `TextOf[T]` for the typed case.
2. **Should the view page exist by default when there is no infolist?** Recommended: no. Filament registers it only when the resource defines a View page. Here it exists only with `WithInfolist`, or when `Pages` enables it explicitly (then it falls back to the disabled form).
3. **Markdown on the server or the client?** Recommended: the server, with sanitizing in one place. Client-side rendering would add a dependency and a second sanitizer.

## Milestone 4 note (2026-12-03)

`ViewAction` exists before infolists. It mounts the resource form with every node disabled, in a view-only modal (`action/action.go`, `resource/actions.go` `MountAction`). M7 must replace that form with the resource's infolist when one is defined.

## As built (M7)

- **Package `entry`.** `Text`, `TextOf[T]`, `Badge`, `Icon`, `Boolean`, `Image`, `Color`, `KeyValue`, `Repeatable` and `Custom(key, name)`. All entries share `Label`, `HiddenLabel`, `InlineLabel`, `Placeholder` (default "—"), `HelperText`, `Tooltip`, `URL`, `OpenURLInNewTab`, `Copyable` and `StateFrom`. Text adds `FormatUsing`, `Color`/`ColorUsing`, `Icon`/`IconUsing`, `Limit`, `LimitList`, `Bulleted`, `Date`, `DateTime`, `Time`, `DateTimeFormat`, `Since`, `Numeric(decimals)` and `Money(currency)`. Some names differ from the sketch: `OpenURLInNewTab` (as in tables), and `LimitList(n)` instead of `List()`. A list state renders as items without a flag. `Image().Square()` is not built.
- **Markdown is not rendered yet (S14).** It comes with the markdown editor. Until then `entry.Text("body")` shows the text as typed, and no Go Markdown library is added. (Done in M12; see below.)
- **No `data.record` on view pages.** This is a deviation. Every entry carries its formatted value in its props, and a custom entry gets its raw state as `props.state`. Not sending the record keeps fields the infolist doesn't show (or hides by condition) off the page. `TestTheViewPageShowsTheInfolist` checks this with `AssertRecordStateHidden`. The View modal's mount returns `data: {}` for the same reason.
- **Static rendering.** An infolist renders with `schema.Context.Static`. `VisibleWhen` conditions are settled on the server against the record, and hidden components are left out of the page instead of being sent with a condition. `schema.Itemized` lets the walker reach a repeatable entry's item template, for loading and for checks.
- **Loading.** At startup the infolist's entry names are checked against `T`'s fields and relations (`author.name`, `comments.*.body`, `tags.name`). An unknown name fails with "… has no field or relationship …". The relations found are loaded with `model.Load` (dotted paths for nested ones). A top-level `<relation>_count` entry loads the count with `model.LoadCount`. A name that reaches a field stops the walk, so `metadata.material` reads a JSON key.
- **Dates** are formatted in UTC, as table cells are. The panel timezone (ADR-012) is still open for both.
- **The view page** exists when the definition implements `WithInfolist`, unless the resource is simple or is a relation. There is no `Pages` switch yet, so the disabled-form fallback applies only to `ViewAction`. A resource without an infolist opens its disabled form in a modal. With an infolist, the action links to the view page, or opens the infolist in a modal on a simple resource. A relation manager whose definition has an infolist gets View first among its default row actions.
- **Actions** placed in an infolist with `layout.Actions(...)` run on the view page through the same schema-component action route as form actions (ADR-007).
- **Frontend.** The `entries` registry item (`registry/src/entries/entries.tsx`) has `Infolist`, `EntryFrame` (label, inline label, tooltip, copy button, placeholder) and one renderer per entry type. Copy uses `navigator.clipboard` and the `entries.copied` toast. A custom entry is registered in `defineAdmin({components})` like a custom field, and receives `{node}`. The blog's `app.rating-entry` is an example.
- **Not tested:** entries inside a live form with `DependsOn`. They render, but no test drives an eval patch through them yet.
- **Testing:** `PanelTester.View(slug, key)` returns a `ViewTester` with `Entry`, `AssertEntry`, `AssertEntryVisible`, `AssertEntryHidden`, `AssertEntryColor`, `AssertRepeatableCount` (paths such as `comments.1.body` reach into items), `AssertRecordStateHidden`, `Relation`, `AssertRelationHidden`, `MountAction`, `AssertActionVisible`/`Hidden` and `Widgets`. `ActionTester.AssertEntry` covers View modals.

## As built (M12, first half)

- **S14 resolved.** `entry.Text(name).Markdown()` renders the value with `goldmark` (CommonMark and GitHub's tables, strikethrough, task lists and autolinks; raw HTML dropped) and sanitizes it with `bluemonday`'s UGC policy; `entry.Text(name).HTML()` sanitizes rich editor HTML with the editor's allowlist. Both are in package `richtext`. The entry sends `value.html` and, in `value.text`, the plain text of that HTML. `Limit(n)` shortens the plain text and drops the HTML.
- **Frontend.** `TextEntry` renders `value.html` with `dangerouslySetInnerHTML` inside the `prose` classes from `lib/prose.ts`: Tailwind arbitrary variants, not a `prose.css` snippet or the typography plugin.
- **Testing.** `ViewTester.AssertEntryHTML(path, html)`; `AssertEntry` compares the plain text.
