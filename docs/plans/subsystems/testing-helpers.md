# Subsystem: testing helpers (`tungstentest`)

`tungstentest` lets app developers and plugin authors test their admin panels in Go, at handler speed, without a browser. It wraps `*laraveltest.Client` and speaks the wire protocol: it reads `page`, `data.*`, `errors` and `flash` from Inertia responses, and sends eval, action and table requests exactly as `@tungsten-admin/core` would (ADR-016).

Assertions about the UI are assertions about the props React would receive. Visibility is evaluated with `cond.Eval`, the Go twin of the browser evaluator (ADR-002).

**Status:**

| Feature | Status | Reason |
|---|---|---|
| Panel client: acting-as, tenant, locale | v1 (tenant: later, with tenancy) | ADR-016 |
| List pages: records, order, search, sort, filters, pagination, columns | v1 | Filament's `TestsTables` (research/filament.md §18) |
| Forms: fill, submit, errors, state, field visibility, disabled, required, live eval | v1 | Filament's `TestsForms` and `TestsSchemas` |
| Actions: page, row, bulk, schema-component, nested; modal data; halted; notifications | v1 | Filament's `TestsActions` |
| Infolists (view pages): entry state and visibility | v1 | |
| Navigation and render hooks | v1 | |
| Widgets: visibility, stats, chart series | v1 | |
| Wizard step navigation | v1 | |
| Repeater fake keys (`Repeater::fake()`) | v1 as deterministic keys | Repeater keys are client-side; `tungstentest` uses index-based keys, so nothing needs faking |
| Database notification assertions | later | With ADR-014 |
| Import and export fakes | later | With import and export |
| Summaries, grouping, reorder | later | With those table features |
| Browser end-to-end helpers | dropped for apps | Covered by the framework's own Playwright CI (ADR-003, ADR-016) |

## Responsibilities

- Build requests with the right Inertia headers (`X-Inertia`, `X-Inertia-Version`, partial reload headers, `X-Inertia-Error-Bag`) and follow redirects the way the Inertia client does.
- Keep a local copy of form state per page object, like the browser. Apply `set` results from `/-/eval`.
- Resolve action IDs, record keys and page signatures from the page props, so tests never hand-build protocol values.
- Give fluent, chainable assertions that report failures with context: the page kind, the node ID, and the available IDs on a miss.

**Not responsible for:**

- rendering React
- client-only behaviour such as focus, animations, modal stacking UI, or custom component internals
- replacing `laraveltest` (database, fakes, time travel and factories stay on `*laraveltest.Client`)

## Go API sketch

```go
package tungstentest

// Entry point.
func Panel(c *laraveltest.Client, id string) *PanelClient

type PanelClient struct{ /* client, panel id, user, tenant, locale */ }

func (p *PanelClient) ActingAs(user any) *PanelClient          // wraps (c *Client) ActingAs[U] (src: laraveltest/auth.go:22)
func (p *PanelClient) Tenant(key string) *PanelClient          // later
func (p *PanelClient) WithLocale(code string) *PanelClient
func (p *PanelClient) Get(path string) *webtest.Response       // raw access, relative to the panel path

// Auth pages.
func (p *PanelClient) Login(email, password string) *webtest.Response
func (p *PanelClient) Logout() *webtest.Response

// Pages.
func (p *PanelClient) Dashboard() *DashboardPage
func (p *PanelClient) List(resource string) *ListPage
func (p *PanelClient) Create(resource string) *FormPage
func (p *PanelClient) Edit(resource string, key any) *FormPage
func (p *PanelClient) View(resource string, key any) *ViewPage
func (p *PanelClient) Page(slug string) *CustomPage

// Shell.
func (p *PanelClient) AssertNavigationHas(group string, labels ...string) *PanelClient
func (p *PanelClient) AssertNavigationMissing(label string) *PanelClient
func (p *PanelClient) AssertNavigationBadge(label, value string) *PanelClient   // loads the deferred "badges" group
func (p *PanelClient) AssertRenderHook(name hook.Name, nodeIDOrKey string) *PanelClient
```

Every page type embeds a shared `page` base with response access and common assertions:

```go
type page struct{ /* response, decoded wire.Page, data, errors, flash */ }

func (p *page) Response() *webtest.Response
func (p *page) AssertOK() / AssertForbidden() / AssertNotFound()
func (p *page) AssertTitle(s string)
func (p *page) AssertBreadcrumbs(labels ...string)
func (p *page) AssertNotified(title string)                        // flash["tungsten.notifications"]
func (p *page) AssertNotifiedWith(func(notify.Notification) bool)
func (p *page) AssertNotNotified()
func (p *page) AssertHeaderActionVisible(name string) / AssertHeaderActionHidden(name string)
func (p *page) CallHeaderAction(name string, data ...State) *ActionResult
func (p *page) Node(id string) wire.Node                           // escape hatch: inspect any node
```

These are shown as one signature list for brevity; each returns the concrete page type for chaining.

### List pages

```go
type ListPage struct{ page }

func (l *ListPage) Search(term string) *ListPage                    // GET with ?search=, ReloadOnly("data.tables.main")
func (l *ListPage) SearchColumn(col, term string) *ListPage
func (l *ListPage) SortBy(spec string) *ListPage                    // "-published_at"
func (l *ListPage) Filter(id string, value any) *ListPage           // filters[id]=…
func (l *ListPage) ResetFilters() *ListPage
func (l *ListPage) Tab(id string) *ListPage
func (l *ListPage) Page(n int) *ListPage
func (l *ListPage) PerPage(n int) *ListPage

func (l *ListPage) AssertCanSeeRecords(recs ...any) *ListPage        // by data.Source Key
func (l *ListPage) AssertCanNotSeeRecords(recs ...any) *ListPage
func (l *ListPage) AssertRecordOrder(recs ...any) *ListPage
func (l *ListPage) AssertCount(n int) *ListPage                      // rows on this page
func (l *ListPage) AssertTotal(n int) *ListPage                      // meta.total
func (l *ListPage) AssertColumnVisible(id string) / AssertColumnHidden(id string)
func (l *ListPage) AssertCell(rec any, column, formatted string) *ListPage
func (l *ListPage) AssertFilterExists(id string) *ListPage

func (l *ListPage) AssertRecordActionVisible(name string, rec any) / AssertRecordActionHidden(name string, rec any)
func (l *ListPage) AssertRecordActionDisabled(name string, rec any)
func (l *ListPage) CallRecordAction(name string, rec any, data ...State) *ActionResult
func (l *ListPage) MountRecordAction(name string, rec any) *ActionModal  // for actions with server-filled modals
func (l *ListPage) Select(recs ...any) *ListPage
func (l *ListPage) SelectAllMatching() *ListPage
func (l *ListPage) CallBulkAction(name string, data ...State) *ActionResult
func (l *ListPage) Relation(name string) *ListPage                    // a relation manager table on edit and view pages
```

Records can be passed as models (the key comes from the resource's `data.Source.Key`) or as raw keys.

### Form pages (create and edit)

```go
type State = map[string]any

type FormPage struct{ page }

func (f *FormPage) Fill(s State) *FormPage          // sets local state; Live fields trigger /-/eval and apply its set/patch
func (f *FormPage) Set(path string, v any) *FormPage
func (f *FormPage) Submit() *FormPage                // POST/PUT with Inertia headers; follows the 303; re-reads props
func (f *FormPage) SubmitAndCreateAnother() *FormPage

func (f *FormPage) AssertHasErrors(paths ...string) *FormPage
func (f *FormPage) AssertErrorMessage(path, msg string) *FormPage
func (f *FormPage) AssertHasNoErrors() *FormPage
func (f *FormPage) AssertFormState(s State) *FormPage          // subset match against data.record + local edits
func (f *FormPage) AssertFieldExists(path string) *FormPage
func (f *FormPage) AssertFieldVisible(path string) / AssertFieldHidden(path string)    // cond.Eval on current state
func (f *FormPage) AssertFieldDisabled(path string) / AssertFieldEnabled(path string)
func (f *FormPage) AssertFieldRequired(path string)
func (f *FormPage) AssertOptions(path string, values ...string) *FormPage   // static options, or /-/options for searchable selects
func (f *FormPage) SearchOptions(path, query string) []form.Option

// Repeaters and wizards.
func (f *FormPage) AddItem(repeaterPath string, s State) *FormPage
func (f *FormPage) RemoveItem(repeaterPath string, index int) *FormPage
func (f *FormPage) GoToStep(n int) *FormPage        // runs /-/actions/validate-step for wizard pages
func (f *FormPage) AssertCurrentStep(n int) *FormPage

// Uploads (staged; ADR-015).
func (f *FormPage) Upload(path string, files ...webtest.File) *FormPage   // POST /-/uploads, stores the token in state

func (f *FormPage) AssertRedirectToEdit() *FormPage   // after create
```

### Actions

```go
type ActionModal struct{ /* stack, action id, form state */ }

func (m *ActionModal) AssertData(s State) *ActionModal         // fill result from /-/actions/mount
func (m *ActionModal) AssertFieldVisible(path string) *ActionModal
func (m *ActionModal) Fill(s State) *ActionModal
func (m *ActionModal) Nested(name string) *ActionModal         // push a child action onto the stack
func (m *ActionModal) Submit() *ActionResult

type ActionResult struct{ /* response after following redirect */ }

func (r *ActionResult) AssertHasNoErrors() *ActionResult       // reads errors["action:<id>"]
func (r *ActionResult) AssertHasErrors(paths ...string) *ActionResult
func (r *ActionResult) AssertHalted() *ActionResult            // modal stays open, no redirect
func (r *ActionResult) AssertForbidden() *ActionResult
func (r *ActionResult) AssertRedirect(url string) *ActionResult
func (r *ActionResult) AssertNotified(title string) *ActionResult
func (r *ActionResult) AssertSkipped(n int) *ActionResult       // bulk with AuthorizeEach
```

`CallRecordAction` with no data on an action that needs confirmation submits directly. Confirmation is a client-side step with no server state (ADR-007), so there is nothing to confirm on the server.

### View pages, dashboards and custom pages

```go
func (v *ViewPage) AssertEntry(path, formatted string) *ViewPage
func (v *ViewPage) AssertEntryVisible(path string) / AssertEntryHidden(path string)

func (d *DashboardPage) LoadWidgets() *DashboardPage                 // LoadDeferredGroups
func (d *DashboardPage) AssertWidgetVisible(id string) / AssertWidgetHidden(id string)
func (d *DashboardPage) AssertStat(widgetID, label, value string) *DashboardPage
func (d *DashboardPage) AssertChartSeries(widgetID, key string, data []float64) *DashboardPage

func (c *CustomPage) Prop(path string) any                           // custom pages: raw data access
```

### Conformance helpers (for plugins and security reviews)

```go
// Seeds nothing; uses the given users and records. Runs the standard request matrix and fails on any leak.
func AssertAuthorizationMatrix(t *testing.T, p *PanelClient, resource string, cases ...AuthCase)
type AuthCase struct {
	User    any
	Record  any
	Ability resource.Ability
	Allowed bool
}

func AssertTenantIsolation(t *testing.T, p *PanelClient, resources ...string) // later (tenancy.md)
```

`AssertAuthorizationMatrix` follows the starter kit's testing guidance: cover unauthenticated, unauthorized, invalid input and the happy path for every endpoint (research/laravel-go.md Part C, "Testing", starter skill). For each case, it requests the page, the row actions, the action run endpoint and the eval endpoint, and checks that each request is allowed or answered with 403 or 404.

## Wire and TypeScript

None of its own. `tungstentest` consumes the generated `wire` Go types (ADR-001) to decode props, so a protocol change breaks `tungstentest` at compile time in the framework repository, not silently in user tests.

The fixture suite `tungstentest/testdata/conditions/*.json` is shared with core's Vitest suite (ADR-016), which keeps `cond.Eval` and `evaluate()` identical.

## shadcn components

None.

## Mechanism (how a helper maps to requests)

| Helper | Request(s) | Laravel for Go testing API |
|---|---|---|
| `List(...)` | `GET /admin/posts` with `X-Inertia` | `Get`, `AssertInertia("tungsten/Page")`, `Prop[wire.Page]("page")` (https://laravel.com/go/docs/inertia#testing-pages) |
| `Search`, `SortBy`, `Filter`, `Page` | `GET` with query, partial reload of `data.tables.main` | `ReloadOnly("data.tables.main")` (https://laravel.com/go/docs/inertia#testing-partial-reloads) |
| `Fill` on a `Live` field | `POST /admin/-/eval` JSON `{signature, schema, changed, state}` | `PostJSON` (https://laravel.com/go/docs/testing#making-requests) |
| `Submit` | `POST`/`PUT` JSON with `X-Inertia`, following the 303 | `WithHeader`, `PostJSON`/`PutJSON`; `errors` from the next page |
| `CallRecordAction` | `POST /admin/-/actions/run` with `{signature, stack, actionId, recordKey, data}` and the `X-Inertia-Error-Bag: action:<id>` header | `WithHeader`, `PostJSON` |
| `MountRecordAction` | `POST /admin/-/actions/mount` JSON | `PostJSON` |
| `LoadWidgets`, `AssertNavigationBadge` | deferred group reloads | `LoadDeferredGroups(...)` |
| `AssertNotified` | reads the page's `flash` | `Flash[T]("tungsten.notifications")`, `AssertFlash` |
| `Upload` | `POST /admin/-/uploads` multipart | `Upload(path, values, files...)` |

Whether the Inertia middleware treats a test `PostJSON` with `X-Inertia: true` exactly like a browser Inertia visit is UNVERIFIED (research/laravel-go.md Part C, "Inertia assertions"). The M1 spike verifies it. The fallback is to send form-encoded posts, which Laravel for Go binds the same way for validation.

**`AssertInertia` file check.** `AssertInertia` requires `resources/js/pages/tungsten/Page.tsx` to exist when `resources/js/pages` exists (src: webtest/inertia.go). In app tests the file is installed, so this passes. In plugin tests without a frontend, the directory is absent and the check is skipped. `tungstentest` documents both cases.

## Dependencies

- **Subsystems:** all of them, because `tungstentest` exercises every endpoint. In particular `actions.md`, `forms.md`, `tables.md`, `auth-and-mfa.md` and `notifications.md`.
- **ADRs:** ADR-001 (wire types), ADR-002 (`cond.Eval`), ADR-007 (action IDs and endpoints), ADR-016.
- **Laravel for Go:**
  - `laraveltest.New`, `RefreshDatabase`, `ActingAs[U]` (https://laravel.com/go/docs/testing)
  - Inertia assertions and partial reloads (https://laravel.com/go/docs/inertia#testing-pages)
  - factories (https://laravel.com/go/docs/factories)
  - fakes, for queued actions and mail (https://laravel.com/go/docs/testing#fakes)

## Testing the test helpers

The framework's own suite runs every `tungstentest` helper against `examples/blog` (ADR-013). A small set of "this assertion must fail" tests (using a fake `testing.TB`) checks that failure messages name the missing node or record and list what was available.

## Open questions

1. **Should `tungstentest` methods take `*testing.T` per call, or capture it from the laraveltest client?** **Recommended:** capture it from the client (`laraveltest.New(t, …)` already has it), as `laraveltest`'s own chained assertions do.
2. **JSON or form-encoded submits?** **Recommended:** JSON with Inertia headers, matching the real client. Fall back if the M1 spike shows a difference.
3. **Expose a `Screenshot`-like debug dump** (`page.Dump()` printing the node tree)? **Recommended:** yes. It is cheap and very helpful when an ID lookup fails.
4. **Names: `AssertCanSeeRecords` (Filament-like) or `AssertRecords`?** **Recommended:** keep the Filament-like names. Users switching from PHP find them, and they read clearly.

## Milestone 4 result (2026-12-03)

Action helpers as built (`tungstentest/action.go`):

- `ListTester.MountAction(name, record...)` and `FormTester.MountAction(name)` find a page, header, row, bulk or form action by name and return an `ActionTester`. When the action has a modal form, it is mounted through `/-/actions/mount`.
- `AssertActionHidden(name, record...)` and `AssertActionVisible` work on both testers, and `AssertActionHidden(name)` works on an `ActionTester` for its footer actions.
- On an `ActionTester`:
  - `SetActionData(state)` fills the top modal and sends live fields to `/-/eval` with the stack;
  - `MountAction(name)` opens a footer action on top;
  - `ValidateStep(step)` validates a wizard step;
  - `CallAction()` runs the top action with error bag `action:<id>`. It pops the modal on success or cancel, and pops all of them on `cancelParents`.
  - Assertions: `AssertActionData`, `AssertHasActionErrors`, `AssertHasNoActionErrors`, `AssertPageErrors` (the page form's own errors, which a modal must never set), `AssertOutcome`, `AssertMounted(n)`, `AssertNotified`, `AssertStatus` and `AssertRedirectedTo`.
  - Accessors: `Form`, `Node`, `Data` and `Response`.
- `ListTester.ActionRun`, `FormTester.ActionRun`, `FormTester.RunAction` and `PanelTester.MountRequest` build raw requests, for forgery tests.

Auth and shell helpers as built (M5): see ADR-016, "Milestone 5 result".

View page, infolist and widget helpers as built (M7): see ADR-016, "Milestone 7 result".

## M8 first half result (2026-12-04)

- `PanelTester.Page(slug)` returns a `PageTester` with `AssertOK`, `AssertForbidden`, `AssertKind`, `AssertTitle`, `AssertEntry`, `Prop`, `Custom()` (the component page's props) and `Widgets()`.
- `PanelTester.PageForm(slug)` returns the usual `FormTester` for a custom form page.
- `Hooks(path)`, `AssertRenderHook(name, id)`, `AssertRenderHookOn(path, name, id)` and `AssertRenderHookMissing(path, name, id)` match hook nodes by ID or component key.
- `WidgetsTester.FilterChart(id, value)` and `AssertChartFilter(id, value)`.
- A list tester's reload after a change now asks for the table's `reloads` too, as the browser does. `ListTester.Widgets()` reopens the page after a change.
- `tungstentest/testuser` is a small app for plugin tests: `User`, `Users`, `Admin`, `Migrations`, `Env`, `Panel(id)` and `Options(panels, migrations...)`. The example plugin's tests use it.

## M11 result (2026-12-04)

- MFA: `TOTP(secret, at)`, `PanelTester.TOTP`, `MFAChallenge`, `CompleteMFA`, `SetUpApp`, `MFASetup`, `MFAMethods`, `AppSetup`, `EmailSetup`, `DisableMFA`, `RegenerateRecoveryCodes` and `RecoveryCodes(t, form)`.
- Registration and verification: `Registration`, `VerificationNotice`, `ResendVerification` and `Follow(link)`.
- Mail: `VerificationLink(t, sent, email)` and `EmailCode(t, sent, email)` read the last verification link or sign-in code sent to an address through `mailtest`.

## As built (M12, second half)

- Query builder: `Rule(constraint, operator, value)`, `Not`, `All`, `Any` build a tree, and `ListTester.QueryBuilder(name, tree)` applies it.
- Grouping and summaries: `GroupBy`, `AssertGroups`, `AssertGroupCount`, `AssertGroupSummary`, `AssertSummary`, `AssertPageSummary`, and `TableProps()` for the table's props.
- Reorder: `StartReordering`, `Reorder(recs...)` (posts like the browser, then reloads) and `ReorderKeys(keys...)` for forged requests; a refused POST keeps its response for `AssertStatus`.
- Global search: `PanelTester.GlobalSearch(term)` returns a `GlobalSearchTester` with `AssertSees`, `AssertDoesNotSee`, `AssertGroups`, `AssertResultURL` and `Results`.
