# 90: Roadmap

Each milestone is a **vertical slice**: Go API, wire types, `@tungsten-admin/core`, registry UI, `tungstentest` helpers, docs, and the sample app `examples/blog` all advance together. Nothing is "done" until the sample app shows it in a browser and an `tungstentest` test covers it.

Sizes: **S** ≈ 1 week, **M** ≈ 2 to 3 weeks, **L** ≈ 4 to 6 weeks, **XL** ≈ 6 to 10 weeks, for one experienced developer.

```mermaid
flowchart LR
  M1[M1 Walking skeleton] --> M2[M2 Schemas & forms breadth]
  M1 --> M3[M3 Tables breadth]
  M2 --> M4[M4 Actions & modals]
  M3 --> M4
  M1 --> M5[M5 Auth, nav, theming, i18n, multi-panel]
  M2 --> M6[M6 Relationships & uploads]
  M3 --> M6
  M4 --> M7[M7 Dashboard & widgets, infolists]
  M5 --> M8[M8 Extensibility & generators → v1.0-rc]
  M6 --> M8
  M7 --> M8
  M8 --> M9[M9 DB notifications, import/export]
  M8 --> M10[M10 Tenancy]
  M8 --> M11[M11 MFA, registration, verification]
  M9 --> M12[M12 Rich editors, builder, query filter, global search]
```

**v1.0 = M1 to M8.** M9 to M12 are post-1.0 minor releases.

---

## M1: Walking skeleton (size L)

**Goal:** prove the whole architecture end to end with the smallest feature set the brief asks for, and retire the four riskiest assumptions.

### Scope

- **Sample app** `examples/blog`: a fresh Laravel for Go starter app with a `Post` model, a migration and a factory.
- **One panel** `panel.New[models.User]("admin")` at `/admin`. Its access gate is a plain `IsAdmin` check. No login page yet: the sample app's own `login` route is used through `panel.UseAppLogin("login")`, and tests use `ActingAs`.
- **Shell:** shadcn `Sidebar` layout (`SidebarProvider`, `Sidebar`, `SidebarInset`, header with `SidebarTrigger` and `Breadcrumb`) with navigation generated from the registered resource.
- **One resource** `PostResource`:
  - **List page:** `table.Table[Post]` with `t.Text` columns, server-side **pagination** (length-aware, per-page select) and **sorting** (allowlisted, URL state, partial reload of `data.tables.main`). shadcn `Table`, `Pagination`, `Select` and `Button`.
  - **Create and edit pages:** a form with **four field types**, `form.TextInput`, `form.Textarea`, `form.Select` (static options) and `form.Toggle`, in one `layout.Section`. Uses React Hook Form, the shadcn `Field` family, server validation with errors shown per field, and a "Saved" flash toast through Sonner.
  - **Delete action** on each row: `t.DeleteAction()` with `RequiresConfirmation()`, rendered as an `AlertDialog`, submitted through `/-/actions/run`, re-authorized, with a flash toast on success.
- **Protocol:**
  - the `wire` package with `wire.Page`, `wire.Node` and table props;
  - `tsgen` producing `wire.gen.ts`;
  - `tungsten.protocol = 1`;
  - HMAC page signature.
- **Frontend distribution:**
  - `@tungsten-admin/core` built and installed locally through a workspace or `file:` link;
  - registry items built to static JSON and served from `localhost`;
  - a first working `laravel tungsten:install`: `shadcn init` if needed, `registry add`, `npm install`, a sync bin running `addRegistryItems`, and the lock file.
- **`tungstentest` basics:** `Panel`, `ActingAs`, `List(...).AssertCanSeeRecords`, `SortBy`, `Create(...).Fill().Submit().AssertHasErrors`, `Edit`, `CallRecordAction("delete")`.

### Spikes (each ends in a short write-up appended to the relevant ADR)

1. **Validation bridge** (ADR-008). Does `validation.For` accept our `FieldRules` over a `reflect.StructOf` target, producing nested paths and presence checks? If not, switch to the map-wrapper fallback behind `internal/validate`.
2. **Registry install into a Go host** (ADR-003). Check `~/resources/js/pages/tungsten/Page.tsx` and `@components/tungsten/...` targets, the `@/` import rewriting, and that `addRegistryItems` never prompts.
3. **Per-base variant** (ADR-003). Build the `AlertDialog` and `DropdownMenu` triggers for both `base` and `radix`, and check `{style}` URL substitution.
4. **Shell persistence.** Navigating between list and edit keeps sidebar state, and `preserveState` with partial reloads behaves as ADR-001 assumes.

### Acceptance criteria

1. `go test ./...` passes in the framework and in `examples/blog`. The `tungstentest` suite covers list, sort, paginate, create with validation errors, create success, edit, and delete.
2. In a browser:
   - `/admin/posts` shows the shadcn sidebar layout with "Posts" in the navigation.
   - Clicking a sortable header reorders rows and updates the URL.
   - Paging works.
   - Reload keeps the state.
3. Create with an empty title shows "The Title field is required." under the field, with no full-page flash of other content. A valid create redirects to edit with a "Created" toast.
4. Delete opens an `AlertDialog`. Cancel does nothing. Confirm removes the row, shows a toast, and the table refreshes through a partial reload.
5. A user whose `Access` fails gets 403 on every panel URL, including `/-/actions/run`. A forged action ID or a tampered signature gets 403.
6. `laravel tungsten:install` on a fresh starter app, with no `components.json`, completes without a prompt, and `npm run types:check` passes.
7. The developer wrote **no React** in `examples/blog`.
8. Spike write-ups are merged into ADR-003 and ADR-008.

**Dependencies:** none. **Exit risk:** if spike 1 fails, M1 still ships, using the fallback.

---

## M2: Schemas and forms breadth (size L)

### Scope

- All layouts: `Section` (collapsible, aside), `Grid`, `Fieldset`, `Tabs`, `Group`, `Wizard` on pages.
- Columns and spans.
- `cond.Condition` (`VisibleWhen`, `RequiredWhen`, `DisabledWhen`, `OnOperation`), with the shared Go/TS fixture suite.
- `/-/eval` with `Live`, `AfterStateUpdated`, `DependsOn` and `OptionsFrom`.
- v1 fields without relationships: `Checkbox`, `Radio`, `CheckboxList`, `ToggleButtons`, `DateTimePicker`, `DatePicker`, `TimePicker`, `TagsInput`, `KeyValue`, `ColorPicker`, `Hidden`, `Text` (placeholder), `TextInput` masks and prefix/suffix, simple `Repeater`, and `Custom` (by key through `tungsten.tsx`).
- The full validation rule mapping (ADR-008).
- Unsaved-changes guard.

### Acceptance criteria

- The sample app's "kitchen sink" resource uses every v1 field and layout.
- The condition fixture suite passes in Go and in Vitest.
- `Live` slug generation needs exactly one request per blur.
- Payload for the 40-field form is under 60 KB gzipped.
- A custom React field registered in `tungsten.tsx` receives `FieldProps` and gets errors and dirty tracking.

**Status (2026-12-03): done.** The blog's `KitchenSinkResource` (`examples/blog/admin/kitchen_sink.go`) uses every v1 field and layout, and its page is about 3 KB gzipped. The live slug sends one request per blur (tested in Go, in Vitest and in the browser). The rule mapping as built is in ADR-008, and the eval details are in ADR-002.

**Dependencies:** M1. **Size:** L.

## M3: Tables breadth (size M)

### Scope

- Column types: `Badge`, `Icon`, `Image`, `Boolean`, `Color`, `DateTime` (with `Since`).
- Descriptions, URLs, wrapping, alignment, colour callbacks.
- Global and per-column search.
- Filters: `SelectFilter`, `TernaryFilter`, date range, custom form filters.
- Filter indicators.
- Column visibility toggle.
- Simple pagination.
- Empty state.
- `PersistInSession`, tabs and scopes.
- Table polling.
- Header actions.
- Bulk selection, including "select all matching", and `DeleteBulkAction`.

### Acceptance criteria

- The sample app's list pages cover every column and filter type.
- Changing the URL reproduces the view.
- Sorting on a non-allowlisted column returns 400.
- Bulk delete over "all matching" respects scope and authorization.
- `tungstentest` gains `Filter`, `Search`, `AssertColumnVisible` and `CallBulkAction`.

**Status (2026-12-03): done.** The blog's posts list uses tabs with count badges, text with descriptions, badge, boolean and `Since` date columns, toggleable columns, all four filter kinds, a header action, a publish bulk action and `DeleteBulkAction().AuthorizeEach()`, with `PersistInSession`, `Poll` and an empty state. The kitchen sink list adds image, icon, colour, URL and tooltip columns and simple pagination (`examples/blog/admin`). `TestChangingTheURLReproducesTheView` and the blog's `TestAPostListLinkReproducesTheView` open a second admin's list at the first one's query string. `TestUnknownFiltersAndValuesAreBadRequests`, `TestParseRejectsWhatTheTableDoesNotAllow` and the blog's `TestSortingPostsOnAColumnThatIsNotSortableIsABadRequest` cover the 400s. `TestBulkDeleteOverAllMatchingRespectsTheQueryScopeAndAuthorization` deletes over a filtered "all matching" selection, minus a deselected row, and checks that locked, unmatched and out-of-scope posts survive. `TestBulkActionsNeedTheirAbility` and `TestBulkActionsRefuseMoreRecordsThanTheLimit` cover `DeleteAny` and the limit. `tungstentest` gained `Search`, `SearchColumn`, `Filter`, `ResetFilters`, `Tab`, `ShowColumn`, `HideColumn`, `AssertColumnVisible`, `AssertColumnHidden`, `AssertFilterIndicators`, `AssertTabCount`, `ListAt`, `Select`, `SelectAllMatching`, `Deselect`, `CallBulkAction` and `CallHeaderAction`. In the browser: the URL view, indicators, removing one, the selection bar, a bulk publish with its toast and new tab counts, and simple pagination. The browser automation could not open Base UI popups by mouse or key (M2's selects included), so the filter popover was opened through a DOM click, and choosing values inside it was checked by tests only. Deviations: relation columns can't be sorted or searched yet (M6), and custom data sources stay out of resources (S7 deferred). The decisions are in `subsystems/tables.md` and `subsystems/actions.md`.

**Dependencies:** M1. **Size:** M. Can run in parallel with M2.

## M4: Actions and modals (size L)

### Scope

- The complete action lifecycle of ADR-007:
  - `mount` endpoint, modal forms with error bags, slide-overs;
  - nested stack with `Parent` data, `CancelParents`, `Halt` and `Cancel`;
  - success and failure notifications, redirects, rate limiting, deep links (`DeepLinkable`);
  - page header actions and schema-component actions.
- Built-ins: `CreateAction` (modal create for simple resources), `EditAction` (modal variant), `ViewAction`, `DeleteAction`, `DeleteBulkAction`, `ForceDelete` and `Restore` placeholders behind `SoftDeletes` (later).
- Wizard steps in action modals with `validate-step`.

### Acceptance criteria

- A nested action (Edit → Preview) can read its parent's data.
- Validation errors in a modal never mark fields of the page form behind it.
- Hidden actions posted directly return 403.
- `tungstentest` gains `MountAction`, `SetActionData`, `CallAction` and `AssertActionHidden`.

**Status (2026-12-03): done, but not the complete lifecycle.** The four acceptance criteria are met. The scope's "complete action lifecycle of ADR-007" is not: the `BeforeFill`, `AfterFill`, `BeforeValidate`, `AfterValidate`, `Before` and `After` hooks, `c.Replace` chaining, action arguments and "create another" were never built, in M4 or later (`FillUsing` and `Handle` cover the blog). The blog's post Edit is a slide-over whose Preview footer action reads the unsaved title as `c.Parent.Data`. Its "Change status" modal asks for a publish date when published, and is deep-linkable. Categories are a simple resource with modal create, edit and view (`examples/blog/admin`). `TestANestedActionReadsItsParentsData` and the blog's `TestEditingAPostInASlideOverWithAPreview` cover parent data. `TestModalErrorsNeverMarkThePageForm`, `TestActionsPlacedInAFormRunOnItsRecord` and the Vitest "shows modal errors in the modal and never on the page form" cover the error bags. `TestHiddenActionsPostedDirectlyAreForbidden` covers a hidden row action, a hidden footer action under a visible parent, a stack that skips its parent, and a hidden page action on run and on mount. `TestHaltCancelAndFailureRollBackAndKeepTheModalAsTheySay`, `TestARateLimitedActionRefusesExtraRuns`, `TestAWizardInAModalValidatesEachStep` and `TestASimpleResourceCreatesEditsAndViewsInModals` cover the rest. `tungstentest` gained the four helpers and more (`subsystems/testing-helpers.md`). In the browser: the sheet, a nested Preview dialog, Escape closing one layer, ConfirmClose, slide-over validation and save, the change-status validation, modal create with a live slug, the view modal, a deep link opening and clearing, and Delete on the edit page going to the list. U11 holds in Base UI. Deviations: every modal form mounts on the server; eval and step requests carry `mounted` instead of an `action:<id>` schema; rate-limit refusals are a notification, not a 429; `ViewAction` shows the disabled form until M7. The details are in ADR-007 and `subsystems/actions.md`.

**Dependencies:** M2, M3. **Size:** L.

## M5: Auth, navigation, theming, i18n, multiple panels (size L)

### Scope

- Panel login, logout, password reset and profile pages (ADR-010), with throttling.
- `panel.Authenticate[U]` with intended redirects.
- `Before` super-admin hook and `StrictAuthorization`.
- Navigation: groups, sort, icons, badges (deferred), user menu, custom navigation items, collapsible groups.
- Theming per ADR-009: palettes, OKLCH generation, semantic tokens, dark-mode switch, no-flash head script, fonts.
- `lang` catalogue, locale middleware and switcher, translated validation messages, RTL `dir`.
- Two panels in one app (`/admin` and `/app`).
- Admin error pages through `Registrar.Errors`.

### Acceptance criteria

- The sample app runs two panels with different themes and users.
- Password reset works end to end with the mail fake.
- A German catalogue fixture translates framework strings and validation messages.
- Dark mode persists without a flash on reload.

**Status (2026-12-03): done.** The blog runs two panels (`examples/blog/admin`, `examples/blog/writer`). `/admin` has its own login, password reset, profile, an indigo and zinc theme with a dark-mode switch, English and German, declared navigation groups, a custom item, a user-menu link and a drafts badge. `/app` is for every signed-in user, keeps the app's `/login` through `UseAppLogin`, and has an emerald and stone theme, a 0.75rem radius, Instrument Sans and a light-only policy. `TestTwoPanelsHaveTheirOwnUsersAndThemes` checks the users and themes. `TestResettingAForgottenPassword` runs the reset end to end on `mailtest`: request, mail, link, new password, sign-in. The German fixture is `examples/blog/lang/de.json`. `TestGermanTranslatesThePanel` checks the navigation, the browser strings, the flashed "Erstellt" and "Das Feld Titel ist erforderlich.", and `internal/validate` has the same check as a unit test. Dark mode is settled by `tungsten.HeadScript` in the root view before first paint, from meta tags the panel puts in the head and `localStorage['tungsten.appearance']`. `TestDarkModeIsSetBeforeThePageRenders` checks the server side. In the browser: the panel login with an intended redirect, the light choice surviving a reload, switching to German from the user menu, the writers' theme and font, collapsible groups, the badge, and the German 404 page inside the shell. Every M1–M4 framework string now comes from `lang/locales/en.json`, and labels take `lang.Text`. `tungstentest` gained `LoginPage`, `Login`, `Logout`, `PasswordRequest`, `PasswordReset`, `PasswordResetLink`, `Profile`, `WithLocale`, `SwitchLocale`, `Visit`, `Shared`, `Badges` and three navigation assertions. Deviations: error pages render through a panel middleware, not `Registrar.Errors`, because the kernel's error handlers run outside the Inertia middleware. A guest who opens an unknown URL under a panel now goes to the login page instead of getting a 404. The table's row Delete modal heading now names the record type ("Delete post"). The decisions are in ADR-009, ADR-010, ADR-012 and ADR-016, and in the subsystem docs.

**Dependencies:** M1. **Size:** L.

## M6: Relationships and uploads (size L)

### Scope

- `Select` relationships, searchable through `/-/options`, multiple and many-to-many (`Sync`).
- `CheckboxList` relationship.
- `Repeater` relationship through `RelationshipOf[C]`.
- Relationship columns and entries (`author.name`), eager loading, `t.Count` with `model:"count"`.
- Relation managers on edit and view pages (deferred tables), with attach/detach and associate/dissociate actions.
- Staged `FileUpload` (ADR-015): endpoint, tokens, move-on-save, cleanup schedule, image preview, reorder.

### Acceptance criteria

- A `Post` with `Tags` (many-to-many), `Comments` (has-many repeater and relation manager) and an `Author` (searchable belongs-to) round-trips correctly.
- Uploads survive a failed validation.
- Orphaned temporary files are removed by the scheduled task in tests (time travel).

**Dependencies:** M2, M3. **Size:** L.

**Status (2026-12-03): done.** The blog's posts have a searchable author select (admins only, searched on the server), a multiple tag select synced through `post_tag`, a cover `FileUpload`, and a comments repeater saved through `RelationshipOf[models.Comment]`. The list shows `author.name` (sortable, searchable), `tags.name` and `t.Count("comments")`, and the edit page has comments and tags relation managers (`examples/blog/admin/posts.go`). The blog's `TestAPostWithItsRelationsRoundTrips` saves all four and reads them back, `TestACoverSurvivesAFailedValidation` and `TestUploadsSurviveAFailedValidation` cover failed submits, and `TestStagedUploadsAreRemovedAfterADay` and `TestThePruneTaskDeletesOrphanedStagedFiles` run `schedule:run` after time travel. `TestTheOptionsEndpointIsAuthorized`, `TestTheUploadsEndpointValidatesAndAuthorizes` and `TestAForgedOrForeignTokenIsRefused` cover panel access, the page signature, hidden fields, forged and foreign tokens and claimed paths. `TestOptionsSearchReturnsOnlyRecordsTheScopeAllows` checks the posts resource's scope and `RelationshipQuery`. `tungstentest` gained `SearchOptions`, `Upload`, `DiscardUpload` and `Relation`. In the browser: the remote author search, chips, a staged cover preview moved to `covers/` on save, the relation tabs loading deferred, Attach offering only unattached tags, and a prefixed `tags_search`. No new dependency was added (S24). Deviations: the options endpoint is a JSON `POST`; relation managers are on edit pages only until M7; relation tables live at `data.tables.<name>`; the searchable select is built on `Popover`, not a combobox; relation sorting covers a single unscoped `belongs_to` only. The details are in ADR-006, ADR-011, ADR-015, `subsystems/forms.md` and `subsystems/resources-and-pages.md`.

## M7: Infolists, dashboard and widgets (size M)

### Scope

- View pages with infolists: every v1 entry type, the same layouts as forms.
- Dashboard page with a grid.
- `widget.Stats` (with sparkline), `widget.Chart` (line, bar, pie and doughnut through shadcn `chart`/Recharts), `widget.Table` and `widget.Custom`.
- Deferred widget loading and polling.
- Resource-page widgets (header and footer).

### Acceptance criteria

- The sample dashboard shows stats, two charts and a latest-posts table widget.
- Widgets load after first paint (deferred).
- Polling updates a stat without a full reload.

**Dependencies:** M4 (actions inside widgets and infolists). **Size:** M.

**Status (2026-12-03): done.** The blog's dashboard (`examples/blog/admin/dashboard.go`) has a polled stats widget with a sparkline, an area chart of posts per month, a doughnut of posts by status and a latest-posts table widget. The posts list has header stats. Posts and the kitchen sink have view pages, and categories show their infolist in the View modal (`examples/blog/admin/infolists.go`). The kitchen sink's infolist uses every v1 entry type, including a custom `app.rating-entry` React entry. `TestTheKitchenSinkViewUsesEveryEntryType` checks this. The blog's `TestTheDashboardShowsStatsChartsAndTheLatestPosts` checks that all four widgets are deferred, then loads them. `TestTheOverviewPollsWithoutReloadingThePage` reloads only the widget's prop, as the browser's poll does. The root `TestTheDashboardLoadsEachWidgetAfterThePage` (deferred groups, an eager widget and a rescued failing one), `TestAPolledWidgetReloadsItsOwnDataOnly`, `TestAWidgetTheUserMayNotSeeIsLeftOut` and `TestATableWidgetPagesWithItsOwnParameters` cover the protocol. `TestRelationManagersAreReadOnlyOnTheViewPage` sends a forged dissociate from a view page and gets a 403. `tungstentest` gained `View` (`ViewTester` with `AssertEntry`, `AssertEntryHidden`, `AssertEntryColor`, `AssertRepeatableCount` and `AssertRecordStateHidden`), `ActionTester.AssertEntry`, and `WidgetsTester` from `Dashboard()` and `Widgets()` (`LoadWidgets`, `ReloadWidget`, `AssertStat`, `AssertChartSeries`, `AssertTableRecords`, and more). `ViewAction` now opens the view page when there is one. Without one, it shows the infolist in a modal, and it falls back to the disabled form only for a resource without an infolist. Relation managers show on view pages, read-only. In the browser: the dashboard's skeletons gave way to the stats, both charts and the table; the Posts stat went from 42 to 43 on the next 10-second poll after a row was inserted, with no page reload; the post view page showed its entries, its comments and its read-only relation tabs; the kitchen sink showed its custom star entry. As in M3, tab switches had to go through a DOM click. **R12:** Recharts and the chart views are loaded with `React.lazy`. In the blog's production build the page chunk is 595.8 kB (186.8 kB gzipped), and Recharts is a separate 430.8 kB chunk (120.4 kB gzipped) that loads only when a chart or sparkline renders. Imported eagerly, the page chunk was 1,027.9 kB (307.4 kB gzipped). A radix-nova fixture with the `entries` and `widgets` items passes `tsc`. Deviations: view pages send no `data.record`, and custom entries get their raw state in props; table widget query keys use the prefix `<id>_`; `WithWidgets` takes a `PageKind`; there is one dashboard per panel. Not built yet: chart filters, `ExposeToWidgets`, the trend helper (S6) and Markdown rendering (S14, so the body renders as plain text). The details are in `subsystems/infolists.md`, `subsystems/widgets.md`, ADR-001, ADR-007, ADR-011 and ADR-016.

## M8: Extensibility, generators, upgrade tooling → v1.0-rc (size L)

### Scope

- `plugin.Plugin` and `panel.Registrar`.
- Render hooks in every shell slot.
- Custom pages with `AdminLayout` and `tungsten.Render`.
- Custom data sources (`data.Slice` and an HTTP-backed example).
- `make:tungsten-resource` from a model (go/ast plus `schema.Columns`), `make:tungsten-page`, `make:tungsten-widget`, `make:tungsten-panel` and `make:tungsten-user`.
- `tungsten:upgrade` with the lock file, diff export and agent prompt.
- `tungsten:doctor`: version, protocol, missing registry items, missing semantic tokens, custom keys.
- The registry published per version, with all `{style}` × base variants and the CI fixture matrix (three bases).
- The documentation site.

### Acceptance criteria

- An example plugin, shipping Go, registry items and a migration, installs into the sample app with two commands.
- `make:tungsten-resource Post` generates a resource that compiles and passes a generated smoke test.
- Upgrading the sample app from M7's version replaces pristine files and writes diffs for modified ones.
- CI is green on all three base fixtures.

**Dependencies:** M5, M6, M7. **Size:** L. **Release:** v1.0.0 after a release-candidate period.

**Status (2026-12-04): done, as v1.0.0-rc.1, with two of the four acceptance criteria met only in part.** Go, npm and the registry are at `1.0.0-rc.1`. Against the criteria:

- **Plugin in two commands: in part.** The example plugin installs with `go get` and `laravel tungsten:plugin`, but then needs three steps by hand, which the command prints (`plugincmd.go`): register its components in `resources/js/tungsten.tsx`, add it to the panel with `.Plugins(...)`, and run `laravel migrate`.
- **Generated resource compiles and passes its smoke test: met** (second half, `TestTheGeneratedResourceCompilesAndPassesItsSmokeTest`).
- **Upgrade from M7 replaces pristine files and diffs modified ones: met** (second half, `TestUpgradingFromM7ReplacesPristineFilesAndDiffsModifiedOnes` and a manual upgrade of a scratch copy).
- **CI green on all three base fixtures: not met as written.** There are two bases, base and radix: the aria base was rejected because 21 of its 43 files fail `tsc` (ADR-003). The matrix runs base-nova, radix-nova, base-maia and, since M12, base and radix with the opt-in items. Each passed when run locally through `scripts/fixture.sh`, but the workflow has never run on GitHub, so CI has never been green.

**First half** (ca6acfd). Built:

- **Plugins.** `plugin.Plugin` (an alias of `panel.Plugin`), `plugin.Booter`, `panel.Registrar` (resources, pages, widgets, navigation groups and items, user-menu items, render hooks, middleware, translations, `Plugin(id)`), `Panel.Plugins` and `PluginList`. Registration rebuilds from scratch on each `Check`, and `Boot` runs once per plugin ID before the panels are checked. Error pages stay in panel middleware; there is no `Registrar.Errors`.
- **Render hooks.** `hook.Name` for every slot in the doc except `HeadEnd` (use `head.Merge`), with resource, page-kind and route scopes, guests limited to the `auth.*` slots, and `HookSlot` in the registry's shell, page, table and modal files.
- **Custom pages.** `panel.Page(slug)` with a `Content`, `Form`/`Save`, `Component`, `Widgets` or `Handle` body, and `tungsten.Render` for a React page inside the shell (`AdminLayout`, `PageHeader`). The blog has one of each, under Examples.
- **Custom sources.** `resource.WithSource[T]`, `data.Slice`, `data.Capabilities` checked against `Table.Requires()` at startup, and an HTTP source in the blog (the links resource over `/api/demo/links`).
- **Dashboards.** More dashboards as widget pages, chart `Filter` (value checked on the server), and `Table.ExposeToWidgets` with `resource.QueryFor` and `resource.TableQuery`.
- **Plugin install.** `laravel tungsten:plugin @ns=url items...` and the example plugin `examples/plugins/announcements` (its own module: a resource, a banner hook, German strings, a migration through `Boot`, a registry with `banner.tsx` and `register.ts`). It installed into the blog with `go get` (here a `replace`) and `tungsten:plugin`, plus the registration edits and `laravel migrate` that the command lists. Plugin strings now reach the browser (`lang.ForBrowser`).
- **Testing.** `tungstentest/testuser`, `Page`, `PageForm`, the hook assertions and `FilterChart`. The tests are `plugins_test.go`, `sources_test.go`, `exposed_test.go` and `plugincmd_test.go` at the root, the plugin's own tests, and the blog's `pages_test.go` and dashboard tests.
- **Browser check.** The banner showed on resource and custom pages, with its Dismiss button labelled from the plugin's strings. The chart filter changed the URL and reloaded only that chart. The posts "Shown" stat went from 42 to 12 on the Published tab. The post board, Reports, About, links dashboard and settings pages rendered, and settings saved.

Deviations:

- Custom pages have no header actions yet. Their forms refuse live fields, uploads, actions and remote selects.
- A `tungsten.Render` page shows the shell's hooks but not `content.start` or `content.end`.
- `panel.Defaults` is not built.
- Typing through the browser tool did not reach inputs in this session, so form input was set through the DOM.

**Second half.** Built:

- **Generators.** `make:tungsten-resource`, `make:tungsten-page` (content, `--form`, `--react`), `make:tungsten-widget` (stats, `--chart`, `--table=Model`, `--react`), `make:tungsten-panel` and `make:tungsten-user` (`make.go`, `internal/gen`). The resource generator reads the model with `go/parser` and maps strings, text, numbers, bools, times, enums, JSON maps and lists, `belongs_to` and `belongs_to_many` to fields, columns, filters and entries; `--db` adds `schema.Columns` lengths. It writes a smoke test. No generator edits `bootstrap/app.go` (Q8); `--register` adds the resource to `admin/resources.go` through `go/ast`. Resources have no `Can`, so they are allow-by-default (Q3). `TestTheGeneratedResourceCompilesAndPassesItsSmokeTest` copies `testdata/genapp`, runs the panel, resource (`Post --register --view`), three page and four widget generators, wires the pages and widgets into the panel, then runs `go build`, `go vet` and `go test` on the copy, and the generated smoke test passes. That meets the second criterion.
- **`tungsten:upgrade`** (`upgrade.go`, `internal/udiff`). It classifies the lock's files as pristine, modified or missing, replaces pristine ones through `npx tungsten sync`, keeps modified ones and writes `<path>.diff`, `<path>.upstream` and `PROMPT.md` under `storage/framework/tungsten-upgrade/<version>/` (S21), leaves deleted files deleted unless `--restore`, rewrites the lock with the version, protocol and new hashes, and runs the doctor. `--dry-run` runs nothing; `--force` replaces named modified files. `TestUpgradingFromM7ReplacesPristineFilesAndDiffsModifiedOnes` builds the registry at f616355 and at the working tree, installs from the first, edits `shell.tsx` and deletes `widgets.tsx`, and upgrades: `page.tsx` and `table.tsx` become the new version, the shell keeps its edit with a diff that adds `HookSlot`, and the widgets file stays deleted. By hand, on a scratch copy of the blog with M7's files and lock and an edited shell, the upgrade against the registry served locally replaced `modals.tsx`, `page.tsx`, `table.tsx` and `widgets.tsx`, kept the shell with its diff, and `types:check` and `build` passed. That meets the third criterion. The blog itself was upgraded the same way and is now on `1.0.0-rc.1`.
- **`tungsten:doctor`** (`doctor.go`). Checks the Laravel for Go version against the tested range v0.1.1 to below v0.2.0 (R1), the lock's version and protocol, installed files, the core package version, the registry entry, semantic tokens, node types against the installed renderers, custom keys against `tungsten.tsx` and plugin files, and plugins. It runs no subprocess, so `--dry-run` paths never meet a shadcn prompt (U4). `--strict` fails on warnings. The panels are rendered for it through `panel.Any.Inventory`, `resource.Any.Nodes` and `schema.Inspect`.
- **Registry publishing.** `registry/build.mjs` builds `v<version>/<base>-<style>/` for the bases `base` and `radix` and all eight shadcn 4.24.0 styles (Q11), with `_headers` and an index (Q5). `registry/wrangler.toml` and `registry/deploy.sh` target Cloudflare Pages at `registry.tungsten-admin.dev`. Nothing was deployed.
- **CI.** `.github/workflows/ci.yml`: Go tests for the root, the blog and the plugin, Vitest and `tsc` for the core, the registry build, the docs site build (VitePress, which fails on dead links), and a fixture matrix (base-nova, radix-nova, base-maia) through `scripts/fixture.sh`. All three fixtures passed locally with the real installer. The workflow has not run on GitHub.
- **Documentation site.** `docs/site` (VitePress 1.6.4 and 19 pages: installation, panels, resources, forms, tables, actions, infolists, widgets, auth, theming, i18n, plugins, custom pages, custom components, data sources, testing, commands, upgrading), written from the code.
- **U16** is resolved by never calling another app command. **U29** was checked; `tungsten.dev` is taken, so the registry domain is `registry.tungsten-admin.dev`. Nothing was registered.

Deviations:

- **Two bases, not three.** shadcn's `aria` base uses react-aria-components APIs that `slot.tsx` cannot adapt; 21 of 43 files fail `tsc` (ADR-003). The fourth criterion is not met as written; at best it can become "green on both base fixtures", plus a second style, once the workflow runs on GitHub.
- `make:tungsten-resource` generates by default; `--empty` replaces the planned `--generate`.
- Upgrade diffs are computed in Go, not with `shadcn add --diff`, and the lock stores the new upstream hash instead of an `"upstream"` field.
- The doctor does not check the `password.reset` route, translation completeness or stock primitive drift, and there is no `/-/doctor` endpoint.
- `table.Custom` does not exist; custom table cells are not supported yet.

**Since ADR-018** the version follows Laravel for Go's: the release candidate became 0.2.0, on `go.laravel.com` v0.2.0, and "v1.0.0" below means the end of the release-candidate work, not a version number.

**What v1.0.0 still needs:** a release-candidate period with the generators and the upgrade used on real apps; real hosting (register the npm scope, push and tag the tungsten-registry and tungsten-core repositories (ADR-017: the registry is read from GitHub and needs no host), publish `@tungsten-admin/core`, and deploy the docs site); a green run of the CI workflow on GitHub, including the fixture matrix; and a release script that tags Go, npm and the registry together.

---

## After v1

| Milestone | Scope | Acceptance (summary) | Depends on | Size |
|---|---|---|---|---|
| **M9 Database notifications, import and export** | ADR-014 channel, table, bell (`Sheet`), live props or polling; queued bulk actions; `action.Export[T]` (CSV) and `action.Import[T]` with column mapping and failed-row CSV | An export of 100k rows completes via batches and notifies the user; an import reports failed rows | M8 | L |
| **M10 Tenancy** | `tenancy.New[U, Tn]`: route and domain modes, scoped sources, startup scoping check, tenant switcher, tenant-aware URLs, tenant registration and profile pages | A cross-tenant key in any endpoint returns 404; startup fails for an unscoped resource | M8 | L |
| **M11 MFA, registration, email verification** | TOTP, email codes, recovery codes (ADR-010 Part 3); registration page; verification through `auth.RequireVerifiedEmail` | Login with MFA required forces setup; recovery codes are single-use | M8 | M |
| **M12 Rich editors, builder, query builder filter, global search** | Tiptap rich editor and markdown and code editors (opt-in registry items), `Builder` field, `QueryBuilder` filter, global search (`Command` in `Dialog`, `/-/search`), table grouping, summaries and reorder | Each feature behind an opt-in registry item; the bundle for apps that don't use them is unchanged | M9 | XL |

**Status (2026-12-04): done.** In M9, `panel.DatabaseNotifications()` adds the bell: an unread count polled every 30 seconds (`NotificationPolling`), or a live prop with `LiveNotifications()`, and a `Sheet` that lists, reads, marks all read, deletes and pages back. `notify.Send`, `notify.SendTo` and the `tungsten` notification channel store notifications in `tungsten_notifications`. `t.ExportAction()`, `t.ExportBulkAction()`, `t.ImportAction()` and `BulkAction(...).Queued()` run as job batches recorded in one `tungsten_runs` table, re-resolve and re-authorize the action as the starting user in every job, and report through the bell. `TestAnExportOf100kRowsRunsInBatches` seeds 100,000 categories, exports them through 100 jobs on the sync queue, checks the batch row, the notification and every line of the downloaded CSV, and samples the heap during the run: it grew by about 1 MiB (the bound is 32 MiB). `TestAnImportReportsItsFailedRows` imports a file with a missing name, an existing and a repeated unique name and a missing slug, and checks the imported rows, the counts in the notification and the failed-rows CSV with its `Error` column. `TestTheBellListsOnlyTheSignedInUsersNotifications`, `TestAnExportsDownloadIsOnlyForTheUserWhoStartedIt` and `TestAQueuedRunIsAuthorizedAgainInItsJobs` cover the security rules. The blog's posts have Export, Import and "Send me a notification" header actions and an Export bulk action, checked in the browser with a real database queue worker: the toast, the polled count, the sheet, the download and mark all read. Deviations: one `tungsten_runs` table instead of `tungsten_exports` and `tungsten_imports`; the actions are `t.ExportAction`/`t.ImportAction` on the table rather than `action.Export[T]`/`action.Import[T]`; exports page by offset; queued actions are refused in relation managers and page headers, and queued bulk actions need the model source. Details are in ADR-014, ADR-007 and `subsystems/notifications.md`.

**Status (2026-12-04): done, except bulk selections.** The first acceptance criterion holds for every endpoint but one case: a bulk action's selection that names another tenant's keys does not answer 404. The scoped query silently drops those keys and the action runs on the rest. The second criterion is met. In M10, `panel.Tenancy(tenancy.New(tenancy.Config[U, Tn]{...}))` makes a panel tenant-aware, in route mode (`/app/{tenant}/...`) or domain mode (`{team}.example.com/app`). Scoping lives in `data.Models.query`, which every model lookup goes through, so lists, finds, bulk "all matching", exports, tab badges, relationship options, attach and associate candidates, relation managers and table widgets are scoped by the tenant's foreign key; create fills it, update can't change it, and custom sources are wrapped in `data.ScopeSource`. A resource whose type has no foreign key column and no `c.Tenancy` setting (`TenantColumn`, `TenantVia`, `TenantNone`) stops the app at startup (`TestAnUnscopedResourceStopsTheAppFromStarting`). `TestNoEndpointReachesAnotherTenantsRecords` runs `tungstentest.AssertCannotReach` over edit, view and header widgets, update, eval, options, uploads, action mount and run, a nested action stack, validate-step, relation managers and their actions, a `TenantVia` resource and a plugin resource: every request replayed in the other tenant answers 404; disabling the scope makes it fail. Other tests cover a non-member's 404, create setting the tenant, table and bulk actions, unique within a tenant, widgets and custom pages, queued exports and imports running in their tenant (and failing once the user leaves it), downloads, uploads under `tenants/<id>/`, the switcher, registration, the profile, domain mode and doctor's output. S18/U23: `model.Unique` and `model.Exists` take `Where` and `WhereGroup`, so no fallback rule was needed. The blog's `/app` has Acme and Globex teams, a scoped pitches resource, a shared posts resource, a switcher, `/app/new` and team settings; `/admin` has no tenancy. `make:tungsten-panel --tenant=Team` and `tungsten:doctor` know about tenancy. In the browser: the redirect to the remembered team, the switcher menu (opened through a DOM click, as in M3), switching teams, registering a team, team settings, and a 404 for another team's pitch. Deviations: page signatures don't carry the tenant (a replay meets the scoped lookup instead); bulk selections drop foreign keys instead of answering 404, as above; notifications stay per user; the switcher links to each tenant's dashboard; the searchable switcher is a popover with an input, not `cmdk`; the billing hook is not built. Details are in `subsystems/tenancy.md`, ADR-010, ADR-006, ADR-008, ADR-011 and ADR-016.

**Status (2026-12-04): done.** In M11, `panel.MFA(mfa.App(), mfa.Email(), mfa.Required())` adds two-factor sign-in, and `Registration()` and `EmailVerification()` add sign-up and verified addresses. TOTP is RFC 6238 in `mfa/totp.go`, tested against the RFC vectors, because `pquerna/otp` is not maintained (U13, S19); the QR code is SVG from `rsc.io/qr`. State is in the `tungsten_mfa` table (Q7): the secret encrypted with `crypt`, recovery codes as encrypted HMAC hashes (S25), the last used step for replay protection; email codes are hashed in the cache. A right password for a user with a method leaves them signed out with a pending sign-in until the code is right; every panel URL redirects to the challenge, and JSON requests get 401 (or 403 for a signed-in user who owes a code, the step-up case the single guard needs). Gates run authenticate, access, second factor, verification, then tenant resolution. Verification wraps `auth.RequireVerifiedEmail` and `auth.VerifyEmail`, with links signed to the panel's own route. Acceptance: `TestSigningInWithRequiredMFAForcesSetup` and `TestRecoveryCodesAreSingleUse` in the blog; other blog tests cover encryption at rest, the ±1 step window and replay, throttling, the pending sign-in reaching no page or endpoint, step-up, turning off with the password or a code, regenerating codes, email codes expiring and working once, registration validation and throttling, signed and expiring links, unverified users kept out, an email change, and `make:tungsten-user`. Mutating the replay and single-use checks makes those tests fail. The blog's `/admin` offers MFA and requires it of the seeded `mfa@example.com`; `/app` has registration and verification (log mailer locally, `mailtest` in tests) and German strings. In the browser: forced setup, the QR code, the code boxes, the recovery codes page, the challenge, a recovery code refused the second time, registration and following the logged verification link. Deviations: no provider interface (two fixed methods); codes are HMAC-hashed, not bcrypt; `mfa.UserStore` is not built. Details are in `subsystems/auth-and-mfa.md`, ADR-010, ADR-011 and ADR-016.

**Status (2026-12-04): done, except that the bundle without the items grew.** Every feature is behind an opt-in item, as the first criterion asks. The second asks for an unchanged bundle in apps that don't use them; it is not unchanged. The blog's tungsten chunk without the items grew by about 1.9 kB in the first half (base HTML rendering, prose styles and the missing-item note) and 1.7 kB in the second (the part lookup in `table.tsx` and the shell, and the core's group and reorder state): 3.6 kB in all, 1.3 kB gzipped. None of that is editor, query builder, grouping, summary, reorder or search code. The figures follow. First half: `form.RichEditor` (Tiptap 3), `form.MarkdownEditor` (a textarea with a toolbar and a preview tab), `form.CodeEditor` (CodeMirror 6, twelve languages) and `form.Builder` (blocks with their own schemas, added from a menu, moved, cloned, collapsed). Each UI is an opt-in registry item (`rich-editor`, `markdown-editor`, `code-editor`, `builder`) that plain `tungsten:install` leaves out; `laravel tungsten:install --with rich-editor,builder` adds them, the lock records them in `items`, and later installs and `tungsten:upgrade` keep them. An item adds a module to `components/tungsten/extras/` that `renderers.tsx` picks up with `import.meta.glob`, and loads its library with `React.lazy`. A node whose item is missing renders a note naming the `--with` command, and `tungsten:doctor` reports the items a panel needs and lacks. On the server, rich editor HTML is sanitized with `bluemonday` (package `richtext`) when the state is dehydrated for saving, at any depth, and when a record's state is loaded into a form; `entry.Text(...).HTML()`/`.Markdown()` and `t.Text(...).HTML()`/`.Markdown()` render sanitized HTML (`goldmark` for Markdown), which closes S14. Rich editor lengths count text, not markup. The builder reuses the repeater's machinery: item scopes (`content.N.data`), concrete validation paths, conditions and live fields inside a block, renumbering on move; block fields get their own IDs. Root tests: `content_test.go` (sanitizing before saving and rendering, lengths, JSON, builder validation, unknown and too many blocks, conditions and live fields, IDs, schema checks) and `optin_test.go` (install `--with`, the lock, upgrade, doctor). The blog's post body is now a markdown editor rendered on the view page, and the kitchen sink has a "Content" step with a rich editor, a JSON code editor and a four-block builder (`tests/feature/content_test.go`). `tungstentest` gained `FillEditor`, `AddBlock`, `MoveItem`, `AssertEntryHTML` and `AssertCellHTML`. **Bundle:** the blog without the items, against a6d2bb4: the tungsten chunk is 626.73 kB (196.14 kB gzipped), was 624.81 kB (195.40 kB), with the same chunk list; a fresh base-nova fixture's page chunk is 623.63 kB (195.20 kB), was 621.77 kB (194.47 kB). The 1.9 kB is the base HTML rendering (prose styles) and the missing-item note; none of the editors' code is in it. With all four items the eager JS is 641.2 kB (199.9 kB gzipped); Tiptap (403.8 kB), the Markdown preview (164.5 kB) and CodeMirror (95.2 kB plus a 309.9 kB core and one chunk per language) load only where they render. A radix-nova fixture with all four items passes `tsc` and the build; CI runs that fixture on both bases. In the browser: the markdown toolbar and preview, the server-rendered body, the rich editor's bold, CodeMirror with bracket closing and Go highlighting, adding, labelling and moving blocks, and the saved values; a list page fetched no editor chunk. Deviations: the builder has no drag and drop (buttons, as the repeater); the rich editor has no images, tables or mentions; the markdown preview renders in the browser (react-markdown, HTML skipped) while saved Markdown renders on the server. **Second half:** `t.QueryBuilderFilter` (text, number, date, boolean, select and relationship constraints, negation, nested groups; the JSON tree in `filters[name]` is checked rule by rule on the server and anything undeclared is 400), table grouping (`t.Groups`, `DefaultGroup`, `Date()`, collapsible group headings with full counts), summaries (`Sum`, `Average`, `Count`, `Range`, computed in SQL for all matching records, the page and each group; custom sources need `data.Summarizer`), drag reorder (`t.Reorderable(column)`, a new `Reorder` ability, `POST /-/reorder`, one transaction that reuses the rows' positions, refused for a searched, filtered, sorted or grouped view) and global search (`panel.GlobalSearch()`, `Config.GlobalSearch`, Cmd/Ctrl+K, `GET /-/search` answering only resources the user may list, through the scoped query and tenant, at most `GlobalSearchLimit` per resource). Each UI is an opt-in item: `query-builder`, `table-grouping`, `table-summaries`, `table-reorder` (dnd-kit 6.3.1, lazy) and `global-search` (cmdk 1.1.1, lazy); the topbar search button shows only when the panel enables it and the item is installed. Root tests: `tablefeatures_test.go` (query builder parsing, forged trees, relationship and belongs_to rules, groups across pages, summaries, reorder authorization, scope, forged keys and refused views, global search authorization, limits and URLs) and new global search and reorder cases in `TestNoEndpointReachesAnotherTenantsRecords`. `tungstentest` gained `QueryBuilder` with `Rule`/`Not`/`All`/`Any`, `GroupBy`, the group and summary asserts, `StartReordering`, `Reorder`, `ReorderKeys` and `GlobalSearch`. The blog's posts have an "Advanced" query builder, grouping by status, published day and author, and summaries on views; categories reorder by `sort_order`; global search covers posts, tags and authors (new `TagResource` and `AuthorResource`), with German strings (`tests/feature/table_features_test.go`). **Bundle (second half):** the blog without the items, against 69ed602: the tungsten chunk is 628.39 kB (196.68 kB gzipped), was 626.73 kB (196.14 kB), with the same chunk list; a fresh base-nova fixture's page chunk is 625.34 kB (195.79 kB), was 623.63 kB (195.19 kB). The 1.7 kB is the part lookup in `table.tsx` and the shell, and the core's group and reorder state; no query builder, grouping, summary, reorder or search UI is in it. The page's eager JS without items is 990.1 kB (307.1 kB gzipped), was 988.4 kB (306.6 kB); with all nine items it is 1020.0 kB (316.1 kB), against 1002.9 kB (310.5 kB) with the first four at 69ed602. dnd-kit (46.5 kB) and cmdk (52.9 kB) load only while reordering or searching. A radix-nova fixture with all nine items passes `tsc` and the build. In the browser: a two-level query builder rule and its chip, grouping, flipping the group order and collapsing, page and total summaries, Cmd+K search with grouped results and details, and a keyboard drag that saved the new category order. Decisions: LIKE values were not escaped (as the table search); review fix b466673 escapes them in every search; `MaxDepth` defaults to 1; page summaries show only when there is more than one page; custom sources' group counts are unknown (-1); a reorder key outside the scope is 404; relation managers can't be reorderable; a group's summaries show on each page that holds the group. Details are in `subsystems/tables.md`, `subsystems/navigation.md`, ADR-003, ADR-006 and ADR-011.

---

## Known gaps after M12

Everything the status paragraphs above record as deferred, unbuilt or unmet, and still open after M12, in one place.

**Release**

- CI has never run on GitHub, so no fixture is green there (M8). The matrix has two bases, not three: the aria base was rejected (ADR-003).
- No hosting: the npm scope is not registered, the tungsten-registry and tungsten-core repositories are not pushed or tagged, the docs site is not deployed, and `@tungsten-admin/core` is not published (M8). Since ADR-017 the registry needs no host or domain.
- No release script that tags Go, npm and the registry together, and no release-candidate period on real apps yet (M8).

**Unmet or partly met acceptance criteria**

- A plugin needs three hand steps after its two install commands: registering its components in `tungsten.tsx`, `.Plugins(...)` on the panel, and `laravel migrate` (M8).
- A bulk action's selection with another tenant's keys drops them and answers 200 instead of 404 (M10).
- The bundle for apps without the M12 items grew by about 3.6 kB (1.3 kB gzipped) of base display code (M12).

**Not built**

- Actions: the `BeforeFill`, `AfterFill`, `BeforeValidate`, `AfterValidate`, `Before` and `After` hooks, `c.Replace` chaining, action arguments, "create another" (M4).
- Relation sorting beyond a single unscoped `belongs_to` (M6).
- The widget trend helper (S6) (M7).
- Custom pages: header actions; live fields, uploads, actions and remote selects in their forms; the `content.start` and `content.end` hooks on a `tungsten.Render` page (M8).
- `panel.Defaults` and `table.Custom` (custom table cells) (M8).
- Doctor checks for the `password.reset` route, translation completeness and stock primitive drift, and a `/-/doctor` endpoint (M8).
- Queued actions in relation managers and page headers, and queued bulk actions on custom sources; exports page by offset, not by key (M9).
- The tenancy billing hook. Notifications are per user and panel, not per tenant (M10).
- An MFA provider interface (there are two fixed methods) and `mfa.UserStore` (M11).
- Drag and drop in the builder (buttons only), and images, tables and mentions in the rich editor (M12).
- Group counts for custom sources, which report -1 (M12).

**Refactoring candidates** (left out of the 2026-12-04 cleanup as too large for it)

- Split `wire/wire.go` (about 1,800 lines) and the `Panel[U]` type, whose methods span most of the panel package.
- Replace the type switches over action kinds (`*action.Action`, `*action.RecordAction[T]`, `*action.BulkAction[T]`) in the resource package with methods on the actions.
- Reconsider the functional-options style of some constructors (such as `panel.MFA(mfa.App(), ...)`) against the fluent builders used elsewhere.
