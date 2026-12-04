---
name: testing-tungsten-panels
description: Writes Go tests for Tungsten panels with tungstentest: lists, forms, live fields, actions, bulk actions, view pages, relation managers, widgets, custom pages, auth flows, tenancy isolation, exports, imports and plugins. Use when adding or updating tests for anything a panel serves.
---

# Testing Tungsten Panels

Read `<docs>/testing.md` (locate via `.agents/skills/writing-tungsten-panels/scripts/docs-path.sh`) for every tester method, and the `# Testing` sections of `tenancy.md` and `notifications.md`. `tungstentest` builds on Laravel for Go's `laraveltest` client, so everything in the `testing-laravel-go-apps` skill still applies: `tests.New(t)`, factories, `RefreshDatabase`, database assertions and fakes.

## Core Philosophy

- Drive the panel the way the browser does, through `tungstentest`, and assert on what the user would see: records in the list, errors on fields, toasts, redirects, database state. It runs at handler speed with no browser.
- Test your definitions, not Tungsten. Don't test that `Sortable()` sorts or `Required()` requires; do test your `Can` rules, `Query` scopes, action handlers, `AfterStateUpdated` hooks, custom filters, `OptionsFrom`, widget figures and save logic.
- Every test boots the app, so the panel's startup checks run too. A misnamed field fails every test with the startup error; read it first.
- Never decode Inertia props by hand when a tester assertion exists.

### Resource Coverage Checklist

For each resource you add or change, cover what applies:

- A user the `Access` gate refuses gets 403: `client.ActingAs(&member).Get("/admin/posts").AssertForbidden()`.
- The list shows the records it should and hides the ones its `Query` or tenant excludes (`AssertCanSeeRecords`, `AssertCanNotSeeRecords`).
- Each `Can` rule: the refused action is hidden or refused (`AssertActionHidden`), the allowed one works.
- Create with invalid input shows the error on the right field, and nothing is saved.
- Create and edit happy paths persist the right values.
- Each custom action, bulk action and filter does what it says.

## A Feature Test

Put panel tests in `tests/feature/` (`package feature_test`), one file per resource (`posts_resource_test.go`). Keep a helper that signs in a user the panel admits:

```go
func admin(t *testing.T, client *laraveltest.Client) *tungstentest.PanelTester {
	t.Helper()

	user := client.Create(factories.User, factories.Admin)

	return tungstentest.Panel(t, client, "admin").ActingAs(&user)
}

func TestCreatingAPost(t *testing.T) {
	client := tests.New(t)

	admin(t, client).Create("posts").
		Fill(tungstentest.State{"title": "Hello", "slug": "hello", "status": "draft", "body": "Text"}).
		Submit().
		AssertHasNoErrors()

	client.AssertDatabaseHas("posts", db.Values{"slug": "hello", "status": "draft"})
}

func TestAPostNeedsATitle(t *testing.T) {
	client := tests.New(t)

	admin(t, client).Create("posts").
		Fill(tungstentest.State{"title": ""}).
		Submit().
		AssertHasErrors("title")

	client.AssertDatabaseCount("posts", 0)
}

func TestFeaturedPostsCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post, func(p *models.Post) { p.Featured = true })

	admin(t, client).List("posts").AssertActionHidden("delete", post)
}
```

## Testers

| Start | Tester | Drives |
| --- | --- | --- |
| `List(slug)`, `ListAt(slug, query)` | `ListTester` | `SortBy`, `Search`, `Filter`, `Tab`, `Page`, `QueryBuilder`, `GroupBy`, `StartReordering`, `Select`, `CallBulkAction`, `CallRecordAction`, `CallHeaderAction`, `MountAction` |
| `Create(slug)`, `Edit(slug, key)` | `FormTester` | `Fill`, `Set` (runs live fields), `Submit`, `AddItem`, `AddBlock`, `FillEditor`, `Upload`, `SearchOptions`, `ValidateStep`, `Relation(name)` |
| `View(slug, key)` | `ViewTester` | `AssertEntry`, `AssertEntryHidden`, `AssertRecordStateHidden`, `Relation(name)` |
| `MountAction(name, rec)` | `ActionTester` | `AssertActionData`, `SetActionData`, `CallAction`, `AssertHasActionErrors`, `AssertNotified`, nested `MountAction` |
| `Dashboard()`, `Widgets()` | `WidgetsTester` | `LoadWidgets`, `AssertStat`, `AssertChartSeries`, `AssertTableRecords`, `FilterChart` |
| `Page(slug)`, `PageForm(slug)` | `PageTester`, `FormTester` | custom pages |
| `Tenant(key)`, `Host(h)` | `PanelTester` | tenant pages, `AssertCannotReach` |

Check the exact method in `testing.md` before using one that isn't in this table.

## Footguns

- Fill and assert with state paths (`published_at`, `content.0.data.text`), not labels.
- `Set` runs a live field's eval request as the browser would; `Fill` doesn't. Use `Set` to test `AfterStateUpdated`.
- Call `LoadWidgets()` before asserting widget data: widgets load after the page.
- Uploads need fake disks: `tests.New(t, laraveltest.FakeDisk("local", "public"))`. Use `tungstentest.Image(name, w, h)` or `tungstentest.NewFile(name, content)`.
- Tests use the `sync` queue, so a queued action, export or import has finished when `CallAction` returns. Assert through `AssertDatabaseNotified` and `Download`.
- Don't hardcode IDs; pass the created records (or their keys) to the testers.
- Travel in time with `client.Travel(...)`, as for any Laravel for Go test, for codes and expiries.
- In a tenant panel, add an `AssertCannotReach(other, step)` test for every resource and action: it replays the step's requests in the other tenant and expects 404s.

## Plugins

Test a plugin without an app with `tungstentest/testuser`: `testuser.Panel(id).Plugins(p)`, `testuser.Options(panels, migrations...)`, `laraveltest.Env(testuser.Env)` and the `testuser.Users` factory.

## Running Tests

```sh
go test ./...
go test ./tests/feature -run TestCreatingAPost
```
