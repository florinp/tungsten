# ADR-016: Testing helpers

- **Status:** Accepted (planning)
- **Related:** `subsystems/testing-helpers.md`

## Context

Filament's testing helpers run Livewire components in-process and give a fluent API (research/filament.md §18):

- `livewire(ListPosts::class)->assertCanSeeTableRecords($posts)`
- `->fillForm([...])->call('create')->assertHasNoFormErrors()`
- `->callAction(DeleteAction::class)`
- `->assertActionHidden(...)`

Laravel for Go provides `laraveltest` (research/laravel-go.md Part C, "Testing"):

- an in-process app with a real database
- `ActingAs[U]`
- request builders with Inertia headers
- the assertions `AssertInertia(component)`, `AssertProp`, `ReloadOnly`, `AssertRedirectBackWithErrors(fields...)` and similar
- fakes for mail, queue, notifications and storage

## Options

### A. A thin `tungstentest` layer over `laraveltest` that speaks the wire protocol (chosen)

### B. Document raw `laraveltest` usage only

- **Against:** every test would hand-build action IDs, signatures and table query strings, which couples tests to protocol internals.

### C. Browser end-to-end tests only (Playwright)

- **For:** real coverage.
- **Against:** slow, and a Node dependency for Go developers. Kept for the framework's own CI (ADR-003 fixtures), not as the developer-facing API.

## Decision

**A.** The `tungstentest` package. It never renders React; it asserts on the props the React side would receive.

```go
func TestPostsAdmin(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.RefreshDatabase)
	user := client.Create(factories.User, factories.Admin)        // (c *Client) Create[M] (src: laraveltest/factory.go:27)
	admin := tungstentest.Panel(client, "admin").ActingAs(&user)    // wraps (c *Client) ActingAs[U] (src: laraveltest/auth.go:22)

	posts := client.CreateMany(3, factories.Post)

	admin.List("posts").
		AssertCanSeeRecords(posts...).
		Search("hello").AssertCanNotSeeRecords(posts[1]).
		SortBy("-published_at").AssertRecordOrder(posts[2], posts[0])

	admin.Create("posts").
		Fill(tungstentest.State{"title": "", "status": "draft"}).
		Submit().
		AssertHasErrors("title")

	admin.Edit("posts", posts[0].ID).
		AssertFormState(tungstentest.State{"title": posts[0].Title}).
		AssertFieldHidden("published_at").
		Fill(tungstentest.State{"status": "published"}).
		AssertFieldVisible("published_at").            // conditions evaluated by the Go twin of the client evaluator (ADR-002)
		Fill(tungstentest.State{"published_at": "2026-12-01T10:00"}).
		Submit().
		AssertHasNoErrors().
		AssertNotified("Saved")

	admin.List("posts").
		CallRecordAction("delete", posts[0].ID).          // runs the action endpoint; confirmation is implicit
		AssertNotified("Deleted")
	client.AssertModelMissing(&posts[0])                         // (src: laraveltest/factory.go:86)
}
```

- **Mechanism:** each helper performs real HTTP requests through `laraveltest` with Inertia headers. `List` is a GET with the table query. `Submit` is a PUT or POST plus following the redirect. `CallRecordAction` POSTs `/-/actions/run` with the action ID, the record key and the signature taken from the page props. `Fill` stores state locally, and when a field is `Live` it calls `/-/eval` exactly as the browser would.
- **Assertions read `page`, `data.*`, `errors` and `flash` from the Inertia JSON.** Visibility assertions use `cond.Eval` (ADR-002), so they check the same semantics the browser uses.
- **Contract test.** A fixture suite in `tungstentest/testdata` is run by both `cond.Eval` (Go) and `evaluate` (TypeScript, Vitest). This keeps `tungstentest`'s view of visibility honest.

## Consequences

- Admin features are testable in Go at handler speed, with no browser.
- **Cost:** `tungstentest` must track protocol changes. It lives in the same module and version, which bounds the drift.
- **Limit:** pure client behaviour, such as focus, modal stacking and custom React components, is not covered. Developers who need it use Playwright against the sample-app pattern.

## Milestone 5 result (2026-12-03): auth and shell helpers

`PanelTester` gained `LoginPage`, `Login(identifier, password)`, `Logout`, `PasswordRequest`, `PasswordReset(token, email)`, `PasswordResetLink(link)`, `Profile`, `WithLocale`, `SwitchLocale`, `Visit`, `Shared`, `Badges`, `AssertNavigationHas`, `AssertNavigationMissing` and `AssertNavigationGroup`. The auth pages are schema forms, so they reuse `FormTester`; it now tolerates landing on a page without a form after a submit, and `FormTester.Errors()` exposes the field errors. `AssertRedirectedTo` accepts an absolute `Location`, which intended redirects use.

## Milestone 7 result (2026-12-03): view and widget helpers

`PanelTester.View(slug, key)` returns a `ViewTester`. Its assertions compare an entry's formatted text: `AssertEntry`, `AssertEntryVisible`, `AssertEntryHidden`, `AssertEntryColor` and `AssertRepeatableCount`. Paths such as `comments.1.body` reach into repeatable items. `AssertRecordStateHidden` checks that no `data.record` is sent. The tester also has `Relation`, `MountAction`, the action visibility assertions and `Widgets`. `ActionTester.AssertEntry` checks a View modal. `PanelTester.Dashboard()` and the `Widgets()` method on the list, form and view testers return a `WidgetsTester`. `AssertWidgetDeferred` checks the `widget:<id>` group. `LoadWidgets` loads every widget group with `LoadDeferredGroups`. `ReloadWidget(id)` does the partial reload a poll sends. The stat, chart and table assertions read the loaded props with `Prop[T]`.

## Milestone 8 result, first half (2026-12-04): plugins and custom pages

Plugin authors test against `tungstentest/testuser`, a small app with a users table, a factory and `Options(panels, migrations...)`, so a plugin's tests need no app of their own. The plugin's `Boot` migrations run under `RefreshDatabase` as they would in an app. Custom pages and render hooks have helpers (`Page`, `PageForm`, `Hooks`, `AssertRenderHook*`), and chart filters have `FilterChart`. The list tester's reloads now include the table's `reloads`, as the browser's do.

## Milestone 10 result (2026-12-04): tenancy

`PanelTester.Tenant(key)` returns a copy whose URLs are under `/{panel}/{key}`, and `Host(h)` one that sends every request to another host, for domain mode (`app.Host("acme.example.test")`). Both keep the user. `TenantRegistration()` and `TenantProfile()` open the two tenant pages. `AssertCannotReach(owner, step)` runs `step` against the owner's tenant while recording every request, then sends each to the tester's tenant with the same body, headers, signature and keys, rewriting only the path prefix and the Referer, and asserts 404 for each. It replaces the sketched `AssertTenantIsolation`: a step written with the ordinary helpers covers any endpoint, including ones added later.

## Milestone 11 result (2026-12-04): MFA, registration and verification

`TOTP(secret, at)` and `PanelTester.TOTP(secret)` (on the client's clock, so `Travel` moves it) give an authenticator's code. `MFAChallenge(method...)` and `CompleteMFA(code, method...)` answer the challenge; `SetUpApp()` sets up an app as a user would and returns the key and the recovery codes; `MFASetup`, `MFAMethods`, `AppSetup`, `EmailSetup`, `DisableMFA(method)` and `RegenerateRecoveryCodes()` open the other pages; `RecoveryCodes(t, form)` reads the codes a page shows. `Registration()`, `VerificationNotice()`, `ResendVerification()` and `Follow(link)` cover registration and verification. `VerificationLink(t, sent, email)` and `EmailCode(t, sent, email)` read the last link or code mailed to an address from `mailtest`.
