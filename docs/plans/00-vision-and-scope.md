# 00: Vision and scope

## What we are building

**Tungsten** is an admin panel framework for **Laravel for Go**, in the spirit of Filament.

A Go developer describes resources (forms, tables, actions, dashboards) in Go and gets a complete admin UI built from shadcn/ui components, rendered through Inertia + React. The developer owns those components and can restyle them. The developer writes React only when they want something the framework does not offer.

## Goals

1. **A complete CRUD resource in one Go file and no React.** List with search, sort, filters and pagination; create, edit and view pages; a delete action with confirmation. The end-to-end example below is the yardstick.
2. **Idiomatic Go.** Constructors, chained typed builders, interfaces and generics. Registration is explicit and never discovered. Callbacks are typed by the record type. Reflection is limited to the four uses justified in ADR-005.
3. **The UI is shadcn, owned by the developer.** Every visual component is a shadcn-based source file in the host app, installed from our registry. Behaviour that must not fork (protocol, state, conditions) lives in one npm package (ADR-003).
4. **Native to Laravel for Go.** The framework uses Laravel for Go for routing, Inertia, auth, policies, validation, models, queues and testing. It adds only what Laravel for Go lacks (research/laravel-go.md, "Missing for an admin framework"), each piece named in an ADR.
5. **Escape hatches at every level.**
   - A custom React component per field, column, entry or widget, registered by key.
   - A custom Inertia page inside the panel shell.
   - A custom `data.Source[T]`.
   - Edits to the installed UI files.
6. **Secure by construction.**
   - The server re-authorizes and re-validates every request.
   - Hidden fields are never written.
   - Column names are allowlisted.
   - Scoped record loading.
   - Signed page and upload tokens.
7. **Testable in Go.** `tungstentest` exercises pages, forms and actions at handler speed (ADR-016).

## Non-goals

- **A port of Filament's PHP API.** We port concepts and lifecycles, not method names for their own sake. Where Go needs a different shape, we use the Go shape (`01-concept-map.md`).
- **Server-rendered HTML,** html/template views, Alpine or Livewire-style components (fixed decision 2).
- **A prebuilt, unstyleable admin bundle** (rejected in ADR-003).
- **A second auth guard or user model** for admins. Laravel for Go has one session guard (ADR-010).
- **A CMS, page builder or form builder for end users.** The Builder field is a developer-defined block editor, not an end-user tool.
- **Supporting non-React frontends** (Vue, Svelte).
- **Supporting Inertia v1 or v2, Tailwind v3, or shadcn's pre-v4 CLI.**

## Assumed environment

| Piece | Version | Source |
|---|---|---|
| Go | 1.27+ | Laravel for Go `go.mod` (src) |
| Laravel for Go | v0.1.x (`go.laravel.com`) | research/laravel-go.md |
| Inertia client | `@inertiajs/react` 3.x (3.11 for live props) | research/inertia-client.md §1 |
| React / TypeScript | 19 / 5.x (the starter's versions) | laravel/go:package.json |
| Tailwind | v4 | laravel/go:resources/css/app.css |
| shadcn CLI | 4.24 (pinned per release) | research/shadcn.md §4 |
| shadcn base | Base UI (default), Radix or React Aria | research/shadcn.md §1 |

## End-to-end example: a `Post` resource

This example is used again in `03-architecture.md` (lifecycles) and `90-roadmap.md` (Milestone 1 acceptance).

### 1. The model (ordinary Laravel for Go; nothing admin-specific)

```go
// models/post.go
package models

type PostStatus string

const (
	PostDraft     PostStatus = "draft"
	PostPublished PostStatus = "published"
)

type Post struct {
	ID          int64      `json:"id"`
	AuthorID    int64      `json:"author_id"`
	Author      *User      `json:"author,omitzero" model:"belongs_to"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Body        string     `json:"body"`
	Status      PostStatus `json:"status"`
	Featured    bool       `json:"featured"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
```

The model conventions (an `ID` field, snake_case columns, `model:"belongs_to"`, and `omitzero` for relations that are not loaded) come from https://laravel.com/go/docs/models and https://laravel.com/go/docs/model-relationships#declaring-relationships.

### 2. The resource (the only admin-specific Go the developer writes)

```go
// admin/posts.go
package admin

import (
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/icon"

	"go.laravel.com/auth"
	"go.laravel.com/str"
	"app/models"
	"app/policies"
)

type PostResource struct{}

func (PostResource) Configure(c *resource.Config) {
	c.Navigation = resource.Nav{Group: "Content", Icon: icon.FileText, Sort: 1}
	c.RecordTitle = "title"
}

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
			form.TextInput("slug").Required().Unique(),
			form.Textarea("body").Rows(8).ColumnSpanFull(),
		),
		layout.Section("Publishing").Columns(2).Schema(
			form.Select("status").Options(
				form.Option{Value: "draft", Label: "Draft"},
				form.Option{Value: "published", Label: "Published"},
			).Default("draft").Required(),
			form.Toggle("featured"),
			form.DateTimePicker("published_at").
				VisibleWhen(form.Field("status").Eq("published")).
				RequiredWhen(form.Field("status").Eq("published")),
			form.Select("author_id").Label("Author").Relationship("author", "name").Searchable().Required(),
		),
	)
}

func (PostResource) Table(t *table.Table[models.Post]) *table.Table[models.Post] {
	return t.
		Columns(
			t.Text("title").Searchable().Sortable().
				Description(func(p models.Post) string { return p.Slug }),
			t.Text("author.name").Label("Author").Searchable(),
			t.Badge("status").Color(func(p models.Post) theme.Color {
				if p.Status == models.PostPublished {
					return theme.Success
				}
				return theme.Gray
			}),
			t.Boolean("featured"),
			t.DateTime("published_at").Sortable().Since(),
		).
		DefaultSort("-published_at").
		Filters(
			t.SelectFilter("status").Options(
				form.Option{Value: "draft", Label: "Draft"},
				form.Option{Value: "published", Label: "Published"},
			),
			t.TernaryFilter("featured"),
		).
		RecordActions(t.EditAction(), t.DeleteAction()).
		BulkActions(t.DeleteBulkAction())
}

// Optional: authorization with the app's existing policies (ADR-010).
func (PostResource) Can(c resource.Context, a resource.Ability, p *models.Post) error {
	switch a {
	case resource.Update, resource.Delete:
		return auth.Authorize(c, policies.UpdatePost(p))
	default:
		return nil
	}
}
```

### 3. Registration (explicit, in the app's bootstrap)

```go
// bootstrap/app.go (excerpt)
Packages: []laravel.Package{
	tungsten.New(
		panel.New[models.User]("admin").
			Path("/admin").
			Brand("Acme").
			Access(func(c context.Context, u *models.User) error {
				if !u.IsAdmin { return auth.Deny("") }
				return nil
			}).
			Theme(theme.Theme{Primary: palette.Indigo}).
			Resources(
				resource.New[models.Post](appadmin.PostResource{}),
			),
	),
},
```

Packages are listed in `laravel.Options.Packages` (https://laravel.com/go/docs/packages#listing-the-package).

### 4. Install the frontend (once per app)

```sh
go get github.com/florinp/tungsten
laravel tungsten:install          # shadcn init (if needed) + registry + @tungsten-admin/core + files (ADR-003)
laravel dev                    # Go server + Vite
```

### 5. What the developer gets

| URL | What renders |
|---|---|
| `/admin/login` | Login page (email, password, remember) using shadcn `Card`, `Field`, `Input` and `Button`. |
| `/admin` | Dashboard in the shadcn `Sidebar` layout, with "Content › Posts" in the navigation. |
| `/admin/posts` | Table with search, sorting on title and published date, two filters, pagination, row actions (Edit; Delete with an `AlertDialog` confirmation), checkbox selection and bulk delete. |
| `/admin/posts/create` | Two-section form. "Published at" appears only when the status is "Published", evaluated in the browser with no request. Typing a title and leaving the field fills the slug through one `/-/eval` call. A searchable author select queries `/-/options`. |
| `/admin/posts/{id}/edit` | The same form, filled. Save shows a "Saved" toast (Sonner), and validation errors appear under each field. |

**React written by the developer: none.** Files the developer owns and may edit: the installed `resources/js/components/tungsten/**`, `resources/js/tungsten.tsx`, and their own `components/ui/**`.

## v1 boundary

Status values: **v1** ships in 1.0. **Later** is designed and scheduled after 1.0. **Dropped** is not planned, and the reason is given.

| Scope area | Status | In v1 | After v1 | Dropped | Reason | Subsystem doc |
|---|---|---|---|---|---|---|
| Panels | v1 | Several panels per app, path, brand, colours, access gate, middleware, render hooks | Domain-based panels (designed; trivial once tenancy ships) | Per-panel auth guard | Laravel for Go has one guard (ADR-010) | `subsystems/panels.md` |
| Navigation | v1 | Groups, sort, icons, badges (deferred prop), breadcrumbs, user menu, collapsible sidebar | Clusters, top navigation layout, global search (cmdk) | none | Clusters and top navigation are layout variants that matter less than breadth of fields | `subsystems/navigation.md` |
| Resources and pages | v1 | List, create, edit, view pages; record title; lifecycle hooks; custom pages; relation managers; simple (modal-only) resources | Record sub-navigation, replicate, soft-delete support | none | Soft deletes are not in the ORM (ADR-006) | `subsystems/resources-and-pages.md` |
| Schemas | v1 | Section, Grid, Fieldset, Tabs, Group, Wizard; conditions; columns and spans | Persisted tab and collapse state in the URL | `$livewire` access | No server component state (ADR-002) | `subsystems/schemas.md` |
| Forms | v1 | TextInput (+ mask), Textarea, Select (static, relationship, searchable, multiple), Checkbox, Toggle, Radio, CheckboxList, ToggleButtons, DateTimePicker/DatePicker/TimePicker, TagsInput, KeyValue, ColorPicker, FileUpload (staged), Repeater (simple + relationship), Hidden, Placeholder/Text, Custom | RichEditor (Tiptap), MarkdownEditor, CodeEditor, Builder, Slider, image editor, direct-to-S3 upload | `hiddenJs`/`afterStateUpdatedJs` JS-expression strings | Replaced by `cond.Condition` (ADR-002) and custom components | `subsystems/forms.md` |
| Tables | v1 | Text, Badge, Icon, Image, Boolean, Color, DateTime columns; select, ternary, date-range, custom filters; search (global + per column); sort; pagination (length-aware and simple); list tabs and scopes (`?tab=`); row, header and bulk actions; empty state; column toggle; polling | Summaries, grouping, reorder (drag), inline-editable columns, column resizing, query builder filter, infinite scroll | none | Ordered by demand in Filament apps (research/filament.md §7) | `subsystems/tables.md` |
| Actions | v1 | Page, header, row, bulk and schema-component actions; confirmation; modal forms; slide-overs; nested stack; built-ins (create, edit, view, delete, bulk delete, attach/detach, associate/dissociate) | Wizard modals in actions, import and export (queued), replicate, chained `Replace` | none | Import and export need database notifications (ADR-014) | `subsystems/actions.md` |
| Infolists | v1 | Text, Badge, Icon, Image, Boolean, Color, KeyValue, RepeatableEntry, Custom entries; same layouts as forms | Inline entry actions | none | none | `subsystems/infolists.md` |
| Widgets | v1 | Stats overview, chart (Recharts via shadcn `chart`), table widget, custom widget; dashboard grid; deferred loading; polling | Dashboard filters, per-user widget layout | none | Dashboard filters reuse schemas and come cheaply after v1 | `subsystems/widgets.md` |
| Notifications | v1 (flash) | Flash toasts (Sonner) from Go: success, warning, danger, info, with actions | Database notifications plus the bell (ADR-014); broadcast live updates | none | Needs a channel and table Laravel for Go lacks | `subsystems/notifications.md` |
| Auth + MFA | v1 (auth) | Login, logout, password reset, profile, throttling, access gate, resource authorization | MFA (TOTP + email + recovery), registration, email verification | Separate admin guard | ADR-010 | `subsystems/auth-and-mfa.md` |
| Multi-tenancy | Later | none | Route-parameter and domain tenancy, scoped sources, tenant switcher, tenant-aware URLs | Global-scope tenancy | Laravel for Go has no global scopes (ADR-010) | `subsystems/tenancy.md` |
| Plugins | v1 | `plugin.Plugin`, panel registrar, plugin registry items, render hooks | A plugin catalogue site | Runtime-discovered plugins | Explicit registration (fixed decision 6) | `subsystems/plugins-and-extensibility.md` |
| Theming + i18n | v1 | `theme.Theme`, dark mode, semantic colours, fonts; translation catalogue with English, locale switcher | More shipped locales (community), per-panel CSS builds | none | ADR-009, ADR-012 | `subsystems/theming-and-i18n.md` |
| Console generators | v1 | `tungsten:install`, `tungsten:upgrade`, `tungsten:doctor`, `make:tungsten-resource` (from model), `make:tungsten-page`, `make:tungsten-widget`, `make:tungsten-panel`, `make:tungsten-user` | `make:tungsten-relation-manager`, `make:tungsten-field` (custom component scaffold, Go + TSX), `make:tungsten-plugin` | none | none | `subsystems/console-generators.md` |
| Testing helpers | v1 | `tungstentest`: list, form, action and visibility assertions | Widget and notification assertions | none | none | `subsystems/testing-helpers.md` |

### What v1 explicitly does not include, and why

- **Rich text, markdown and code editors.** They need heavy third-party editors (Tiptap, CodeMirror) and a content-sanitizing story on the Go side. They are opt-in registry items after v1.
- **Import and export.** Designed in ADR-007. They need queued batches plus database notifications (ADR-014), both after v1.
- **Tenancy and MFA.** Designed in ADR-010 so that v1 does not block them. They are complete subsystems with security weight and deserve their own milestones.
- **Soft deletes.** The ORM has none, and inventing them inside an admin package would surprise developers.
