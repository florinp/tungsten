# Subsystem: widgets and dashboards

Widgets are the blocks of a dashboard: stat cards, charts, small tables and custom React blocks. They appear on the panel dashboard, on extra dashboard pages, and as header or footer widgets on resource pages. A widget is a server-side Go value that renders to a `wire.Node` of type `widget.*`. Its data is loaded separately through a deferred Inertia prop (`data.widgets.<id>`), so the first paint never waits for slow queries.

**Status:**

| Feature | Status | Reason |
|---|---|---|
| Stats overview (stat cards with description, icon, colour, sparkline) | v1 | The most used widget in Filament dashboards (research/filament.md §10) |
| Chart widget (line, bar, area, pie, radar, radial) | v1 | shadcn `chart` (Recharts) covers these types (research/shadcn.md §5) |
| Table widget (a `table.Table[T]` inside a widget) | v1 | Reuses `subsystems/tables.md` with no new protocol |
| Custom widget (React component by key) | v1 | The escape hatch (ADR-003) |
| Dashboard grid (columns, spans, sort), several dashboards | v1 | Needed for any real dashboard |
| Deferred loading and polling per widget | v1 | Inertia `Defer` and `usePoll` exist (https://laravel.com/go/docs/inertia#deferred-props; research/inertia-client.md §4.6) |
| Resource widgets (header and footer on list, edit and view pages, with the record) | v1 | Cheap once widgets exist |
| Widgets that follow the current table filters (`ExposesTableToWidgets`) | v1 | Uses the table's `data.Query`, which is already in the URL (ADR-006) |
| Dashboard filters (a filter schema whose values widgets read) | later | Reuses schemas; scheduled after v1 (`00-vision-and-scope.md`) |
| Per-user widget layout (drag, hide) | later | Needs per-user storage |
| Chart types bubble, scatter, polar area | later, **gap** | No shadcn chart example. Recharts supports scatter; polar area would need custom drawing |
| Live push updates (`.Live(event)`) | later | Needs Reverb (https://laravel.com/go/docs/inertia#live-props) |
| Filament's default widgets `AccountWidget` and `FilamentInfoWidget` | dropped (`AccountWidget` ships as an optional `widget.Account()`) | The info widget is branding |

## Responsibilities

- Define the widget types and their Go builders.
- Compute widget data on the server, per request and per user, with authorization (`CanView`).
- Deliver data through `data.widgets.<id>`. Each widget belongs to a deferred group, either its own or a shared `widgets` group.
- Lay out widgets in a responsive grid (`Columns`, `ColumnSpan`, `Sort`).
- Refresh by polling (`Poll(d)`) or by an explicit reload after an action.
- Give resource widgets the current record and the current table query.

**Not responsible for:**

- Chart maths or aggregation helpers. Developers query with `model.Query[T]` or `db.Table`; a `trend` helper is an open question.
- Storing dashboard state.
- Real-time transport. That belongs to `subsystems/notifications.md` and live props (later).

## Go API sketch

```go
package widget

// Widget is anything placed on a dashboard or a resource page.
type Widget interface {
	schema.Component             // has an ID, renders to a wire.Node of type "widget.*"
	widgetData(c Context) (any, error)
}

// Context is what widget callbacks receive (ADR-005: one context struct per context).
type Context struct {
	context.Context                 // the request; model.Query, auth.User, etc. work directly
	Panel    panel.Any
	Record   any                    // set on record pages (edit, view); use RecordOf[T]
	Table    *data.Query            // set when the page exposes its table to widgets
	Filters  schema.State           // dashboard filter values (later)
}

func RecordOf[T any](c Context) (*T, bool)

// Stats overview.
func Stats(id string) *StatsWidget
func (w *StatsWidget) Stats(fn func(c Context) ([]Stat, error)) *StatsWidget
func (w *StatsWidget) Columns(n int) *StatsWidget            // cards per row, default 3

type Stat struct {
	Label           string
	Value           string               // already formatted on the server (ADR-012 number formatting)
	Description     string
	DescriptionIcon icon.Name
	Color           theme.Color          // semantic: theme.Success, theme.Danger, ...
	Chart           []float64            // optional sparkline
	URL             string               // makes the card a link
}

// Chart.
func Chart(id string) *ChartWidget
func (w *ChartWidget) Type(t ChartType) *ChartWidget         // Line, Bar, Area, Pie, Radar, Radial
func (w *ChartWidget) Data(fn func(c Context) (ChartData, error)) *ChartWidget
func (w *ChartWidget) Filter(opts ...form.Option) *ChartWidget // simple select filter, value in c.Filters.String("filter")
func (w *ChartWidget) MaxHeight(px int) *ChartWidget

type ChartData struct {
	Labels   []string
	Datasets []Dataset
}
type Dataset struct {
	Key   string        // series key; becomes the Recharts dataKey and the --chart-N colour slot
	Label string
	Data  []float64
	Color theme.Color   // optional; default cycles --chart-1..5
}

// Table widget: T is inferred from the callback argument.
func Table[T any](id string, def func(t *table.Table[T]) *table.Table[T]) *TableWidget[T]

// Custom React widget registered by key in resources/js/tungsten.tsx (ADR-003).
func Custom(component string) *CustomWidget
func (w *CustomWidget) Data(fn func(c Context) (any, error)) *CustomWidget

// Shared builder methods (from ComponentBase[S], ADR-005):
//   Heading, Description, ColumnSpan(n | widget.Full), Sort(n), Poll(d),
//   Lazy(bool) (default true: deferred), CanView(func(c Context) bool)
```

Dashboards are pages registered on the panel:

```go
panel.New[models.User]("admin").
	Dashboard(page.Dashboard().Columns(2).Widgets(
		widget.Stats("overview").Poll(30*time.Second).Stats(func(c widget.Context) ([]widget.Stat, error) {
			n, err := model.Query[models.Post]().Where("status", "=", "published").Count(c)
			if err != nil {
				return nil, err
			}
			return []widget.Stat{{Label: "Published posts", Value: number.Format(n), Color: theme.Success}}, nil
		}),
		widget.Chart("posts_per_month").Type(widget.Bar).ColumnSpan(widget.Full).Data(postsPerMonth),
		widget.Table("latest_posts", func(t *table.Table[models.Post]) *table.Table[models.Post] {
			return t.Columns(t.Text("title"), t.DateTime("created_at").Since()).
				Query(func(q *model.Builder[models.Post]) *model.Builder[models.Post] { return q.Latest("created_at").Limit(5) }).
				Paginated(false)
		}),
	)).
	Pages(page.Dashboard().Slug("sales").Title("Sales").Widgets(...)) // more dashboards
```

Resource widgets use an optional interface on the definition (ADR-005):

```go
type WithWidgets interface {
	HeaderWidgets(op schema.Operation) []widget.Widget // list, edit, view
	FooterWidgets(op schema.Operation) []widget.Widget
}
```

A list page whose table opts in with `t.ExposeToWidgets()` passes its current `data.Query` to header widgets as `c.Table`. A stats widget then calls `resource.QueryFor[T](c)`, which returns the resource's scoped builder with the table's search and filters applied (ADR-006). The stats therefore follow the filters, as Filament's `InteractsWithPageTable` does.

Notes:

- `model.Query[T]().Where(...).Count(ctx) (int, error)` is documented under aggregates (https://laravel.com/go/docs/models#aggregates; src: model/query.go:625).
- `number.Format[N Number](n N, decimals ...int) string` exists (src: number/number.go:40); its docs page was not checked.
- `Latest(column)` and `Limit(n)` are builder methods (src: model/query.go:428, 438).
- `ColumnSpan(widget.Full)` uses a sentinel constant, not a string.

## Wire and TypeScript

The node goes into `page.body` (dashboard) or into the `header` and `footer` slots of a resource page. Its data goes into `data.widgets.<id>`.

```ts
// generated in wire.gen.ts (ADR-001)
interface WidgetBaseProps {
  heading?: string;
  description?: string;
  columnSpan: number | 'full';
  pollMs?: number;            // drives usePoll for this widget's data prop
  lazy: boolean;              // true: data arrives through a deferred group
  deferGroup: string;         // "widgets" or "widget:<id>"
}

interface StatsWidgetProps extends WidgetBaseProps { columns: number }
interface StatData {
  label: string; value: string; description?: string; descriptionIcon?: string;
  color?: SemanticColor; chart?: number[]; url?: string;
}

interface ChartWidgetProps extends WidgetBaseProps {
  chartType: 'line' | 'bar' | 'area' | 'pie' | 'radar' | 'radial';
  maxHeight?: number;
  filter?: { options: Option[]; default: string };
}
interface ChartData { labels: string[]; datasets: { key: string; label: string; data: number[]; color?: SemanticColor }[] }

interface TableWidgetProps extends WidgetBaseProps { table: TableNode } // same node as a resource table

interface CustomWidgetProps extends WidgetBaseProps { config: unknown }

type WidgetNodeType = 'widget.stats' | 'widget.chart' | 'widget.table' | 'custom';
```

**Component contract** (registry components in `resources/js/components/tungsten/widgets/`):

```ts
export interface WidgetProps<P, D> {
  node: WireNode<P>;
  data: D | undefined;      // undefined while the deferred group loads
  reloading: boolean;
  reload(): void;           // router.reload({ only: [`data.widgets.${node.id}`] })
}
```

**Hooks in `@tungsten-admin/core`:**

- `useWidgetData<D>(node)` reads `usePage().props.data.widgets[node.id]`. It wraps `<Deferred>` semantics: `reloading` comes from the `reloading` slot (research/inertia-client.md §4.2). When `pollMs` is set it starts `usePoll(pollMs, { only: [...] }, { background: 'pause' })` (research/inertia-client.md §4.6).
- `useWidgetFilter(node)` holds a chart filter value. It is kept in the URL query `widgets[<id>][filter]`, and changing it calls `router.reload({ only: ['data.widgets.<id>'], data: {...} })`.

## shadcn components

| Widget | shadcn | Extra library | Gap |
|---|---|---|---|
| Grid wrapper | none; Tailwind grid classes | none | none |
| Stats card | `card`, `badge`, `skeleton`; sparkline via `chart` | `recharts` (via `chart`) | none |
| Chart | `card`, `chart` (`ChartContainer`, `ChartTooltip`, `ChartLegend`), `select` for the filter, `skeleton` | `recharts@3.8.0` (research/shadcn.md §5) | Bubble, scatter and polar area have no shadcn recipe |
| Table widget | the table component set from `subsystems/tables.md` (`table`, `pagination`, …) inside `card` | none | none |
| Empty and error states | `empty`, `alert` | none | none |
| Custom | whatever the developer uses | none | none |

The chart component and shadcn `chart` (Recharts) are part of `@tungsten/panel` (ADR-003), because the stats sparkline needs them too.

## Server lifecycle

1. **Page build.** The page's widget list is built per request, so definitions can read the user. Each widget's `CanView(c)` runs, and hidden widgets are dropped from both the node list and the data props.
2. **Node.** Each visible widget becomes a `wire.Node`. Its data is not computed here.
3. **Props.** For each widget the handler adds `data.widgets.<id>` as `inertia.Defer(fn, group)` when `Lazy` (the default), or as a plain prop when `Lazy(false)`. The `fn` has the documented prop-function shape `func(ctx context.Context) (T, error)` and runs after the handler returns (https://laravel.com/go/docs/inertia#deferred-props).
4. **Deferred load.** The client fetches each group with a partial reload (research/inertia-client.md §4.2). A widget whose function returns an error is reported (`Errors.Report`). With `.Rescue()`, the client shows that widget's error state instead of failing the whole group (https://laravel.com/go/docs/inertia#deferred-props).
5. **Polling.** `usePoll` issues `router.reload({ only: ['data.widgets.<id>'] })`, and only that prop function runs.
6. **After actions.** Actions on the same page reload `data` (ADR-007), which includes `data.widgets`.
7. **Table widgets** follow ADR-006. Their query string is namespaced (`widgets[latest_posts][page]=2`), so two tables on one dashboard do not collide.

## Dependencies

- **Subsystems:** `tables.md` (table widget), `panels.md` (dashboard registration and grid), `resources-and-pages.md` (header and footer slots), `theming-and-i18n.md` (semantic colours, number formatting), `plugins-and-extensibility.md` (custom widgets).
- **Laravel for Go:**
  - Inertia `Defer`, `.Rescue`, partial reloads (https://laravel.com/go/docs/inertia#deferred-props)
  - live props, later (https://laravel.com/go/docs/inertia#live-props)
  - `model.Query[T]` aggregates (https://laravel.com/go/docs/models#retrieving-models)
  - `db.Table` for raw grouping queries (https://laravel.com/go/docs/queries)

## Testing (tungstentest)

```go
admin.Dashboard().
	AssertWidgetVisible("overview").
	AssertWidgetHidden("revenue").                             // CanView false for this user
	LoadWidgets().                                             // LoadDeferredGroups under the hood
	AssertStat("overview", "Published posts", "3").
	AssertChartSeries("posts_per_month", "posts", []float64{1, 0, 2})

admin.List("posts").Filter("status", "draft").
	LoadWidgets().AssertStat("post_stats", "Total", "2")       // stats follow table filters
```

These are built on `LoadDeferredGroups` and `Prop[T]` (https://laravel.com/go/docs/inertia#testing-partial-reloads).

## Open questions

1. **A trend helper** (Filament points to `laravel-trend`): should we ship `widget.Trend[T](q).PerMonth("created_at").Count()`? **Recommended:** later. It needs date-bucket SQL per dialect, and v1 developers can write a `db.Table` query.
2. ~~Should charts be part of the default `@tungsten/panel` item?~~ **Resolved:** yes (ADR-003).
3. **One deferred group per widget or one shared group?** **Recommended:** one group per widget (`widget:<id>`), so a slow widget does not delay the others. It costs more requests on dashboards with many widgets, but Inertia runs the groups in parallel.
4. **Polling default.** Filament polls stats every 5 s. **Recommended:** no polling unless `Poll(d)` is set, to avoid surprise database load.

## As built (M7)

- **API.** `widget.Stats(id)`, `widget.Chart(id)`, `widget.Table[T](id, def)` with `.Query(func(c, q) q)`, and `widget.Custom(id, key)` with `.Props` and `.Data`. They share `Heading`, `Description`, `ColumnSpan(n | widget.Full)`, `Sort`, `Poll`, `Lazy` and `CanView`. `Custom` takes an id as well as the component key, so two custom widgets of one kind can sit on one page. IDs match `^[a-z0-9_]+$` and are unique per page, which a startup check enforces.
- **Chart types** (S4): line, bar, area, pie, doughnut, radar and scatter. Scatter series use `Dataset.Points` (`{X, Y}`). The others use `Data` along `Labels`. A series colour defaults to `--chart-1..5`.
- **Dashboards.** `panel.Dashboard(widgets...)` and `panel.DashboardColumns(n)` (default 2). There is one dashboard per panel for now. Extra dashboard pages, chart filters (`Filter`) and dashboard filters are later.
- **Wire.** Widgets render as a `widgets` node whose children are `widget.stats`, `widget.chart`, `widget.table` or `custom` nodes. Their props are `{widgetId, heading, description, pollMs, lazy}` plus the type's own props. There is no `deferGroup` prop, because the group is always `widget:<id>` (open question 3 taken). Data goes to `data.widgets.<id>` as `inertia.Defer(fn, "widget:<id>").Rescue()`. A widget with `Lazy(false)` uses a plain prop function instead. A widget whose function fails shows an error alert (`widgets.error`); the other widgets still load.
- **Polling** happens only with `Poll(d)` (open question 4 taken). `useWidget(node)` in `@tungsten-admin/core` runs `usePoll(pollMs, {only: ['data.widgets.<id>']})`, so only that widget's function runs.
- **Table widgets** are a deviation from step 7. Their data is at `data.tables.<id>`, and their query keys use the prefix `<id>_` (`latest_posts_page=2`), like relation managers, not `widgets[<id>][page]`. They take no actions (startup check). `Poll` sets the table's own poll.
- **Resource widgets.** The definition implements `WithWidgets` with `HeaderWidgets(page resource.PageKind)` and `FooterWidgets(page resource.PageKind)`, for `ListPage`, `EditPage` and `ViewPage`. This is a deviation: the sketch took a `schema.Operation`, which a list page doesn't have. Widgets on record pages get the record (`widget.RecordOf[T]`). Their IDs must not clash with relation manager names. `ExposeToWidgets` and `c.Table` are later.
- **Registry items.** The widgets, Recharts and the shadcn `chart` item are in a `widgets` item, and infolists are in an `entries` item. The `admin` item depends on both, so a default install still gets charts (open question 2 holds), and the lazy import keeps Recharts out of pages without charts.
- **Trend helper:** later (S6).
- **Recharts is lazy (R12).** `widgets.tsx` imports `chart-view.tsx` (every chart type and the sparkline) with `React.lazy`, inside `Suspense` with a skeleton fallback. Measured in the blog's production build: page chunk 595.8 kB / 186.8 kB gzipped, chart chunk 430.8 kB / 120.4 kB gzipped, loaded on demand. With an eager import, the page chunk was 1,027.9 kB / 307.4 kB gzipped.
- **Verified parts (U26, U27).** The shadcn `chart` item (base-nova and radix-nova, fetched from ui.shadcn.com) depends on `recharts@3.8.0` (MIT). It exports `ChartContainer` (`config`, `className`, `initialDimension`; `aspect-video` by default), `ChartTooltip`, `ChartTooltipContent` (`hideLabel`, `indicator`, `nameKey`), `ChartLegend`, `ChartLegendContent`, `ChartStyle` and the type `ChartConfig`. Base-nova's item lists `card` as a registry dependency; radix-nova's lists none. The Recharts parts used are `LineChart`/`Line`, `BarChart`/`Bar`, `AreaChart`/`Area`, `PieChart`/`Pie` (`innerRadius` for doughnut), `RadarChart`/`Radar`/`PolarGrid`/`PolarAngleAxis`, `ScatterChart`/`Scatter`, `XAxis`, `YAxis` and `CartesianGrid`. Polar area and bubble are not built.
- **Testing.** `PanelTester.Dashboard()`, and `Widgets()` on list, edit and view testers, return a `WidgetsTester` with `Widget`, `AssertWidgetVisible`, `AssertWidgetHidden` (no node and no deferred group), `AssertWidgetDeferred`, `LoadWidgets`, `ReloadWidget` (a partial reload, as the poll sends), `AssertWidgetFailed`, `Stats`, `AssertStat`, `Chart`, `AssertChartSeries`, `AssertChartLabels`, `Table` and `AssertTableRecords`.

## As built (M8, first half)

- **Chart filters.** `widget.Chart(id).Filter(options...)` adds a select to the chart's header. The chosen value reaches `Data` as `c.Filter`. It travels in the URL query `widgets[<id>][filter]`. The server checks it against the options and falls back to the first, so a forged value never reaches `Data`. Core's `useWidgetFilter(node)` keeps the value and reloads only the chart's data prop; `widgetFilterData` builds the reload data. `WidgetsTester` has `FilterChart` and `AssertChartFilter`.
- **`ExposeToWidgets`.** A list table that calls `t.ExposeToWidgets()` passes its parsed query to the list page's header widgets. `resource.QueryFor[T](c)` returns the scoped builder with the search, filters and tab applied, and `resource.TableQuery(c)` returns the `data.Query` (for a custom source). The table node lists the header widgets' props in `reloads`, and core's `useTable` reloads them with the rows. The blog's posts list has a "Shown" stat that follows the table.
- **More dashboards** are custom pages: `panel.Page("sales").Widgets(...)`.
- **Still later:** dashboard filters (`filtersForm`), actions inside widgets, the trend helper and per-user layouts.
