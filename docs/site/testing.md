# Testing

`tungstentest` tests panels over HTTP, the way the browser uses them, and asserts on the props the React side would receive. It builds on Laravel for Go's `laraveltest` client, so factories, database assertions and fakes work as usual.

```go
func admin(t *testing.T, client *laraveltest.Client) *tungstentest.PanelTester {
	t.Helper()

	user := client.Create(factories.User, factories.Admin)

	return tungstentest.Panel(t, client, "admin").ActingAs(&user)
}

func TestAdminsSeeThePostsTable(t *testing.T) {
	client := tests.New(t)
	posts := client.CreateMany(3, factories.Post)

	admin(t, client).List("posts").AssertCanSeeRecords(posts[0], posts[1], posts[2]).AssertCount(3)
}
```

`tungstentest.Panel(t, client, id)` returns a tester for the panel at `/` + `id`; `Path` sets another path. `ActingAs` signs a user in for every later request.

## Lists

```go
admin(t, client).List("posts").
	SortBy("title").AssertRecordOrder(a, b, c).
	SortBy("-title").AssertRecordOrder(c, b, a)

a.List("links").AssertCount(5).
	Search("go").AssertCanSeeRecords(goBlog, spec).AssertCanNotSeeRecords(laravel).
	Search("").Filter("tag", "php").AssertCount(1)
```

`ListTester` has `SortBy`, `Page`, `PerPage`, `Search`, `SearchColumn`, `Filter`, `ResetFilters`, `Tab`, `ShowColumn` and `HideColumn` to change the view, and `AssertCanSeeRecords`, `AssertCanNotSeeRecords`, `AssertRecordOrder`, `AssertCount`, `AssertCell`, `AssertColumnVisible`, `AssertColumnHidden`, `AssertFilterIndicators` and `AssertTabCount` to check it. `ListAt(slug, query)` opens a list at a query string.

```go
list.QueryBuilder("advanced", tungstentest.All(
	tungstentest.Rule("title", "contains", "go"),
	tungstentest.Any(tungstentest.Rule("views", "at_least", "100"), tungstentest.Not(tungstentest.Rule("featured", "true", nil))),
)).AssertCanSeeRecords(popular)

list.GroupBy("status").AssertGroups("Draft", "Published").AssertGroupCount("Draft", 2).
	AssertGroupSummary("Draft", "views", "Sum", "40").
	AssertSummary("views", "Sum", "1,040")

admin.List("categories").StartReordering().Reorder(c, a, b).AssertRecordOrder(c, a, b)

admin.GlobalSearch("rob").AssertGroups("posts", "authors").AssertSees("Rob Pike").AssertDoesNotSee("Rob Reader")
```

`AssertPageSummary` checks the page's summaries, `TableProps()` returns the table's props (such as `Reorderable`), `ReorderKeys` posts keys as they are for forged requests, and `AssertResultURL` checks where a search result links.

## Forms

```go
func TestCreatingAPostWithoutATitle(t *testing.T) {
	client := tests.New(t)

	admin(t, client).Create("posts").
		Fill(tungstentest.State{"title": "", "body": "Text"}).
		Submit().
		AssertHasErrors("title").
		AssertErrorMessage("title", "The Title field is required.")

	client.AssertDatabaseCount("posts", 0)
}
```

`Create(slug)` and `Edit(slug, key)` return a `FormTester` with `Fill`, `Submit`, `AssertHasErrors`, `AssertHasNoErrors`, `AssertErrorMessage`, `AssertFormState`, `AssertRedirectedTo` and `AssertNotified`.

Live fields run as the browser runs them. `Set` changes one field and sends the eval request if the field is live:

```go
form := admin(t, client).Create("posts").
	Set("title", "My First Post").
	AssertFormState(tungstentest.State{"slug": "my-first-post"})
if form.EvalCount() != 1 {
	t.Errorf("leaving the title sent %d requests, want 1", form.EvalCount())
}
```

Fields can be checked with `AssertFieldVisible`, `AssertFieldHidden`, `AssertFieldDisabled`, `AssertFieldRequired` and `Field(name)`. Repeaters have `AddItem`, `RemoveItem` and `MoveItem`, wizards `ValidateStep`. For the [editors and the builder](./forms.md#editors):

```go
admin(t, client).Create("pages").
	FillEditor("body", "<p>Hello <script>x()</script></p>").
	AddBlock("content", "heading", tungstentest.State{"text": "Intro"}).
	MoveItem("content", 0, 1).
	Submit().AssertHasNoErrors()
```

`FillEditor` sets a rich, markdown or code editor's content. `AddBlock` adds a block with its fields' defaults, then sets the given values (paths such as `content.0.data.text` work with `Set` and `AssertHasErrors`). On view pages and lists, `AssertEntryHTML` and `AssertCellHTML` check the sanitized HTML, and `AssertEntry` and `AssertCell` the plain text.

Uploads and remote selects:

```go
f := panel.Edit("posts", post)
f.SearchOptions("author_id", "Ada").AssertOptions("Ada Lovelace")
f.Fill(tungstentest.State{"author_id": key(ada.ID)}).
	Upload("cover", tungstentest.Image("cover.png", 8, 8)).
	Submit().AssertHasNoErrors()
```

Pass `laraveltest.FakeDisk("local", "public")` to `tests.New` when a test uploads files. `tungstentest.NewFile(name, content)` makes a file that is not an image.

## Actions

```go
edit := admin(t, client).List("posts").MountAction("edit", post).
	AssertActionData(tungstentest.State{"title": "Old"}).
	SetActionData(tungstentest.State{"title": "New", "slug": "new"})

edit.CallAction().
	AssertHasNoActionErrors().
	AssertNotified("Saved").
	AssertMounted(0)
```

`MountAction` opens a modal on a list, form, view or relation tester; called on an `ActionTester` it opens a nested one. `CallAction` submits it. `AssertHasActionErrors`, `AssertPageErrors`, `AssertOutcome(wire.OutcomeSuccess)` and `AssertActionHidden` check the result. `AssertActionDisabled(name, reason)` checks that an action denied with a reason is shown disabled, saying it; a disabled action counts as hidden. Lists also have `CallRecordAction`, `CallHeaderAction`, `Select`, `SelectAllMatching`, `Deselect` and `CallBulkAction`. `Upload(path, files...)` stages files for a file upload field in a modal.

## Database notifications and downloads

`PanelTester` has `Notifications`, `DatabaseNotification(title)`, `AssertDatabaseNotified`, `AssertNotDatabaseNotified`, `AssertUnreadNotifications`, `MarkNotificationRead`, `MarkAllNotificationsRead` and `DeleteNotification`. `Download(n, label)` follows a notification's link, such as an export's download; `Fetch(method, url)` sends any JSON request. See [Notifications, exports and imports](./notifications.md#testing).

## Tenancy

`Tenant(key)` returns a tester whose pages are under that tenant, and `Host(h)` one that sends its requests to another host, for tenants on subdomains. `TenantRegistration()` and `TenantProfile()` open the two tenant pages. `AssertCannotReach(owner, step)` runs `step` in the owner's tenant, sends every request it made to the tester's tenant with the same body, signature and keys, and asserts that each answers 404. See [Tenancy](./tenancy.md#testing).

## View pages and relation managers

`View(slug, key)` returns a `ViewTester` with `AssertEntry`, `AssertEntryHidden`, `AssertEntryColor`, `AssertRepeatableCount` and `AssertRecordStateHidden`. A form's or view's `Relation(name)` returns a `RelationTester` for a relation manager's table.

## Widgets

```go
admin(t, client).Dashboard().
	AssertWidgetDeferred("overview").
	LoadWidgets().
	AssertStat("overview", "Posts", "2").
	AssertChartSeries("posts_by_status", "posts", []float64{1, 1}).
	AssertTableRecords("latest_posts", recent, old)
```

`Dashboard()`, and `Widgets()` on list, form and view testers, return a `WidgetsTester`. `ReloadWidget(id)` sends the partial reload a poll sends. `FilterChart(id, value)` and `AssertChartFilter` drive chart filters.

## Custom pages, auth and the shell

```go
a.Page("about").AssertOK("tungsten/Page").AssertKind("custom").AssertEntry("posts", "2")

a.PageForm("site-settings").
	Fill(tungstentest.State{"name": ""}).Submit().AssertHasErrors("name").
	Fill(tungstentest.State{"name": "Notes"}).Submit().AssertHasNoErrors().AssertNotified("Saved")

a.AssertRenderHook(hook.SidebarFooter, "app.version")
```

Two-factor sign-in, registration and verification have helpers too. `mailtest` holds the mails:

```go
sent := mailtest.New(client)
admin.Login("ada@example.com", "password")
secret, codes := admin.SetUpApp()          // reads the key, enters the app's code
admin.Logout()
client.Travel(mfa.Period)                   // a code works once, so wait for the next
admin.Login("ada@example.com", "password")
admin.CompleteMFA(admin.TOTP(secret)).AssertRedirectedTo("/admin")
admin.CompleteMFA(codes[0], "recovery")     // or a recovery code, or tungstentest.EmailCode(t, sent, email)

app.Registration().Fill(tungstentest.State{"name": "Ada", "email": "ada@example.com", "password": "a-long-password", "password_confirmation": "a-long-password"}).Submit()
app.Follow(tungstentest.VerificationLink(t, sent, "ada@example.com")).AssertOK()
```

`PageTester` also has `Custom()` for a component page's props and `Prop(name)` for a `tungsten.Render` page. `PanelTester` has `LoginPage`, `Login`, `Logout`, `PasswordRequest`, `PasswordReset`, `PasswordResetLink`, `Profile`, `WithLocale`, `SwitchLocale`, `Visit`, `Shared`, `Badges`, `AssertNavigationHas`, `AssertNavigationGroup` and `Hooks`.

## Testing a plugin

`tungstentest/testuser` is a small app to test a plugin, or anything that plugs into a panel, without an app of your own: a `User` model with a factory (`testuser.Users`, `testuser.Admin`), its migrations, `testuser.Env`, `testuser.Panel(id)` for admins only, and `testuser.Options(panels, migrations...)`.

```go
func newPanel(t *testing.T, p *announcements.Plugin) (*laraveltest.Client, *tungstentest.PanelTester) {
	t.Helper()

	admin := testuser.Panel("admin").Plugins(p)
	client := laraveltest.New(t, testuser.Options([]panel.Any{admin}),
		laraveltest.Env(testuser.Env), laraveltest.RefreshDatabase)
	user := client.Create(testuser.Users, testuser.Admin)

	return client, tungstentest.Panel(t, client, "admin").ActingAs(&user)
}

func TestThePluginAddsTheResourceInItsGroup(t *testing.T) {
	client, admin := newPanel(t, announcements.New().NavigationGroup("Content"))
	older := client.Create(notices)

	admin.AssertNavigationGroup("Content", "Announcements")
	admin.Create("announcements").
		Fill(tungstentest.State{"title": "Maintenance on Sunday", "level": "warning"}).Submit().AssertHasNoErrors()
	admin.List("announcements").AssertCount(2).AssertCanSeeRecords(older)
}
```

`tungstentest.DecodeProps(t, node, &props)` decodes a node's props into a `wire` type, such as a render hook's `wire.CustomLayoutProps`.
