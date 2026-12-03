# Subsystem: Schemas

A **schema** is the single component model behind forms, infolists, custom page content, action modals, filter forms and wizard steps, as in Filament v4/v5 (research/filament.md §5). It is an ordered tree of `schema.Component` values: fields (`form.*`), entries (`entry.*`), layouts (`layout.*`) and custom components. It addresses one state map by dotted paths. This document covers the container, the shared component behaviour, layout components, state paths, the state lifecycle and conditions. The fields are in `forms.md` and the entries in `infolists.md`.

**Status**

| Feature | Status | Reason |
|---|---|---|
| `schema.Schema`, `schema.Component`, state paths | v1 | Foundation |
| Layouts: Section, Grid, Fieldset, Tabs, Group, Wizard | v1 | 00 |
| `layout.Actions` (a row of actions inside a schema) | v1 | Schema-component actions are v1 (`actions.md`) |
| Columns, spans, breakpoints | v1 | |
| Browser conditions (`...When`) and server conditions (`...Using`, `VisibleOn`) | v1 | ADR-002 |
| `Live`, `DependsOn`, `AfterStateUpdated` | v1 | ADR-002 |
| Layout `Relationship()` (has-one and belongs-to, saved into one related record) | v1 (M6) | A common need; the save phase already exists for relationship fields |
| Collapsible sections; collapse and tab state remembered on the client | v1 | Client-only |
| Tab and collapse state persisted in the URL | later | 00 |
| Lazy schema sections (`Lazy()`) | later | Deferred props make it possible; no v1 need |
| `Flex`, `Callout`, `EmptyState`, `FusedGroup` layouts | later | Visual variants |
| `$livewire` / `getLivewire()` access | dropped | No server-held component (ADR-002) |
| `hiddenJs` / `visibleJs` JS-expression strings | dropped | Replaced by `cond.Condition` (ADR-002) |
| Raw `Html` / `View` components | dropped | Replaced by `custom` nodes with a registered React component |

## Responsibilities

- Hold the component tree and serialize it to `[]wire.Node` with stable IDs (ADR-001).
- Define state paths: field name plus container path, with `*` for repeated items. Layouts add no segment.
- Run the state lifecycle on the server: fill → (eval) → validate → dehydrate → save relationships.
- Evaluate server-side conditions (`VisibleUsing`, `VisibleOn`, `DisabledUsing`) at render and eval time. Evaluate `cond.Condition` with `cond.Eval` on submit.
- Provide `schema.Context`, `schema.State`, `schema.Setter` and `schema.RecordOf[T]` to callbacks (ADR-005).
- Rebuild the same schema for `/-/eval`, `/-/actions/*` and submit, given the signed page reference.

**Not responsible for:** individual field semantics (`forms.md`), entry formatting (`infolists.md`), or how state reaches the database (ADR-006, `resources-and-pages.md`).

## Go API sketch

```go
package schema

type Schema struct { /* components, columns, operation, record, statePath */ }

func New() *Schema
func (s *Schema) Components(cs ...Component) *Schema
func (s *Schema) Columns(n int) *Schema                      // default 1; responsive: ColumnsAt(Breakpoints{SM: 1, MD: 2, XL: 3})
func (s *Schema) ColumnsAt(b Breakpoints) *Schema
func (s *Schema) Disabled() *Schema                          // every field read-only (view operation)
func (s *Schema) InlineLabels() *Schema

// Component is implemented by every field, entry, layout and custom component.
type Component interface {
	Key() string                                              // stable id segment (name for fields; derived for layouts)
	toWire(b *buildContext) (wire.Node, bool)                 // unexported: false when hidden server-side
}

// ComponentBase[S] is embedded by every component; S is the concrete pointer type (ADR-005).
type ComponentBase[S any] struct { /* self S, key, span, conditions, ... */ }

func (b *ComponentBase[S]) Key(k string) S
func (b *ComponentBase[S]) ColumnSpan(n int) S
func (b *ComponentBase[S]) ColumnSpanAt(bp Breakpoints) S
func (b *ComponentBase[S]) ColumnSpanFull() S
func (b *ComponentBase[S]) ColumnStart(n int) S
func (b *ComponentBase[S]) VisibleWhen(c cond.Condition) S          // browser (ADR-002)
func (b *ComponentBase[S]) HiddenWhen(c cond.Condition) S
func (b *ComponentBase[S]) VisibleOn(ops ...Operation) S             // browser: compiles to cond "operation"
func (b *ComponentBase[S]) HiddenOn(ops ...Operation) S
func (b *ComponentBase[S]) VisibleUsing(fn func(c Context) bool) S   // server, at render and eval
func (b *ComponentBase[S]) DependsOn(paths ...string) S              // re-evaluated by /-/eval when these change
func (b *ComponentBase[S]) ExtraClass(classes string) S              // appended to the wrapper className

type Operation string
const (
	Create Operation = "create"
	Edit   Operation = "edit"
	View   Operation = "view"
)

type Context struct {
	context.Context
	Operation Operation          // or an action chain such as "edit/preview" inside action modals
	State     State
	Record    any                // *T on edit and view, nil on create; use RecordOf
	Panel     string
	Resource  string             // slug, empty outside resources
}

func (c Context) User() any                                   // the panel's *U; typed via auth.User[U](c)
func RecordOf[T any](c Context) (*T, bool)

type State map[string]any                                     // JSON-shaped
func (s State) String(path string) string
func (s State) Int(path string) int64
func (s State) Float(path string) float64
func (s State) Bool(path string) bool
func (s State) Time(path string) (time.Time, bool)
func (s State) Strings(path string) []string
func (s State) Path(path string) any
func (s State) Set(path string, v any)                          // used by hooks that mutate state before saving
func Decode[T any](s State, path string) (T, error)

type Setter interface {
	Value(path string, v any)
	Clear(path string)
}
```

### Layouts

```go
package layout

func Section(heading string) *SectionLayout          // heading "" renders a plain card
func (l *SectionLayout) Description(s string) *SectionLayout
func (l *SectionLayout) Icon(i icon.Name) *SectionLayout
func (l *SectionLayout) Aside() *SectionLayout        // heading column beside the content
func (l *SectionLayout) Collapsible() *SectionLayout
func (l *SectionLayout) Collapsed() *SectionLayout
func (l *SectionLayout) Compact() *SectionLayout
func (l *SectionLayout) HeaderActions(as ...action.Any) *SectionLayout
func (l *SectionLayout) Columns(n int) *SectionLayout
func (l *SectionLayout) Schema(cs ...schema.Component) *SectionLayout
func (l *SectionLayout) Relationship(name string) *SectionLayout   // has_one / belongs_to (M6)

func Grid(columns int) *GridLayout                    // GridAt(schema.Breakpoints{...})
func Fieldset(legend string) *FieldsetLayout
func Group(cs ...schema.Component) *GroupLayout       // unstyled; for shared conditions or Relationship
func Tabs(tabs ...*TabLayout) *TabsLayout              // .Vertical(), .Contained(false)
func Tab(label string) *TabLayout                     // .Icon(), .Badge(text), .Schema(...)
func Wizard(steps ...*StepLayout) *WizardLayout        // .Skippable(), .StartOn(n), .SubmitLabel(s)
func Step(label string) *StepLayout                   // .Description(), .Icon(), .Schema(...)
func Actions(as ...action.Any) *ActionsLayout         // .Alignment(layout.End), .FullWidth()
func Custom(component string) *CustomLayout           // registry key; .Props(any), .Schema(children...)
```

**Usage** (from the `00-vision-and-scope.md` example):

```go
s.Components(
	layout.Tabs(
		layout.Tab("Content").Schema(
			form.TextInput("title").Required(),
			form.Textarea("body").ColumnSpanFull(),
		),
		layout.Tab("SEO").Icon(icon.Search).Schema(
			layout.Group(
				form.TextInput("meta_title"),
				form.Textarea("meta_description"),
			).Relationship("seo"),                 // has_one: fields are state "seo.meta_title"
		),
	),
	layout.Section("Publishing").Aside().Columns(2).Schema(
		form.Select("status").Options(statuses...).Live(),
		form.DateTimePicker("published_at").VisibleWhen(form.Field("status").Eq("published")),
	),
)
```

A layout with `Relationship(name)` **does** add a path segment (`seo.`). That is the only exception to "layouts are transparent", and it matches Filament (research/filament.md §5, "Singular relationship on a layout").

## Wire / TypeScript

Node types (ADR-001): `layout.section`, `layout.grid`, `layout.fieldset`, `layout.group`, `layout.tabs` (children are `layout.tab`), `layout.wizard` (children are `layout.step`), `layout.actions`, and `custom`.

```ts
export interface GridSpec { default?: number; sm?: number; md?: number; lg?: number; xl?: number; '2xl'?: number }
export interface ComponentLayout { span?: GridSpec | 'full'; start?: GridSpec; className?: string }

export interface SectionProps extends ComponentLayout {
    heading?: string; description?: string; icon?: IconName;
    aside: boolean; collapsible: boolean; collapsed: boolean; compact: boolean;
    columns: GridSpec;                  // children grid
    // header actions travel in node.slots.headerActions
}
export interface GridProps extends ComponentLayout { columns: GridSpec }
export interface FieldsetProps extends ComponentLayout { legend: string; columns: GridSpec }
export interface TabsProps extends ComponentLayout { vertical: boolean; contained: boolean; defaultTab?: string }
export interface TabProps { label: string; icon?: IconName; badge?: string; columns: GridSpec }
export interface WizardProps extends ComponentLayout { skippable: boolean; startOn: number; submitLabel: string }
export interface StepProps { label: string; description?: string; icon?: IconName; columns: GridSpec }
export interface ActionsProps extends ComponentLayout { alignment: 'start' | 'center' | 'end' | 'between'; fullWidth: boolean }
```

**React contract.** Every layout component receives `{ node: WireNode<P>; children: ReactNode }`. The renderer has already resolved children through `<NodeRenderer>`. Core hooks:

- `useVisible(node)`, which evaluates `node.visible` against form state with `useWatch` (ADR-002/004)
- `useOperation()`
- `gridClass(spec)`, which maps a `GridSpec` to static Tailwind classes such as `md:grid-cols-2`. The full class list is written in the registry file so Tailwind's scanner sees it.

The wizard uses `useWizard(node)` from core. It tracks the current step, and calls `/-/actions/validate-step` for action wizards or a page-level step validation for page wizards (ADR-007) before advancing. Hidden components render nothing, and their fields unregister from React Hook Form with `shouldUnregister` semantics, so hidden values are not submitted (the server drops them anyway; ADR-008).

## shadcn components

| Layout | shadcn |
|---|---|
| Section | `card` (`Card`, `CardHeader`, `CardTitle`, `CardDescription`, `CardContent`), `collapsible` for collapsible sections |
| Grid | plain CSS grid utilities |
| Fieldset | `field` (`FieldSet`, `FieldLegend`, `FieldGroup`) |
| Tabs | `tabs` |
| Wizard | **gap**: shadcn has no stepper. A framework-built `stepper.tsx` (shadcn-style, `cva` variants) made from `button`, `separator` and `badge` |
| Actions | `button`, `button-group` |
| Group | none (a `div`) |

## Server behaviour: state lifecycle

Mirrors Filament's lifecycle (research/filament.md, "Lifecycles worth copying" 1):

1. **Build.** The definition function (`Form`, `Infolist`, an action's `Schema`) runs per request with a `schema.Context`. Builders are fresh per call (ADR-005).
2. **Fill.**
   1. Start from defaults (`Default(v)`, or `DefaultUsing(fn)`) on create, or from the record's JSON on edit (ADR-006 §3).
   2. Apply per-field `FormatStateUsing`.
   3. Load relationship fields and layout relationships.
   4. Set every missing path to `null`, so React Hook Form has a complete `defaultValues`.
3. **Render.** Walk the tree:
   1. evaluate `VisibleUsing` and `DisabledUsing`, omitting nodes hidden on the server;
   2. compile the `...When` conditions into `wire.Node.Visible`, `.Disabled` and `.Required`;
   3. resolve labels for the locale (ADR-012);
   4. compute the stable IDs (`form.title`, `form.items.name`).
4. **Eval** (`/-/eval`, ADR-002): verify the signature → rebuild with the posted state → `AfterStateUpdated` for the changed path → re-render the nodes whose `DependsOn` intersects the changed or written paths → return `{set, patch, errors}`.
5. **Submit.**
   1. Rebuild with the posted state.
   2. Walk the tree with `cond.Eval` and the server conditions to find the active fields.
   3. Validate only those (ADR-008).
   4. Run `BeforeStateDehydrated`.
   5. Run `DehydrateStateUsing`.
   6. Drop `Dehydrated(false)` keys, the output of `Saved(false)` fields, and hidden paths.
6. **Save relationships** after the owner is persisted (`resources-and-pages.md`). Fields and layouts with `Relationship` run their savers in tree order, inside the page transaction.

**Path resolution in conditions:** a relative path resolves within the nearest repeater or builder item, and `/x` resolves from the root (ADR-002). The server resolves `items.*.name` against the concrete index while it walks repeater items.

## Dependencies

- **Subsystems:** `forms.md`, `infolists.md`, `actions.md` (modal schemas, `layout.Actions`), `resources-and-pages.md`, `theming-and-i18n.md`.
- **ADRs:** 001, 002, 004, 005, 008.
- **Laravel for Go:** `encoding/json` round-tripping of model fields (https://laravel.com/go/docs/models#defining-fields); `model.Related`/`model.Load` for layout relationships (https://laravel.com/go/docs/model-relationships#loading-into-models-you-already-have).

## Testing

- `tungstentest` visibility assertions (`AssertFieldVisible`, `AssertFieldHidden`) use `cond.Eval`, the twin of the client evaluator (ADR-016).
- `AssertTab("SEO")` and `AssertSection("Publishing")` check that the tree contains a layout node.
- The fixture contract tests in `cond/testdata` are shared with Vitest.
- `wire/testdata/*.golden.json` snapshots each layout's serialization (ADR-001).

## Open questions

1. **Should `layout.Section("")` without a heading render a `Card` or nothing?** Recommended: a `Card` with no header. Use `layout.Group` for no chrome.
2. **Should a page-level wizard (create page) validate each step on the server?** Recommended: yes. Add a page variant of `validate-step` (`POST <panel>.<slug>.validate-step`), reusing the action endpoint's handler, so per-step errors match the final submit.
3. **Can a hidden-on-server (`VisibleUsing` false) field still be saved?** Recommended: no, never. This is the same rule as browser-hidden fields.
4. **Should collapse state persist?** Recommended: client-only in `sessionStorage`, keyed by node ID; URL persistence later.

## Milestone 4 result (2026-12-03)

`layout.Actions(as ...*action.Action)` is built, with `Alignment(layout.Start|Center|End|Between)`. It renders a `layout.actions` node whose children are action nodes with IDs `<layoutId>.<name>`, such as `form.actions.1.retitle`. `FullWidth()` and section header actions are not built yet. An action's `VisibleUsing` sees the record as `c.Record` (nil on create).

## Milestone 7 result (2026-12-03)

- `schema.Context.Static` renders a schema that the browser never edits: infolists on view pages and in View modals. Conditions such as `VisibleWhen` are settled on the server against the record. Hidden components are left out, and no `visible` or `disabled` condition is sent.
- `schema.Itemized` (`ItemsPath()`, `ItemTemplate()`) lets the walker reach the item template of a component that renders one copy per item, such as `entry.Repeatable`. Checks and relation loading use it, as they use a repeater's template.
