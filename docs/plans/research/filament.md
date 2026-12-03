# Filament research (for a Go + Inertia + React/shadcn port)

- **Version studied:** Filament **v5.x** (latest tag `v5.12.4`; branch `5.x`). The repo's *default* branch is still `4.x` (latest `v4.17.4`), and both lines are maintained side by side. v5 is functionally the v4 architecture (unified Schemas package, MFA, nested resources, etc.) moved onto **Livewire 4** (`filament/support` requires `livewire/livewire:^4.4.9`). v5 adds JavaScript-framework renderers for custom fields, components and widgets (React/Vue/Svelte). Unless marked "(v5)", everything below also applies to v4.
- **Sources:**
  - Docs markdown from the monorepo on branch `5.x`: `docs/**` and `packages/*/docs/**`. These are the same pages as https://filamentphp.com/docs/5.x.
  - `docs/utility-injection.json`, the machine-readable list of closure-injection parameters.
  - PHP sources read via `gh api repos/filamentphp/filament/contents/<path>?ref=5.x`.
  - DeepWiki https://deepwiki.com/filamentphp/filament, for structure only. Its answer on the state round-trip was hedged, so it is cited only as context.
  - Citations below are repo paths on `5.x`, with the `packages/` prefix abbreviated as `p/`.
- **Scope:** concepts, inventories, lifecycles and extension points. Blade, Alpine and Livewire mechanics are only noted where the port must redesign them.

---

## 1. Version, package layout, dependencies

Source: `p/*/composer.json` and the root `composer.json` on `5.x`; DeepWiki §1.1.

| Composer package | Dir | Purpose | Depends on (Filament-internal) |
|---|---|---|---|
| `filament/support` | `support` | Base: closure evaluation (`EvaluatesClosures`), colors, icons, assets, `FilamentView` render hooks, Blade UI components, console `filament:*` commands, rate limiting, HTML sanitizer | – (Livewire 4, blade-heroicons, eloquent-power-joins, flysystem, symfony/html-sanitizer, nette/php-generator) |
| `filament/schemas` | `schemas` | **Unified component model**: `Schema`, `Component`, layout components (Section/Tabs/Wizard/Grid/Flex/Fieldset/Group…), primes (Text/Icon/Image/UnorderedList), `Get`/`Set`, state casts | actions, support |
| `filament/actions` | `actions` | `Action`, `ActionGroup`, `BulkAction`, prebuilt CRUD actions, Import/Export (league/csv, openspout) | forms, infolists, notifications, support |
| `filament/forms` | `forms` | Form fields (`Field` subclasses), validation, relationship-saving fields, TipTap rich editor | actions, schemas, support |
| `filament/infolists` | `infolists` | Read-only entries (`Entry` subclasses) | actions, schemas, support |
| `filament/tables` | `tables` | `Table`, columns, filters, summaries, grouping, bulk selection | actions, forms, query-builder, support |
| `filament/query-builder` | `query-builder` | Advanced rule-tree filter (constraints + operators) | actions, forms, schemas, support |
| `filament/notifications` | `notifications` | Flash, database and broadcast notifications | actions, support |
| `filament/widgets` | `widgets` | Widget base, StatsOverview, Chart (Chart.js), Table widget | schemas, support |
| `filament/filament` | `panels` | **Panel builder**: Panel config, resources, pages, navigation, auth, MFA (pragmarx/google2fa, chillerlan/php-qrcode), tenancy, dashboard | all of the above |
| `filament/spatie-laravel-media-library-plugin` | | `SpatieMediaLibraryFileUpload`, `…ImageColumn`, `…ImageEntry`, rich-editor attachment provider | support |
| `filament/spatie-laravel-settings-plugin` | | `SettingsPage` and `make:filament-settings-page` | filament |
| `filament/spatie-laravel-tags-plugin` | | `SpatieTagsInput`, `SpatieTagsColumn`, `SpatieTagsEntry` | support |
| `filament/spatie-laravel-google-fonts-plugin` | | `SpatieGoogleFontProvider` | filament |
| `filament/spark-billing-provider` | | `SparkBillingProvider` (tenant billing) | filament |
| `filament/upgrade` | `upgrade` | Rector-based automated upgrade script | – |

- Layering, bottom to top: **support → schemas ⇄ actions → forms / infolists → tables / query-builder / notifications / widgets → panels**.
  - Schemas and actions are mutually dependent. Actions live inside schemas, and action modals render schemas.
  - The packages can be used standalone in any Livewire component; `filament:install --scaffold` sets that up.
- Deprecated aliases still shipped:
  - `BadgeColumn` → `TextColumn::badge()`
  - `BooleanColumn` → `IconColumn::boolean()`
  - `TagsColumn` → `TextColumn`
  - `MultiSelect` → `Select::multiple()`
  - `Placeholder` → `TextEntry::state()`
  - `ButtonAction` → `Action::button()`
  - `MultiSelectFilter` → `SelectFilter::multiple()`
  - Source: `@deprecated` docblocks in the respective files.

## 2. Panels

Sources: `docs/05-panel-configuration.md`, `p/panels/src/Panel.php`, `p/panels/src/Panel/Concerns/*.php`, `p/panels/src/Commands/FileGenerators/PanelProviderClassGenerator.php`.

- A **panel** is a `Panel` object configured in a `PanelProvider` (a Laravel service provider) via `panel(Panel $panel): Panel`.
- Multiple panels are allowed. Each has its own id, path/domain, resources, pages, widgets, plugins, auth and theme.
  - Exactly one is `->default()`.
  - `Filament::getCurrentPanel()` / `filament()` resolve the *current panel*. A middleware sets it per request.
  - `bootUsing(fn (Panel $panel) => …)` runs only for the current panel.
  - Plugins' `boot()` also only runs for the current panel.
- Default generated provider for `admin`:
  - `->default()->id('admin')->path('admin')->login()->colors(['primary' => Color::Amber])`
  - discovery: `discoverResources(in, for)`, `discoverPages(...)`, `pages([Dashboard::class])`, `discoverWidgets(...)`, `widgets([AccountWidget, FilamentInfoWidget])`
  - `->middleware([...])`: EncryptCookies, AddQueuedCookiesToResponse, StartSession, AuthenticateSession, ShareErrorsFromSession, VerifyCsrfToken / PreventRequestForgery, SubstituteBindings, DisableBladeIconComponents, DispatchServingFilamentEvent
  - `->authMiddleware([Authenticate::class])`

**Configuration surface**, by concern. Getter methods are omitted.

| Concern | Methods |
|---|---|
| Identity/routing (`HasId`, `HasRoutes`) | `id`, `path` (may be `''`), `domain`, `domains`, `homeUrl`, `routes`, `authenticatedRoutes`, `tenantRoutes`, `authenticatedTenantRoutes` |
| Components (`HasComponents`) | `resources`, `pages`, `widgets`, `livewireComponents`, `discoverResources/Pages/Clusters/Widgets/LivewireComponents/Components(in:, for:)`, `cacheComponents`, `readOnlyRelationManagersOnResourceViewPagesByDefault`, `resourceCreatePageRedirect('index'\|'view'\|'edit')`, `resourceEditPageRedirect(...)` |
| Auth (`HasAuth`) | `login`, `registration`, `passwordReset`, `emailVerification`, `emailChangeVerification`, `profile(page, isSimple)`, `simpleProfilePage`, `authGuard`, `authPasswordBroker`, `revealablePasswords`, `multiFactorAuthentication([...providers], isRequired:)`, `requiresEmailVerification`, `strictAuthorization`, plus many `*RouteSlug` / `*RoutePrefix` customizers |
| Middleware (`HasMiddleware`) | `middleware(array, isPersistent)`, `authMiddleware(array, isPersistent)`, `tenantMiddleware(array, isPersistent)`, `persistentMiddleware`. "Persistent" means the middleware also runs on Livewire update requests, not just the first page load |
| Branding | `brandName`, `brandLogo`, `darkModeBrandLogo`, `brandLogoHeight`, `favicon`, `colors([...])`, `font(family, url, provider)`, `monoFont`, `serifFont`, `icons([...alias => icon])`, `defaultAvatarProvider` |
| Theme / dark mode | `viteTheme(path)`, `theme(...)`, `darkMode(bool, isForced)`, `defaultThemeMode(ThemeMode)`, `themeSwitcher(bool)` |
| Layout | `maxContentWidth(Width)`, `simplePageMaxContentWidth`, `topNavigation()`, `topbar(bool)`, `sidebarCollapsibleOnDesktop()`, `sidebarFullyCollapsibleOnDesktop()`, `collapsibleNavigationGroups(bool)`, `sidebarWidth`, `collapsedSidebarWidth`, `subNavigationPosition(Start\|End\|Top)`, `breadcrumbs(bool)`, `sidebarLivewireComponent`, `topbarLivewireComponent` |
| Navigation | `navigation(bool\|Closure(NavigationBuilder))`, `navigationGroups([...])`, `navigationItems([...])` |
| User menu | `userMenu(bool, position)`, `userMenuItems([...Action or arrays of Actions for groups; keyed 'profile', 'logout'])` |
| Global search | `globalSearch(bool\|ProviderClass, position)`, `globalSearchKeyBindings(['mod+k'])`, `globalSearchDebounce('500ms')`, `globalSearchFieldSuffix`, `globalSearchFieldKeyBindingSuffix`, `globalSearchResourceOptIn` |
| Notifications | `databaseNotifications(bool, livewireComponent, isLazy, position)`, `databaseNotificationsPolling(...)` / `databaseNotificationsPollingInterval('30s'\|null)`, `broadcasting(bool)` |
| Tenancy (`HasTenancy`) | `tenant(Model::class, slugAttribute:, ownershipRelationship:)`, `tenantRoutePrefix`, `tenantDomain('{tenant:slug}.example.com')`, `tenantRegistration(Page)`, `tenantProfile(Page)`, `tenantBillingProvider`, `tenantBillingRouteSlug`, `requiresTenantSubscription`, `tenantMenu(bool)`, `tenantMenuItems`, `tenantSwitcher(bool)`, `searchableTenantMenu`, `resolveTenantUsing` |
| Plugins / hooks / assets | `plugin(Plugin)`, `plugins([...])`, `renderHook(name, fn, scopes)`, `assets([Css, Js, ...])` |
| Behaviour | `spa(bool, hasPrefetching:)`, `spaUrlExceptions([...wildcards])`, `unsavedChangesAlerts()`, `databaseTransactions()`, `errorNotifications(bool)`, `registerErrorNotification(title, body, statusCode)`, `hiddenErrorNotification(403)`, `disabledErrorNotification(503)`, `bootUsing(fn)` |

- **Strict authorization:** `strictAuthorization()` throws if a model policy or policy method is missing. By default, missing policies **allow** access.
- **SPA mode:** `spa()` uses Livewire `wire:navigate`. The port's equivalent is Inertia client navigation, which it gets for free.

## 3. Navigation

Sources: `docs/06-navigation/*.md`, `docs/03-resources/01-overview.md`, `docs/03-resources/10-global-search.md`, `p/panels/src/Resources/Resource/Concerns/HasNavigation.php`.

- **Items** are generated automatically from resources, pages and clusters. Each class controls its item via static props or methods:
  - `$navigationIcon`, `$activeNavigationIcon` (icon swaps when active)
  - `$navigationLabel` (HTML allowed via `Htmlable`)
  - `$navigationGroup` (string or `UnitEnum`)
  - `$navigationParentItem` (nest under another item)
  - `$navigationSort`
  - `getNavigationBadge()`, `getNavigationBadgeColor()`, `getNavigationBadgeTooltip()` (also `$navigationBadgeTooltip`)
  - `shouldRegisterNavigation()` / `$shouldRegisterNavigation`
  - `canAccess()` hides the item and also blocks the page
  - `getNavigationUrl()`, `getNavigationItemActiveRoutePattern()`
- **Custom items:** `NavigationItem::make(label)->url()->icon()->activeIcon()->group()->sort()->badge()->isActiveWhen(fn)->visible()/hidden()`, passed to `navigationItems()`.
- **Groups:**
  - `NavigationGroup::make(label)->icon()->collapsible(bool)->extraSidebarAttributes()/extraTopbarAttributes()`. Group order follows registration order in `navigationGroups()`.
  - Groups can be registered from an enum implementing `HasLabel` / `HasIcon`.
  - Collapsed state persists client-side.
  - In a collapsible-on-desktop sidebar, groups render as dropdowns.
- **Full override:** `navigation(fn (NavigationBuilder $b) => $b->items([...])->groups([...]))`. `navigation(false)` disables navigation entirely.
- **Top navigation:** `topNavigation()` moves the sidebar into a topbar. You can also replace the sidebar or topbar Livewire component.
- **Clusters** (`Cluster` class; `make:filament-cluster`; `discoverClusters()`):
  - A cluster groups resources and pages under one navigation item.
  - A resource or page joins a cluster by setting `$cluster = SettingsCluster::class`.
  - The cluster renders **sub-navigation** between its members, adds a cluster breadcrumb (`$clusterBreadcrumb` / `getClusterBreadcrumb()`), and has a `$subNavigationPosition`.
  - Sub-navigation can be removed per cluster.
- **Record sub-navigation:**
  - The resource defines `getRecordSubNavigation(Page $page)` returning `$page->generateNavigationItems([ViewX::class, EditX::class, EditXContact::class, ManageXAddresses::class])`.
  - This gives tabs or a sidebar between the "single record" pages.
  - Position is `SubNavigationPosition::Start|End|Top`, set per page, per resource, per cluster or per panel.
- **Breadcrumbs:**
  - Auto-generated from the resource and page hierarchy: resource label, record title, page breadcrumb.
  - Customize with `$breadcrumb` / `getBreadcrumb()` and `getBreadcrumbs()` on a custom page.
  - Disable panel-wide with `breadcrumbs(false)`.
  - The docs have an "including the navigation hierarchy in breadcrumbs" section.
- **User menu:**
  - Items are **Actions** (`Action::make('settings')->url()->icon()`).
  - An array of arrays renders divided groups.
  - Keys `'profile'` and `'logout'` accept a `fn (Action $a) => $a->label(...)` to customize the built-ins.
  - `postToUrl()` makes an item send a POST.
  - The menu can move to the sidebar (`userMenu(position:)`) or be disabled.
- **Global search** (resources only):
  - Enabled automatically when a resource sets `$recordTitleAttribute`.
  - Searchable attributes come from `getGloballySearchableAttributes()` (dot notation for relations).
  - Each result has a title (`getGlobalSearchResultTitle`, may be `Htmlable`), details (`getGlobalSearchResultDetails(): array<label, value>`), a URL (`getGlobalSearchResultUrl`) and actions (`getGlobalSearchResultActions`).
  - Default result URL: the View page if it exists and is permitted, else Edit, else a List page URL that opens the `view` or `edit` *table action*.
  - Eager loading via `getGlobalSearchEloquentQuery()`.
  - Up to 50 results per resource (`$globalSearchResultsLimit`). Resources are ordered by `$globalSearchSort`, otherwise alphabetically.
  - Search terms are split on spaces unless `$shouldSplitGlobalSearchTerms = false`.
  - Panel options: key bindings (`globalSearchKeyBindings(['command+k','ctrl+k'])`), debounce, suffix, position (topbar or sidebar), opt-in mode (`$isGloballySearchable`), or a custom `GlobalSearchProvider`.
  - Nested-resource records are excluded by default.
  - Result actions can open a URL or dispatch a Livewire event (the port needs its own equivalent).

## 4. Resources and pages

Sources: `docs/03-resources/*.md`, `p/panels/src/Resources/Resource.php`, `Resource/Concerns/*.php`, `Resources/Pages/*.php`.

### Resource class surface

Statics, by concern:

- **Model:** `$model`, `getModel()`, `$modelLabel`, `$pluralModelLabel`, `getModelLabel()`, `$hasTitleCaseModelLabel`, `$recordTitleAttribute`, `getRecordTitle($record)`, `$slug`, `getSlug()`, `$recordRouteKeyName`.
- **Schemas:**
  - `form(Schema $schema): Schema`
  - `infolist(Schema $schema): Schema`
  - `table(Table $table): Table`
  - `configureTable()`
  - Recommended structure: separate `XForm::configure($schema)`, `XInfolist`, `XTable` classes (`docs/03-resources/13-code-quality-tips.md`).
- **Pages and relations:**
  - `getPages()` returns `['index' => ListX::route('/'), 'create' => CreateX::route('/create'), 'view' => ViewX::route('/{record}'), 'edit' => EditX::route('/{record}/edit')]`.
  - `getRelations()` returns relation manager classes, or `RelationGroup::make(label, [...])`.
  - `getWidgets()` returns the resource's widgets.
- **Queries:**
  - `getEloquentQuery()` is the base for every page, the table and record binding. Use `withoutGlobalScopes([...])` to drop specific scopes; calling it with no arguments also drops tenancy.
  - Also `getRecordRouteBindingEloquentQuery()`, `resolveRecordRouteBinding()` and the global-search query.
- **URLs:**
  - `getUrl('edit', ['record' => $r], panel:, tenant:, configuration:)`, `getIndexUrl()`.
  - To link into a modal action: `getUrl(parameters: ['tableAction' => 'view', 'tableActionRecord' => $id])`.
- **Navigation:** see §3. Also `$cluster`, `$subNavigationPosition`, `getRecordSubNavigation()`.
- **Tenancy:** `$isScopedToTenant`, `$tenantOwnershipRelationshipName`, `$tenantRelationshipName`, `isTenantSubscriptionRequired()`.
- **Nesting (v4+):** `$parentResource`, `getParentResourceRegistration()` (`ParentResourceRegistration` with `relationship()` and `inverseRelationship()`).
- **Configurable resources (v4+):** `$configurationClass` extends `ResourceConfiguration`. Register as `XResource::make('active')->...`. Each configuration gets its own routes, nav item and slug (`/orders/active`). At runtime use `static::getConfiguration()`. Source: `docs/11-plugins/05-configurable-resources-and-pages.md`.

### Authorization (model policies)

| Policy method | Gates |
|---|---|
| `viewAny` | navigation item, every page of the resource, relation-manager visibility (related model) |
| `create` | Create page, `CreateAction` |
| `update` | Edit page, `EditAction` |
| `view` | View page, `ViewAction` |
| `delete` / `deleteAny` | `DeleteAction` / `DeleteBulkAction` (bulk uses `*Any` unless `authorizeIndividualRecords()`) |
| `forceDelete` / `forceDeleteAny` | force-delete actions |
| `restore` / `restoreAny` | restore actions |
| `reorder` | table reordering |
| `replicate` | `ReplicateAction` (from `HasAuthorization::canReplicate`) |

- Missing policy or method means **allow**, unless `strictAuthorization()` is on.
- `$shouldSkipAuthorization` bypasses all policy checks.
- `viewAny` does **not** filter table rows. Scope queries yourself.
- On every Livewire request the page's `$record` is re-queried through the resource query and authorization is re-run.
- Attach, detach, associate and dissociate actions only check `isReadOnly()`, not policies.
- Source: `docs/03-resources/01-overview.md#authorization`, `docs/09-advanced/06-security.md`.

### Page types

| Class | Role |
|---|---|
| `ListRecords` | Index table. `getTabs()` returns `Tab::make()->modifyQueryUsing()->badge()->icon()` filter tabs. `getHeaderActions()` (usually `CreateAction`). URL-persisted props: `filters`, `search`, `sort`, `grouping`, `reordering`, `tab` (plus Livewire `page`) |
| `CreateRecord` | Full-page create form. Optional wizard (`HasWizard`, `getSteps()`, `hasSkippableSteps()`). `canCreateAnother()` |
| `EditRecord` | Full-page edit form plus relation managers. `getHeaderActions()` (View/Delete…). `getFormActions()` (save, cancel) |
| `ViewRecord` | Infolist, or a disabled form if there is no infolist. Relation managers in read-only mode |
| `ManageRecords` | "Simple" resource (`--simple`): a List page with create, edit and view in modals. No relation managers |
| `ManageRelatedRecords` | A **relation page**: a full page managing one relationship of the owner record. Can be added to record sub-navigation |
| `Resources\Pages\Page` | Custom resource page. `use InteractsWithRecord` + `$this->resolveRecord($record)` in `mount()` for record pages |
| `Pages\Page` | Custom panel page (any content; header actions, header and footer widgets, sub-navigation) |
| `Dashboard` | Widget grid page (see §10) |
| `SimplePage` | Centered card layout (auth pages) |

- Every page has a **`content(Schema $schema)`**. For example, a List page's content is `[tabsComponent, RenderHook(TABLE_BEFORE), EmbeddedTable::make(), RenderHook(TABLE_AFTER)]`. Edit page content embeds `getFormContentComponent()`, relation manager tabs and so on.
- Page layout is therefore itself a schema that you can reorder.
- Other page-level members: `getHeaderActions()`, `getHeaderWidgets()` and `getFooterWidgets()` (with `getHeaderWidgetsColumns()`), `$title` / `getTitle()`, `getHeading()`, `getSubheading()`, `$maxContentWidth`, `getExtraBodyAttributes()`, `$view` override.
- `?action=name` in the URL opens a page action on load.

### Page lifecycle hooks

- **Create** (`CreateRecord::create(bool $another)`, read from source):
  1. `authorizeAccess()`
  2. begin DB transaction (if enabled)
  3. `beforeValidate`
  4. `$data = form->getState()` (validate + dehydrate)
  5. `afterValidate`
  6. `mutateFormDataBeforeCreate($data)`
  7. `beforeCreate`
  8. `handleRecordCreation($data)` (default: `new Model($data)`, associate tenant and parent, `save()`)
  9. `form->model($record)->saveRelationships()`
  10. `afterCreate`
  11. events `RecordCreated` and `RecordSaved`
  12. commit
  13. `getCreatedNotification()?->send()` (customize via `getCreatedNotificationTitle()`)
  14. redirect to `getRedirectUrl()`. Default is the panel's `resourceCreatePageRedirect`, normally view or edit if they exist, else index.
  - With "create another", the form is re-filled with defaults and `preserveFormDataWhenCreatingAnother($data)` decides which fields to keep.
  - `$this->halt()` in any hook aborts quietly. A `Halt` may roll back or commit.
- **Edit** (`EditRecord`):
  - `mount` → `fillForm()`: `beforeFill`, then `mutateFormDataBeforeFill($record->attributesToArray())`, then `form->fill($data)`, then `afterFill`. Relationship fields load themselves.
  - `save()`:
    1. `authorizeAccess`
    2. transaction
    3. `beforeValidate`
    4. `form->getState(afterValidate: { afterValidate; beforeSave })`
    5. `mutateFormDataBeforeSave($data)`
    6. `handleRecordUpdate($record, $data)` (default `$record->update($data)`)
    7. relationships saved
    8. `afterSave`
    9. events `RecordUpdated` and `RecordSaved`
    10. commit
    11. `getSavedNotification()`
    12. optional redirect (`getRedirectUrl()`; by default the edit page stays put)
  - `refreshFormData(['status'])` re-pulls attributes from the DB.
  - `saveFormComponentOnly($component)` saves one section independently.
- **View:** `beforeFill`, `afterFill`, `mutateFormDataBeforeFill`.
- Hooks can also be defined in traits.
- Source: `p/panels/src/Resources/Pages/CreateRecord.php`, `EditRecord.php`, `docs/03-resources/03..05`.

### Relation managers

Source: `docs/03-resources/07-managing-relationships.md`.

- A `RelationManager` class (`make:filament-relation-manager Resource relationship titleAttr [--attach|--associate|--soft-deletes|--view]`) declares `$relationship` and `$recordTitleAttribute`, plus `form()`, `infolist()` and `table()`.
- It is an embedded Livewire table component on the Edit or View page.
- Rendered as tabs. Tabs can be combined with the form as a "content tab" (`hasCombinedRelationManagerTabsWithContent()`, `ContentTabPosition`).
- Lazy loaded by default.
- Owner access: `$this->getOwnerRecord()`, or `$ownerRecord` in closures.
- Typical actions by relationship type:
  - HasMany / MorphMany: `CreateAction`, `EditAction`, `DeleteAction`, `AssociateAction` / `DissociateAction` (+ `DissociateBulkAction`), `ForceDeleteAction`, `RestoreAction`
  - BelongsToMany / MorphToMany: `AttachAction` / `DetachAction` (+ `DetachBulkAction`). Pivot attributes are supported in the table (`pivot.*`), on create/edit, and on attach (`->schema(fn (AttachAction $a) => [$a->getRecordSelect(), TextInput::make('role')])`).
  - `AttachAction` options: `preloadRecordSelect()`, `recordSelectOptionsQuery()`, `recordSelectSearchColumns()`, `multiple()`, select via modal table, duplicate handling.
- **Read-only mode:** on View pages, mutating actions are hidden. Override with `isReadOnly()`.
- Other features:
  - `canViewForRecord($ownerRecord, $pageClass)` for visibility
  - `RelationGroup` to group managers
  - custom titles and badges
  - query modification via `modifyQueryUsing`
  - passing props to managers
  - deep-linking actions via URL
- **Sharing** a resource's form and table: `PostResource::form($schema)` inside the manager, with `hiddenOn(PostsRelationManager::class)`. Alternatively set `$relatedResource = PostResource::class` (rows link to the nested resource).
- **Nested resources (v4+):** `make:filament-resource Lesson --nested`, with `$parentResource = CourseResource::class` on the child. URLs look like `/courses/{course}/lessons/{record}/edit`. Access requires `viewAny` on every ancestor; operations use the child's policy.
- **Singular resources:** not a class type. The docs use a custom page with a form that loads or creates one record (`docs/03-resources/09-singular.md`).

## 5. Schemas package: the unified component model

Sources: `p/schemas/docs/*.md`, `p/forms/docs/01-overview.md`, `p/schemas/src/Components/Component.php`, `p/schemas/src/Concerns/HasState.php`, `p/schemas/src/Components/Concerns/HasState.php`, `p/support/src/Concerns/EvaluatesClosures.php`, `docs/utility-injection.json`; DeepWiki §7.

### Model

- **`Schema`** is a container of components with:
  - `components([...])` (alias `schema()`)
  - `statePath('data')`
  - `model($recordOrClass)`
  - `operation('create'|'edit'|'view'|…)`
  - `columns()`, `gap()`
  - `disabled()`, `hidden()`
  - `inlineLabel()`
  - `fill()`, `getState()`, `getRawState()`, `validate()`, `saveRelationships()`
- Forms, infolists, page content, action modals, filter forms, wizard steps and tab panes are all `Schema` instances.
  - One schema can mix fields, entries, layout components, primes and actions.
  - In v3 these were separate `Form` and `Infolist` classes.
- **`Component`** is the base of every node. Every configuration method accepts a value or a closure (see DI below). Shared concerns (`p/schemas/src/Components/Concerns`):
  - key and id
  - label and heading
  - `hidden` / `visible` / `hiddenOn` / `visibleOn` / `hiddenJs` / `visibleJs` / `whenTruthy` / `whenFalsy`
  - `disabled`
  - `columnSpan` / `columnStart` / `columnOrder` / `columnSpanFull`
  - `extraAttributes`, `meta`
  - child components, nested `childSchema` (named child schemas)
  - `relationship()` (singular relationship entanglement)
  - lazy loading, polling, `partiallyRender`
  - `$component->getContainer()`, `getRecord()`, `getLivewire()`
- **`Field`** (forms) and **`Entry`** (infolists) are components bound to state.
- **Layout components** hold child schemas and can teleport them into a relationship.

### State paths

- The root form state lives in a Livewire public property, usually `$data`. The schema's `statePath('data')` points at it.
- A field's absolute path is container path + field name (`data.title`).
- Dot names (`socials.github_url`) bind nested array keys.
- Layout components are transparent for state (no path segment) unless given `statePath()`.
- Repeaters and builders add item UUID segments: `data.items.{uuid}.name`.
- **`Get` / `Set` are relative to the current container.**
  - Navigate up with `../`, e.g. `$get('../../client_id')` from inside a repeater item.
  - Pass `isAbsolute: true` for root-relative paths.
  - Typed getters: `$get->string() / integer() / float() / boolean() / array() / date() / enum(...) / filled() / blank()`.
  - `$set('field', value, shouldCallUpdatedHooks: false)`.

### State lifecycle

Field-level hooks: `p/schemas/src/Components/Concerns/HasState.php`.

| Stage | When | Hooks / config |
|---|---|---|
| **Hydrate** | `schema->fill($data)` on mount (Edit: record attributes after `mutateFormDataBeforeFill`; Create: `fill()` with no data, so `default()` values apply) | `default(value)`, `formatStateUsing(fn ($state) => ...)`, `afterStateHydrated(fn (Component $component, $state) => $component->state(...))`; **state casts** (`stateCast()`, built-ins: Boolean, DateTime, Enum, EnumArray, FileUpload, KeyValue, Number, Option, OptionsArray, Slider, StripCharacters, Trim); relationship fields and layouts `loadStateFromRelationships()`; then `fillStateWithNull` fills missing keys with `null` |
| **Update** | the user changes a field; a request is sent if `live()`, otherwise state is synced lazily with the next request | `live()`, `live(onBlur: true)`, `live(debounce: 500)`; `afterStateUpdated(fn ($state, $old, $oldRaw, Set $set, Get $get, ...) => ...)`; `afterStateUpdatedJs('JS')` (client-only, no request); `partiallyRenderComponentsAfterStateUpdated(['email'])`, `partiallyRenderAfterStateUpdated()`, `skipRenderAfterStateUpdated()` |
| **Re-render** | after every request the whole schema is rebuilt and every closure re-evaluated against current state | `hidden(fn (Get $get) => ...)`, `options(fn (Get $get) => ...)`, `label(fn ...)`, etc. A dependent component reacts only when the **source** field is `live()` |
| **Validate** | `getState()` → `validate()` | Laravel rules gathered from field methods (`required()`, `maxLength()`, `rule()`, `rules([...])`); `mutateStateForValidationUsing()` changes only what the validator sees; hidden fields are skipped; `dehydrated(false)` fields are still validated unless `validatedWhenNotDehydrated(false)` |
| **Dehydrate** | after validation | `beforeStateDehydrated()`, `dehydrateStateUsing(fn ($state) => ...)`, `mutateDehydratedStateUsing(...)`; `dehydrated(false)` removes the key from output; `dehydratedWhenHidden()`; `saved(false)` removes it from output *and* from relationship saving (e.g. `password_confirmation`) |
| **Save relationships** | `schema->saveRelationships()`, called by the page *after* the main record is created or updated (or inside `getState` when used standalone) | `Select::relationship()`, `CheckboxList::relationship()`, `Repeater::relationship()`, `FileUpload` (moves temp files), `Group/Section/Fieldset::relationship('metadata', condition:, relatedModel:)`, `saveRelationshipsUsing()`, `saveRelationshipsWhenHidden()` |

- **Observed order inside `Schema::getState()`** (source):
  1. `cacheRelationshipSaveEligibility`
  2. `validate()`, which returns validated data
  3. prune the data to the raw Livewire state keys, so validation-only mutations don't leak
  4. `callBeforeStateDehydrated`
  5. *(if there is no `afterValidate` callback)* `saveRelationships()` + reload relationship state
  6. `dehydrateState`
  7. `mutateDehydratedState`
  8. slice the result to the schema's `statePath`
  9. *(if there is an `afterValidate` callback)* run it, then save relationships
- The page `create()` and `save()` methods pass hooks through this `afterValidate` callback, so page hooks run between validation and relationship saving.
- **Singular relationship on a layout:** HasOne, BelongsTo and MorphOne are loaded into the nested fields and saved back; a missing related record is created. For BelongsTo the FK must be nullable, because the owner is saved first and the FK is set afterwards. `condition: fn (?array $state) => filled($state['name'])` deletes or skips the related record.

### Closure dependency injection

Resolution (`EvaluatesClosures::resolveClosureDependencyForEvaluation`), tried in order:

1. explicit named injections
2. explicit typed injections
3. `resolveDefaultClosureDependencyForEvaluationByName($name)`
4. resolve by type
5. the component itself, if the type matches `static`
6. Laravel container

Inventory from `docs/utility-injection.json` (v5):

| Context | Injectable parameters (name → type) |
|---|---|
| Schema components (all) | `$component`, `$get` (Get), `$model` (class string), `$livewire`, `$parentRepeaterItemIndex` (int), `$operation` (also `$context`), `$record` (Model\|array\|null) |
| Form fields | the above, plus `$state`, `$rawState` (before casts); in `afterStateUpdated` also `$old`, `$oldRaw`, `$set` (Set). `$set` is available in all field closures (`Component::resolveDefault…ByName`) |
| Infolist entries | as schema components, plus `$state` |
| Actions | `$action`, `$arguments`, `$data` (validated modal data), `$livewire`, `$model`, `$record`, `$selectedRecords` (table bulk; needs `accessSelectedRecords()`), `$selectedRecordsQuery`, `$mountedActions`, `$parentAction`, `$schema`, `$schemaComponent`, `$schemaGet`, `$schemaSet`, `$schemaComponentState`, `$schemaOperation`, `$schemaState`, `$table` |
| Action groups | `$group`, `$livewire`, `$model`, `$record`, `$mountedActions`, `$schema*`, `$table` |
| Table columns | `$column`, `$livewire`, `$rowLoop`, `$state`, `$record`, `$table` |
| Table filters | `$filter`, `$livewire`, `$table` (filter `query()` callbacks also receive `Builder $query`, `array $data`) |
| Import columns | `$column`, `$data`, `$importer`, `$options`, `$originalData`, `$record` |
| Export columns | `$column`, `$exporter`, `$options`, `$record` |
| Special | rate-limit notification: `$exception`, `$minutes`, `$seconds`, `$notification`; bulk failure title: `$successCount`, `$totalCount`; record by model type (e.g. `fn (Post $record)`) |

- **Operations:**
  - `create`, `edit` and `view` on resource pages.
  - Inside action modals the operation is the mounted-action name chain, e.g. `edit` or `manage.edit`.
  - `hiddenOn('edit')`, `visibleOn(['create','edit'])` and `disabledOn()` match the exact operation string.
  - `hiddenOn(RelationManager::class)` also works for shared schemas.
- **Client-side conditions:** `hiddenJs()` / `visibleJs()` take JS expressions with `$get`. They need no request and no `live()` on the source field.

### Layout components and primes

Source: `p/schemas/docs/02..09`; classes in `p/schemas/src/Components`.

| Component | Purpose / key options |
|---|---|
| `Grid` | `columns(int\|array breakpoints)`; children use `columnSpan` / `columnStart` / `columnOrder`. Breakpoints `default, sm, md, lg, xl, 2xl`; also container-query breakpoints (`@md`, …) |
| `Flex` (v3 `Split`) | horizontal flex; children `grow(bool)`; `from('md')` breakpoint |
| `Fieldset` | bordered group with legend; `contained(false)` |
| `Group` | unstyled wrapper (useful for `relationship()` or conditional visibility) |
| `Section` | heading, description, icon, `aside()` (header beside content), `collapsible()` / `collapsed()` / `persistCollapsed()`, `compact()`, `secondary()`, header and footer actions/components, `columns()`, lazy content |
| `Tabs` / `Tab` | icon + position, badge (lazy), `activeTab()`, `persistTab()` (session) / `persistTabInQueryString()`, `vertical()`, `contained(false)`, lazy tab content, tabs without panels |
| `Wizard` / `Step` | `submitAction(...)`, step icon / completed icon / description, `startOnStep()`, `skippable()`, `persistStepInQueryString()`, step hooks `beforeValidation()` / `afterValidation()` (throw `Halt` to block), next/previous action customization |
| `Callout` (v4.x+) | status variants (info, success, warning, danger), icon, footer actions, control actions |
| `EmptyState` | heading, description, icon, footer actions |
| `Actions` | row of actions inside a schema (`alignment`, `fullWidth`) |
| `FusedGroup` | fuses several fields visually into one control |
| `Form` | wraps components in a `<form>` with submit handling (used in page `content()`) |
| `EmbeddedSchema`, `EmbeddedTable` | place a named schema or the page's table inside a content schema |
| `RenderHook` | renders a render-hook outlet inside a schema |
| `Livewire`, `View`, `Html`, `JsComponent` | embed a Livewire component, Blade view, raw HTML, or (v5) a JS-framework renderer |
| Primes: `Text`, `Icon`, `Image`, `UnorderedList` | display-only content (`Text::make()->badge()->color()->size()->weight()->fontFamily()->tooltip()`, `Text::js()`) |

- All layout components accept `columns()`, `columnSpan()`, `extraAttributes()`, `hidden()`, `lazy()`, `relationship()`, `gap(false)` / dense spacing, and `key()`.

## 6. Forms

Sources: `p/forms/docs/*.md`, `p/forms/src/Components/*.php`.

### Common field API

- `label` (auto from the name; `hiddenLabel()`, `translateLabel()`)
- `helperText`
- `hint()`, `hintIcon()`, `hintColor()`, `hintIconTooltip()`, `hintAction(s)()`
- `placeholder`, `default`, `disabled`, `readOnly` (on text-like fields), `required`, `autofocus`
- `inlineLabel`, `extraInputAttributes`, `extraFieldWrapperAttributes`
- **Extra-content slots:** `aboveLabel`, `beforeLabel`, `afterLabel`, `belowLabel`, `aboveContent`, `beforeContent`, `afterContent`, `belowContent`, `aboveErrorMessage`, `belowErrorMessage`. Each accepts strings, components or actions.
- **Affixes** (TextInput, Select, DateTimePicker, TextInputColumn): `prefix`, `suffix`, `prefixIcon`, `suffixIcon`, `prefixIconColor`, `prefixAction`, `suffixAction`, `inlinePrefix` / `inlineSuffix`.
- **Global defaults:** `Field::configureUsing(fn ($field) => ...)` in a service provider.

### Field inventory

| Field | Key options |
|---|---|
| `TextInput` | `email`, `password` + `revealable`, `tel` + `telRegex`, `url`, `numeric` / `integer`, `step`, `minValue` / `maxValue`, `type`, `inputMode`, `autocomplete`, `datalist`, `autocapitalize`, `mask` (Alpine mask / `RawJs`), `stripCharacters`, `trim`, `copyable`, `length` / `minLength` / `maxLength` |
| `Textarea` | `rows`, `cols`, `autosize`, `readOnly`, `disableGrammarly`, `trim`, length rules |
| `Select` | `options`, `native(false)` (JS select), `searchable`, `getSearchResultsUsing`, `getOptionLabelUsing`, `multiple`, `reorderable`, grouped options, `relationship(name, titleAttribute, modifyQueryUsing)`, `preload`, `optionsLimit`, `allowHtml`, `wrapOptionLabels`, `disableOptionWhen`, `selectablePlaceholder(false)`, `boolean()`, `createOptionForm` / `createOptionUsing`, `editOptionForm` / `updateOptionUsing`, `pivotData`, `minItems` / `maxItems`, search and loading messages |
| `MorphToSelect` | type + key pair for `MorphTo`; `types([MorphToSelect\Type::make(Model)->titleAttribute()])`, `typeSelectToggleButtons()` |
| `ModalTableSelect` / `TableSelect` | pick records from a full Filament table in a modal (`tableConfiguration(TableClass)`, `tableArguments`) |
| `Checkbox` | `inline(false)`, `accepted()` / `declined()` |
| `Toggle` | `onIcon` / `offIcon`, `onColor` / `offColor`, `inline`, `accepted` / `declined` |
| `CheckboxList` | `options`, `descriptions`, `columns` + `gridDirection`, `searchable`, `bulkToggleable`, `disableOptionWhen`, `allowHtml`, `relationship()` (BelongsToMany) + `pivotData` |
| `Radio` | `options`, `descriptions`, `inline`, `boolean()`, `disableOptionWhen` |
| `ToggleButtons` | `options`, `colors`, `icons`, `tooltips`, `inline`, `grouped`, `multiple`, `boolean`, `columns`, `fullWidth`, `size` |
| `DateTimePicker` / `DatePicker` / `TimePicker` | `format` (storage), `displayFormat`, `native(false)`, `seconds(false)`, `timezone`, `locale`, `firstDayOfWeek`, `minDate` / `maxDate`, `disabledDates`, `hoursStep` / `minutesStep` / `secondsStep`, `closeOnDateSelection`, `datalist`, `defaultFocusedDate` |
| `FileUpload` | `disk`, `directory`, `visibility`, `multiple`, `maxFiles` / `minFiles`, `maxParallelUploads`, `acceptedFileTypes`, `minSize` / `maxSize`, `image()` + `imageEditor()` (aspect ratios, mode, viewport, `circleCropper`), auto crop/resize, `avatar()`, `panelLayout('grid')`, `reorderable`, `appendFiles`, `openable`, `downloadable`, `previewable`, `moveFiles`, `storeFiles(false)`, `preserveFilenames`, `getUploadedFileNameForStorageUsing`, `storeFileNamesIn`, `deletable(false)`, `pasteable`, `orientImagesFromExif`, image dimension and ratio rules. Uploads go to a temp dir first and are moved on save |
| `RichEditor` (TipTap) | `toolbarButtons` (+ groups and floating toolbars), `json()` storage, `fileAttachments*` (disk, directory, visibility, types, size), `resizableImages`, `customBlocks([...])` (`make:filament-rich-content-custom-block`), `mergeTags`, `mentions`, `textColors`, sticky toolbar, `plugins([...])`; render with `RichContentRenderer`; HTML sanitized |
| `MarkdownEditor` | `toolbarButtons`, `fileAttachments*`, `minHeight` / `maxHeight` |
| `Repeater` | `schema([...])`, `simple(Field)`, `table([TableColumn...])` (table repeater) + `compact()`, `defaultItems`, `addable` / `deletable` / `reorderable` / `reorderableWithButtons` / `cloneable` / `collapsible` / `collapsed`, `itemLabel(fn ($state))`, `itemNumbers`, `grid()`, `minItems` / `maxItems`, `distinct()` + `fixIndistinctState`, `relationship()` (HasMany / BelongsToMany) + `orderColumn`, `mutateRelationshipDataBeforeFill/Create/SaveUsing`, `extraItemActions`, `deleteAction(fn ($a) => $a->requiresConfirmation())`, `lazyLoaded`, `maxItemsForProcessing` |
| `Builder` | `blocks([Builder\Block::make('heading')->schema()->icon()->label(fn ($state))->maxItems()])`, `blockPreviews()` (interactive), block picker (columns, width, search, groups), and the same item controls as Repeater |
| `TagsInput` | `suggestions`, `separator` (store as string), `splitKeys`, `tagPrefix` / `tagSuffix`, `reorderable`, `color`, `trim`, `nestedRecursiveRules` |
| `KeyValue` | `keyLabel` / `valueLabel`, placeholders, `addable` / `deletable` / `reorderable`, `editableKeys(false)` / `editableValues(false)` |
| `ColorPicker` | `hsl()` / `rgb()` / `rgba()` format |
| `Slider` (v4+) | `range(min, max)`, `step`, `decimalPlaces`, multi-handle arrays, `vertical`, `rtl`, `tooltips`, `fillTrack`, `pips` (+ filters and formatters), `minDifference` / `maxDifference`, `nonLinearPoints` |
| `CodeEditor` (v4+) | `language(Language::Php…)`, `wrap()` |
| `OneTimeCodeInput` (v4+) | OTP digits input (used by MFA) |
| `Hidden` | hidden value |
| `ViewField`, `LivewireField`, `JsField` (v5) | custom Blade, Livewire, or JS-framework-rendered field |
| `Placeholder` | deprecated; use `TextEntry` |
| Plugins | `SpatieMediaLibraryFileUpload`, `SpatieTagsInput` |

### Relationship fields

Source: `docs/03-resources/07-managing-relationships.md`.

- `Select::relationship('author', 'name')`: BelongsTo. With `multiple()` it handles BelongsToMany.
- `CheckboxList::relationship('tags', 'name')`: BelongsToMany.
- `Repeater::relationship('items')`: HasMany, or BelongsToMany via a pivot model.
- Layout `->relationship('metadata')`: HasOne, BelongsTo, MorphOne.
- `MorphToSelect`: MorphTo.
- All of these save in `saveRelationships()` after the owner is persisted.

### Validation

Source: `p/forms/docs/23-validation.md`.

- **Method-per-rule:**
  - `activeUrl`, `after` / `afterOrEqual`, `alpha` / `alphaDash` / `alphaNum`, `ascii`
  - `before` / `beforeOrEqual`, `confirmed`, `different`
  - `doesntStartWith` / `doesntEndWith`, `endsWith` / `startsWith`
  - `enum`, `exists` / `scopedExists`, `filled`, `gt` / `gte` / `lt` / `lte`
  - `hexColor`, `in` / `notIn`, `ip` / `ipv4` / `ipv6`, `json`, `macAddress`, `multipleOf`
  - `notRegex` / `regex`, `nullable`
  - `prohibited` / `prohibitedIf` / `prohibitedUnless` / `prohibits`
  - `required` / `requiredIf` / `requiredIfAccepted` / `requiredUnless` / `requiredWith` / `requiredWithAll` / `requiredWithout` / `requiredWithoutAll`
  - `same`, `string`, `unique` / `scopedUnique` (ignores the current record automatically), `ulid`, `uuid`
- **Generic:** `rule()`, `rules([...])`, closure rules, `nestedRecursiveRules`.
- **Messages and names:** `validationMessages(['required' => ...])`, `validationAttribute('...')`.
- Some rules also render as HTML attributes for frontend checks (`required`, `maxlength`, …).
- Hidden fields skip validation.
- Errors are keyed by the full state path (`data.title`).

## 7. Tables

Sources: `p/tables/docs/**`, `p/tables/src/Columns`, `p/tables/src/Filters`.

### Table configuration

- **Core:** `columns`, `filters`, `recordActions` (row), `headerActions`, `toolbarActions` (bulk and normal actions in the toolbar), `groupedBulkActions`, `emptyStateActions`, `modifyQueryUsing`, `query()` (standalone), `records(fn)` (custom, non-Eloquent data, v4+), `heading`, `description`, `header`.
- **Pagination:**
  - `paginated([10, 25, 50, 'all'])` or `paginated(false)`
  - `defaultPaginationPageOption`, `paginationMode(Default|Simple|Cursor)`, `extremePaginationLinks`
  - `persistRecordsPerPageInSession`
  - `queryStringIdentifier` (pagination param)
- **Rows:**
  - `recordUrl(fn ($record) => ...)` + `openRecordUrlInNewTab`
  - `recordAction('edit')` for click-to-open
  - `recordClasses`, `striped`, `selectable`, `checkIfRecordIsSelectableUsing`
  - `maxSelectableRecords`, `selectCurrentPageOnly`, `deselectAllRecordsWhenFiltered`
- **Reordering:** `reorderable('sort')` + `paginatedWhileReordering`, `reorderRecordsTriggerAction`, `beforeReordering` / `afterReordering`.
- **State:**
  - `poll('10s')`, `deferLoading()` / `lazyLoaded`, `loadingSkeleton`, `readOnly()`
  - `searchable()` (table-level), `searchUsing`, Laravel Scout support
  - Persistence: `persistFiltersInSession`, `persistSearchInSession`, `persistColumnSearchesInSession`, `persistSortInSession`, `persistColumnsInSession`, `persistGroupInSession`
  - Resource List pages also mirror filters, search, sort, grouping, tab and reordering to URL query params.
- **Column manager:** `toggleable()` columns, `reorderableColumns()`, live/deferred manager (`deferColumnManager`), shown as modal or dropdown.
- **Empty state:** `emptyStateHeading`, `emptyStateDescription`, `emptyStateIcon`, `emptyStateActions`, or a custom view.
- **Global:** `Table::configureUsing()`.

### Column inventory

| Column | Notes |
|---|---|
| `TextColumn` | `badge()`, `color` / `icon` (+ `iconPosition`), `date` / `dateTime` / `time` / `since` / `isoDate…` + tooltips + `timezone`, `numeric`, `money('EUR', divideBy:)`, `markdown`, `html`, `formatStateUsing`, `description(above/below)`, list display (`listWithLineBreaks`, `bulleted`, `limitList`, `expandableLimitedList`, `separator`), `limit` / `words` / `lineClamp` / `wrap`, `size` / `weight` / `fontFamily`, `copyable` |
| `IconColumn` | icon per state; `boolean()` + true/false icons and colors; `size`; `wrap` |
| `ImageColumn` | `disk`, `visibility`, `imageHeight` / `imageWidth` / `imageSize`, `square`, `circular`, `stacked` + `ring` + `overlap`, `limit` + `limitedRemainingText`, `defaultImageUrl`, `checkFileExistence(false)` |
| `ColorColumn` | color swatch, `copyable`, `wrap` |
| `SelectColumn` (editable) | options, relationship options, `native(false)`, searchable, `rules`, `beforeStateUpdated` / `afterStateUpdated`, `authorize()` |
| `ToggleColumn` (editable) | lifecycle hooks, `authorize()` |
| `TextInputColumn` (editable) | `type`, `rules`, affixes, hooks, `authorize()` |
| `CheckboxColumn` (editable) | hooks, `authorize()` |
| `ViewColumn` / custom `Column` class | Blade view; `make:filament-table-column` |
| `ColumnGroup` | header grouping of several columns |
| Layout: `Split`, `Stack`, `Panel`, `Grid` (columns), `View` | responsive card-like row layouts; `contentGrid([...])` turns the table into a grid of cards; `collapsible()` panels |
| Plugins | `SpatieMediaLibraryImageColumn`, `SpatieTagsColumn` |

- **Column features** (all columns):
  - `label`, `sortable(columns or fn query)`
  - `searchable(isIndividual:, isGlobal:, query:)`, `searchDebounce`, `searchOnBlur`, `splitSearchTerms`
  - `toggleable(isToggledHiddenByDefault:)`
  - `default` / `placeholder`
  - relationship dot notation (`author.name`), `counts('posts')`, `exists`, `avg` / `sum` / `min` / `max` aggregates
  - `url(fn)` + `openUrlInNewTab`, `action(...)` (clicking the cell runs an action), `disabledClick`
  - `tooltip`, `headerTooltip`, alignment (`alignStart` / `Center` / `End`), `verticalAlignment`
  - `width` / `grow` / `wrapHeader`, `visibleFrom('md')`, `hidden`
  - `lazyLoadedState` (v5)
  - `extraAttributes` / `extraCellAttributes` / `extraHeaderAttributes`
  - `defaultSort` (table-level), `persistSortInSession`
- **Summaries:**
  - `->summarize([Average::make(), Count::make()->icons(), Range::make(), Sum::make()->money(), Summarizer::make()->using(fn (Builder $q) => ...)])`.
  - Options: label, formatting, `query()` scoping.
  - Shown for the page and for groups; `groupsOnly()`.

### Filters

- `Filter::make('featured')->query(fn (Builder $q) => ...)` renders a checkbox, or a toggle via `toggle()`.
- `SelectFilter`: `options`, `attribute`, `multiple`, `relationship()` + `searchable` / `preload`, empty-relationship option.
- `TernaryFilter`: true/false/blank, `nullable`, custom `queries(true:, false:, blank:)`.
- `TrashedFilter`.
- `QueryBuilder` with `constraints([...])`:
  - `TextConstraint`: contains, starts with, ends with, equals (each with a negated form), filled / blank.
  - `BooleanConstraint`: is true / false.
  - `NumberConstraint`: min, less than, max, greater than, equals, not equals; `integer()`; relationship aggregates.
  - `DateConstraint`: after, before, is date, is month, is year (each with a negated form); datetime support.
  - `SelectConstraint`: is, searchable, multiple.
  - `RelationshipConstraint`: has min / less / max / more / exactly, is related to, `emptyable`.
  - Any constraint can be `nullable()` (adds filled / blank).
  - Also: custom constraints and operators (`pushOperators` / `unshiftOperators`), `maxNestingDepth`, `maxRules`, constraint picker columns and width.
- **Custom filter forms:** `Filter::make()->schema([DatePicker...])->query(fn (Builder $q, array $data) => ...)`.
- **Indicators:** `indicateUsing(fn (array $data) => [Indicator::make(...)->removeField('from')])`, `indicator()`, `removable(false)`.
- **Deferred by default.** An Apply button is shown; `deferFilters(false)` makes filters live.
- Other options:
  - `persistFiltersInSession`, `default()`
  - `baseQuery()` (modify the base query, not the where-clause)
  - `excludeWhenResolvingRecord`
  - filter trigger, apply, remove-all and reset action customization
- **Layouts:** `filtersLayout(Dropdown|Modal|AboveContent|AboveContentCollapsible|BelowContent|BeforeContent|AfterContent|…Collapsible)`, `filtersFormColumns`, `filtersFormWidth`, `filtersFormMaxHeight`, `filtersFormSchema(fn ($filters) => [Section...])`, `hiddenFilterIndicators`.

### Grouping

- `groups([Group::make('status')->label()->collapsible()->date()->getTitleFromRecordUsing()->getDescriptionFromRecordUsing()->orderQueryUsing()->scopeQueryByKeyUsing()->groupQueryUsing()])`.
- `defaultGroup`, `groupingSettingsHidden`, `groupingDirectionSettingHidden`, `groupsOnly` (summary only), `collapsedGroupsByDefault`, `persistGroupInSession`.

### Actions in tables

- `recordActions([...])`, with position before the columns or before the checkbox column.
- `headerActions`, `toolbarActions`, `BulkActionGroup`.
- Bulk actions:
  - receive `Collection $records`
  - `deselectRecordsAfterCompletion`
  - `chunkSelectedRecords(250)`, `fetchSelectedRecords(false)`
  - `authorizeIndividualRecords('delete')`
  - `successNotificationTitle` / `failureNotificationTitle(fn (int $successCount, int $totalCount))` + `$action->reportBulkProcessingFailure()`
  - `accessSelectedRecords()` lets a normal action see the selection
- Column actions: a cell click opens an action.

## 8. Actions

Sources: `p/actions/docs/*.md`, `p/actions/src/Concerns/InteractsWithActions.php`, `docs/12-components/02-action.md`; DeepWiki §4.1.

### Concept

- An `Action` is a configured trigger (button, link, icon button or badge) plus optional modal, optional schema, and the `action()` closure.
- **Trigger options:**
  - `label`, `icon` + `iconPosition`, `color`, `size`, `outlined`, `badge` (corner count) + `badgeColor`
  - `tooltip`, `labeledFrom('md')`, `keyBindings(['command+s'])`, `extraAttributes`
  - `url()` / `openUrlInNewTab()` (pure link, no request), `postToUrl()`, `actionJs()` (client-side JS)
  - `dispatch`-style events (Livewire)
- **Visibility and authorization:**
  - `visible`, `hidden`, `disabled`
  - `authorize('update')` (policy on the action's record or model)
  - when denied: `authorizationTooltip()` (disable with tooltip), `authorizationNotification()` (click, then notify), `authorizationMessage(fallback)`
- **Places actions appear:** page header, table row / header / toolbar / bulk / empty state / column, schema (`Actions` component, section header and footer, field affixes and hints, repeater item actions), notifications, user and tenant menus, global search results, modal footers, custom Livewire components (`HasActions` + `InteractsWithActions` + `{{ $this->fooAction }}`).

### Lifecycle

Read from `InteractsWithActions`.

1. **Mount** `mountAction(name, arguments, context)`:
   1. Push `{name, arguments, context}` onto the `mountedActions` stack. This is a Livewire public property, so the stack lives in client state.
   2. Resolve the action object from its name and context (table record, schema component, parent action).
   3. Abort if it is disabled or URL-only.
   4. If the action belongs to an `ExposesStateToActionData` component, validate that component's child schemas.
   5. If `authorizationNotification` is on and access is denied, send a notification and `Cancel`.
   6. `beforeFormFilled`.
   7. `$action->mount(['form' => $schema])`. This runs the `mountUsing()` / `fillForm()` closure; prebuilt `EditAction` fills from `$record->attributesToArray()` through `mutateRecordDataUsing`.
   8. `afterFormFilled`.
   9. If the action has no modal (no schema, no confirmation, no content), call it immediately. If it was mounted from a URL, it is not run.
   10. Otherwise open the modal.
2. **Submit** `callMountedAction(arguments)`:
   1. Refresh the table record.
   2. Clear visibility caches.
   3. Re-check every mounted action in the stack for disabled, unauthorized, URL-only, hidden schema component, or hidden table column. If any check fails, unmount.
   4. **Rate limit**: `rateLimit(5)` per IP + component + action context. On failure, send the `rateLimitedNotification`.
   5. Begin a DB transaction (`databaseTransaction()`).
   6. With a schema: `beforeFormValidated` → `schema->getState(afterValidate: { afterFormValidated; $action->data([...exposed state, ...$state]); before() })`. Validation happens here, and relationships are saved after the callback. Without a schema: `data(exposed state)` → `before()`.
   7. `action()` closure via `$action->call(['form' => $schema, 'schema' => $schema])`.
   8. `after()`.
   9. Status: `ActionStatus::Success` sends `successNotification` / `successNotificationTitle` and dispatches `successRedirectUrl`. `Failure` (call `$action->failure()`) sends `failureNotification` and dispatches `failureRedirectUrl`.
   10. Commit, then unmount (close the modal).
   - **Exceptions:**
     - `Halt` (`$action->halt()`, optionally rolling back): stops and keeps the modal open.
     - `Cancel` (`$action->cancel()`): stops and closes the modal.
     - `ValidationException`: rolls back, keeps the modal, shows errors.
3. **Unmount** `unmountAction(cancelParentActions)`: pops the stack and closes or reveals the parent modal.

### Modal configuration

Source: `p/actions/docs/02-modals.md`.

- **Confirmation:** `requiresConfirmation()`. Defaults: danger icon, "Are you sure?".
- **Content:**
  - `modalHeading`, `modalDescription`, `modalEyebrow`, `modalIcon` + `modalIconColor`
  - `modalSubmitActionLabel` / `modalCancelActionLabel`
  - `modalSubmitAction(fn (Action $a) => ...)` / `modalSubmitAction(false)`, `modalCancelAction(...)`
  - `extraModalFooterActions(fn (Action $a) => [$a->makeModalSubmitAction('createAnother', arguments: ['another' => true]), Action::make('delete')->cancelParentActions()])`
  - `modalFooterActionsAlignment`, `modalAlignment`
- **Schema and wizard:** `schema([...])` (alias `form`), `fillForm([...]|fn)`, `steps([...Step])` + `skippableSteps()` (wizard in the modal), `disabledForm` / `disabledSchema`.
- **Custom content:** `modalContent(view)`, `modalContentFooter`, data passed to views.
- **Layout and behaviour:**
  - `slideOver()` + `slideOverPosition`, `modalWidth(Width::FiveExtraLarge)`, `stickyModalHeader` / `stickyModalFooter`
  - `closeModalByClickingAway(false)`, `closeModalByEscaping(false)`, `modalCloseButton(false)`, `modalAutofocus(false)`, `modalClickThrough`
  - `unsavedChangesAlert(false)`, `modalHidden(fn)`, `mountUsing(fn (Schema $form, $record) => $form->fill(...))`
  - `extraModalWindowAttributes` / `extraModalOverlayAttributes`
- **Nesting:**
  - Child actions in footers or in a modal schema stack on top. `overlayParentActions()` keeps the parent visible underneath.
  - `cancelParentActions('name')`.
  - A child can read parent data via `$mountedActions` / `$parentAction`. The docs cover validating and filling parent action data from a child.
- **Chaining:** in `action()`, call `$this->replaceMountedAction('publish', $arguments)` to replace the stack with another action.
- **Grouping:** `ActionGroup::make([...])->dropdown()` or `->buttonGroup()`, `label`, `icon`, `button()`, `tooltip`, `dropdownPlacement`, `dropdownWidth`, `dropdownMaxHeight`, `dropdownOffset`, dividers (nested groups with `dropdown(false)`). `BulkActionGroup` is the bulk equivalent.
- **URL actions:**
  - `?action=sendEmail&actionArguments[x]=…&actionContext[...]` opens a page action.
  - `?tableAction=view&tableActionRecord=123&tableActionArguments[...]` opens a table action.
  - `?actionComponent=<id>` targets an embedded component.
  - Mounting from a URL never auto-executes modal-less actions.

### Prebuilt actions

| Action | Notes / hooks |
|---|---|
| `CreateAction` | `schema`, `mutateDataUsing` (before create), `using(fn (array $data, string $model) => …)`, `createAnother(false)` / `createAnotherAction`, `preserveFormDataWhenCreatingAnother`, `steps` (wizard), `successRedirectUrl`, `successNotification(Title)`, hooks `before`, `after`, `beforeFormFilled`, `afterFormFilled`, `beforeFormValidated`, `afterFormValidated`; `$action->halt()` / `cancel()` |
| `EditAction` | `mutateRecordDataUsing` (fill), `mutateDataUsing` (save), `using(fn (Model $record, array $data))`, the same hooks, redirect and notification options |
| `ViewAction` | read-only modal (disabled form or infolist), `mutateRecordDataUsing` |
| `DeleteAction` / `DeleteBulkAction` | confirmation, `successRedirectUrl`, notification, `before` / `after`, bulk `chunkSelectedRecords` / `fetchSelectedRecords(false)` |
| `ReplicateAction` | `excludeAttributes`, `mutateRecordDataUsing`, `beforeReplicaSaved(fn (Model $replica))`, optional schema, redirect (e.g. to the replica) |
| `ForceDeleteAction` / `ForceDeleteBulkAction`, `RestoreAction` / `RestoreBulkAction` | soft-delete counterparts |
| `AttachAction` / `DetachAction` / `DetachBulkAction` | BelongsToMany in relation managers |
| `AssociateAction` / `DissociateAction` / `DissociateBulkAction` | HasMany / MorphMany |
| `ImportAction` | CSV import (below) |
| `ExportAction` / `ExportBulkAction` | CSV / XLSX export (below) |
| `SelectAction` | a select whose change runs a method (UNVERIFIED usage details; class exists in `p/actions/src/SelectAction.php`) |

### Import and export

Sources: `p/actions/docs/11-import.md`, `12-export.md`.

- **Infrastructure:** both rely on Laravel **job batches**, **database notifications**, and Filament migrations (`imports`, `exports`, `failed_import_rows` tables).
- **Importer** (`make:filament-importer Product [--generate]`):
  - `getColumns()` returns `ImportColumn::make('sku')`, with:
    - `label`, `requiredMapping`, `rules([...])`, `numeric()` / `boolean()` / `integer()` casts, `castStateUsing`
    - `multiple(',')`, `nestedRecursiveRules`, `relationship(resolveUsing:)`, `sensitive()`
    - `fillRecordUsing`, `guess(['alias'])`, `example(s)`, `exampleHeader`, `helperText`, `ignoreBlankState`
  - `resolveRecord()` returns `new Model` or `firstOrNew([...])` (upsert); returning `null` skips the row.
  - Options form: `getOptionsFormComponents()` + `->options([...])`.
  - Row hooks: `beforeValidate` / `afterValidate` / `beforeFill` / `afterFill` / `beforeSave` / `beforeCreate` / `beforeUpdate` / `afterSave` / `afterCreate` / `afterUpdate`.
  - Action and job settings:
    - `chunkSize` (default 100 rows per queued job), `maxRows`, `csvDelimiter`, `headerOffset`, CSV encoding
    - `fileRules`, job class, `getJobQueue` / `Connection` / `Middleware` / `RetryUntil` / `Backoff` / `Tags` / `BatchName`
    - custom user model (polymorphic)
  - Failed rows (validation errors, `RowImportFailedException`) are collected into a downloadable CSV.
  - Completion notification: `getCompletedNotificationTitle` / `Body` / `modifyCompletedNotification`, sent via database notifications.
  - Security notes: imports do **not** check policies; add per-record authorization. Re-check panel and tenant access. CSV formula injection protection.
- **Exporter** (`make:filament-exporter`):
  - `getColumns()` returns `ExportColumn::make('name')`, with `label`, `enabledByDefault(false)`, `state()` calculated, `formatStateUsing`, `limit` / `words` / `prefix` / `suffix`, `listAsJson`, relationship dot notation, `counts` / `exists` / `avg`…
  - The user picks columns and labels in the modal (`columnMapping(false)` disables this). `enableVisibleTableColumnsByDefault`.
  - `formats([ExportFormat::Csv, ExportFormat::Xlsx])`, `modifyQueryUsing`, `fileDisk`, `fileName`, options form, `maxRows`, `chunkSize`, `csvDelimiter`.
  - XLSX styling: `getXlsxCellStyle()` / `getXlsxHeaderCellStyle()`, column widths, writer customization.
  - Job customization and completion notification (download links per format), as for import.
- **Testing:** `ImportFake`, `ExportFake`, `TestableImport` / `TestableExport` helpers (`docs/10-testing/07`, `08`).

## 9. Infolists

Sources: `p/infolists/docs/*.md`, `p/infolists/src/Components`.

- Entries are schema components bound to state from the record (`$record->attribute`, dot notation into relationships). `state(fn)` sets computed state. `default`, `placeholder`.

| Entry | Notes |
|---|---|
| `TextEntry` | same formatting API as `TextColumn` (badge, color, icon, date / number / money formatting, markdown / html, lists, limits, `copyable`, size / weight / font); prefix and suffix **actions** |
| `IconEntry` | icon by state, `boolean()` |
| `ImageEntry` | as `ImageColumn` (stacked, circular, limit…) |
| `ColorEntry` | swatch + `copyable` |
| `CodeEntry` (v4+) | syntax-highlighted code (grammar + theme), `copyable` |
| `KeyValueEntry` | key/value table (`keyLabel`, `valueLabel`) |
| `RepeatableEntry` | iterate an array or relation with a child schema; `grid()`, `contained(false)`, `table([...])` layout, lazy state, `maxItemsForProcessing` |
| `ViewEntry` / custom `Entry` | Blade view; `make:filament-infolist-entry` |
| Plugins | `SpatieMediaLibraryImageEntry`, `SpatieTagsEntry` |

- Common entry API: `label` / `hiddenLabel`, `inlineLabel`, `url(fn)` + `openUrlInNewTab`, `tooltip`, `alignment`, `helperText` / `hint`, extra-content slots, `hidden` / `visibleOn`.
- `lazyLoadedState` (v5), with grouping across records.
- **Layout reuse:** infolists use the same `Section` / `Tabs` / `Grid` / `Flex` / `Fieldset` / prime components, because they are the same schema system. A resource's `infolist()` feeds the View page and `ViewAction`. Without one, the View page shows the form with all fields disabled.

## 10. Widgets and dashboard

Sources: `p/widgets/docs/*.md`, `p/widgets/src/*.php`, `docs/03-resources/11-widgets.md`.

- **Base `Widget`** (a Livewire component):
  - `$sort`, `$columnSpan` (int, `'full'`, or a breakpoint array)
  - `static canView()`, checked before mount and on updates
  - `$isLazy` / `$isLazyLoaded` (lazy by default; set `false` to disable), `getLoadingPlaceholder`
  - polling `$pollingInterval` (`'10s'` or `null`)
  - `make:filament-widget X [--stats-overview|--chart|--table|--resource=]`
- **`StatsOverviewWidget`:**
  - `getStats()` returns `Stat::make('Unique views', '192.1k')`, with `->description('32k increase')->descriptionIcon('heroicon-m-arrow-trending-up', IconPosition::Before)->color('success')->chart([7, 2, 10, 3, 15])` (sparkline) `->extraAttributes()`.
  - `placeholder()`, `$heading` / `$description`, `getColumns()`, polling (default every 5 s; override with `$pollingInterval`).
- **`ChartWidget`** (Chart.js):
  - Types via `getType()`: `bar`, `bubble`, `doughnut`, `line`, `pie`, `polarArea`, `radar`, `scatter` (also legacy `*ChartWidget` subclasses).
  - `getData()` returns `{datasets, labels}`; `$color`, `$options` / `getOptions()` (or `RawJs`), `$maxHeight`, `$heading` / `$description`, `$isCollapsible`, polling.
  - Filters:
    - `getFilters()` gives a simple select bound to `$this->filter`.
    - `filtersSchema()` gives a custom filter schema with `$hasDeferredFilters`, reset-to-default and filter action customization.
  - Empty-state heading, description, icon and actions. The docs suggest `flowframe/laravel-trend` for model data. Custom Chart.js plugins can be registered via JS assets.
- **`TableWidget`:** a full Filament table in a widget (`table(Table $table)`).
- **Custom widgets:**
  - Blade `$view`, or (v5) JS-framework renderers via `make:filament-widget --react|--vue|--svelte|--js`.
  - The renderer receives configuration and dashboard filter values.
- **Dashboard page:**
  - `Filament\Pages\Dashboard`. Subclass it to change `getColumns()` (int or breakpoint array) and `getWidgets()`.
  - **Multiple dashboards:** more `Dashboard` subclasses, each with its own `$routePath`, `$title` and nav props.
  - **Dashboard filters:**
    - `HasFiltersForm` + `filtersForm(Schema)` renders inline. `HasFiltersAction` puts the filters in an action modal (`FilterAction`).
    - Widgets opt in with `InteractsWithPageFilters` and read `$this->pageFilters`. The values are raw and unvalidated.
    - `$persistsFiltersInSession`.
  - Default widgets: `AccountWidget`, `FilamentInfoWidget`.
- **Resource widgets:**
  - The resource's `getWidgets()` plus page `getHeaderWidgets()` / `getFooterWidgets()`.
  - A widget gets `$record` on record pages.
  - `ExposesTableToWidgets` + `InteractsWithPageTable` gives `$this->getPageTableQuery()` / `getPageTableRecords()`, so stats can follow the current table filters.

## 11. Notifications

Sources: `p/notifications/docs/*.md`.

- **Flash notifications:**
  - Built as `Notification::make()->title()->body()` (Markdown via `Str::markdown`).
  - Status shortcuts: `->success()` / `warning()` / `danger()` / `info()` set the icon and color. Or set `icon()`, `iconColor()`, `color()` (background) manually.
  - Duration: 6 s by default; `duration(ms)`, `seconds(n)`, `persistent()`.
  - Actions: `->actions([Action::make('view')->button()->url(...)->markAsRead()->close()])`. Actions may dispatch Livewire events.
  - `->send()` flashes to the session and appears after the current request or redirect.
- Also available from JavaScript: `new FilamentNotification().title(...).success().send()`.
- Position: `Notifications::alignment(Alignment::Start|Center|End)` and `verticalAlignment(...)`.
- **Database notifications:**
  - Use Laravel's `notifications` table.
  - Send with `->sendToDatabase($user, isEventDispatched: true)`, or `$user->notify($notification->toDatabase())`.
  - Panel `databaseNotifications()` shows a bell and slide-over modal with unread count, mark-all-read and clear. The trigger can move to the sidebar.
  - Updates arrive by **polling** (`databaseNotificationsPollingInterval('30s')`, `null` disables) or by **websockets** (Laravel Echo; `isEventDispatched` fires `DatabaseNotificationsSent`, prompting an immediate refetch).
  - Actions use `markAsRead()` / `markAsUnread()`.
  - The modal can be opened programmatically with the browser event `open-modal` and `{ id: 'database-notifications' }`.
- **Broadcast notifications:** `->broadcast($user)` or `notify($n->toBroadcast())`. Real-time toasts via Echo, configured in `config/filament.php`. `broadcasting(false)` per panel.

## 12. Auth

Sources: `docs/07-users/01-overview.md`, `02-multi-factor-authentication.md`, `p/panels/src/Auth/**`.

- **Pages** (each replaceable by passing a subclass to the panel method):
  - `Login`, `Register`, `RequestPasswordReset`, `ResetPassword`, `EmailVerificationPrompt`
  - `EditProfile`: full page or a simple card; a sidebar variant exists
  - `SetUpRequiredMultiFactorAuthentication`
- Response contracts (`LoginResponse`, `LogoutResponse`, `RegistrationResponse`, `PasswordResetResponse`, `EmailVerificationResponse`) are bound in the container and can be swapped.
- **Email change verification:** `emailChangeVerification()`. The new address receives a verify link (60 min). The old address receives a block link. The DB value only changes after verification. Requires a cache store with atomic locks.
- **Other settings:** `authGuard`, `authPasswordBroker`, `revealablePasswords(false)`, route slugs and prefixes. You can customize individual auth form fields by overriding `getNameFormComponent()`, `getEmailFormComponent()`, `getPasswordFormComponent()` and similar on subclassed auth pages.
- **Panel access:**
  - The `User` implements `FilamentUser::canAccessPanel(Panel $panel): bool`. This is required outside the `local` environment.
  - `HasAvatar::getFilamentAvatarUrl()`, `HasName::getFilamentName()`.
  - Default avatar provider: ui-avatars.com, replaceable.
- **Guest panels:** remove `Authenticate` from `authMiddleware`, remove `login()`, and allow `?User` in policies.
- **MFA (v4+):**
  - Providers are registered via `multiFactorAuthentication([AppAuthentication::make()->recoverable()->recoveryCodeCount(10)->regenerableRecoveryCodes(false)->codeWindow(4)->brandName('…'), EmailAuthentication::make()->codeExpiryMinutes(…)], isRequired: true)`.
  - **App (TOTP):** a `app_authentication_secret` column + `HasAppAuthentication` / `InteractsWithAppAuthentication`. Recovery codes need a `app_authentication_recovery_codes` column + `HasAppAuthenticationRecovery`. QR code via chillerlan. Default 8 recovery codes. Code window 8 (±4 min). Do not use a session-backed cache, or replay protection breaks.
  - **Email codes:** a `has_email_authentication` boolean + `HasEmailAuthentication`. Codes last 4 minutes. Code generation is customizable.
  - Setup and disable happen on the profile page through provider **actions** (`SetUpAppAuthenticationAction`, `RegenerateAppAuthenticationRecoveryCodesAction`, `DisableAppAuthenticationAction`, email equivalents).
  - The login flow runs: password check, then a challenge form (`OneTimeCodeInput`), with a choice when several providers are enabled.
  - `isRequired` forces setup after login through middleware (`EnsureMultiFactorAuthenticationIsEnabled`).
- **Custom MFA provider** (`MultiFactorAuthenticationProvider`): `getId()`, `getLoginFormLabel()`, `isEnabled(user)`, `getManagementSchemaComponents()`, `getChallengeFormComponents(user)`, optional `HasBeforeChallengeHook::beforeChallenge(user)` (e.g. send SMS).
- Challenging outside login is supported (`MultiFactorChallenge`): re-verify before sensitive actions, with rate limiting. Concurrent recovery-code use is guarded with locks.

## 13. Multi-tenancy

Source: `docs/07-users/03-tenancy.md`.

- **Model:** a user belongs to **many** tenants and switches between them. For 1:N tenancy (`users.team_id`) the docs recommend plain global scopes and observers instead.
- **Setup:**
  - `->tenant(Team::class, slugAttribute: 'slug', ownershipRelationship: 'owner')`.
  - The `User` implements `HasTenants`: `getTenants(Panel): Collection` and `canAccessTenant(Model): bool`. The latter is security-critical against URL guessing.
  - Optional contracts: `HasDefaultTenant::getDefaultTenant(Panel)` on the user. On the tenant: `HasName`, `HasAvatar`, `HasCurrentTenantLabel`.
- **URLs:**
  - `/admin/{tenant}/...` by default.
  - `tenantRoutePrefix('team')` gives `/admin/team/{tenant}`.
  - `tenantDomain('{tenant:slug}.example.com')` or `'{tenant:domain}'`.
  - Current tenant: `Filament::getTenant()`.
- **Pages:**
  - `RegisterTenant` (`handleRegistration(array $data)`). Users without a tenant are redirected here.
  - `EditTenantProfile` (form saved to the tenant).
- **Tenant menu:**
  - Switcher, searchable when there are more than 10 tenants.
  - Items are Actions, with keys `register`, `profile`, `billing`, and groups.
  - `tenantSwitcher(false)`, `tenantMenu(false)`.
- **Billing:**
  - A `BillingProvider` with `getRouteAction()` + `getSubscribedMiddleware()`. `SparkBillingProvider` is first-party.
  - `requiresTenantSubscription()`, per-resource `isTenantSubscriptionRequired(Panel)`, `tenantBillingRouteSlug`.
- **Scoping:**
  - Filament registers a **global scope** on each model that has a tenant-aware resource in the current panel, but only while that panel is current and the tenant is identified.
  - The scope covers list tables and record binding (records outside the tenant give a 404).
  - On create, records are auto-associated: BelongsTo before insert, BelongsToMany attach after create, through model events.
  - Per resource: `$isScopedToTenant = false`, or global opt-in via `Resource::scopeToTenant(false)`. Relationship names come from `$tenantOwnershipRelationshipName` / `$tenantRelationshipName`.
  - `tenantMiddleware([...], isPersistent: true)` can apply extra global scopes (e.g. `ApplyTenantScopes`).
- **Documented caveats:**
  - Tenant scoping is not authorization.
  - `withoutGlobalScopes()` removes tenancy; use `withoutGlobalScope(filament()->getTenancyScopeName())` deliberately.
  - Laravel `unique` / `exists` bypass scopes; use `scopedUnique()` / `scopedExists()`.
  - Records in relation managers, widgets and modal table selects use Livewire's native model restoration, which does not re-apply scopes.
  - Muted model events break auto-association.
  - Queries before tenant identification (service providers, early middleware) are unscoped.

## 14. Plugins

Sources: `docs/11-plugins/*.md`.

- **Contract** `Filament\Contracts\Plugin`:
  - `getId(): string`
  - `register(Panel $panel): void`: can call any panel config method, such as resources, pages, widgets, render hooks, theme, assets, navigation items, user menu items, middleware or MFA providers
  - `boot(Panel $panel): void`: runs from middleware only when that panel is current
- **Conventions:**
  - `static make()` returns `app(static::class)`, so the container can swap it.
  - Fluent setter and getter pairs configure the plugin per panel.
  - `filament('blog')` / `static get()` fetch the current panel's instance.
- **Two kinds:**
  - **Panel plugins** add resources, pages and widgets, or even a whole panel (`PanelProvider` shipped in the package).
  - **Standalone plugins** add fields, columns, entries or components, registered in a service provider. Assets go through `FilamentAsset::register([...], package)`: CSS, JS, lazy Alpine components, ES modules, CSS variables, script data.
- **Configurable resources and pages** let one plugin resource be registered several times with different configurations.
- **Modular architecture** (InterNACHI/modular): each module ships a plugin, registered conditionally per panel.
- Other extension points beyond plugins:
  - `Component::configureUsing()` global defaults
  - render hooks
  - `FilamentColor::register`, `FilamentIcon::register` (icon aliases)
  - class generators (`docs/09-advanced/04-file-generation.md`)
  - container-bound response classes
  - macros

## 15. Render hooks

Sources: `docs/09-advanced/01-render-hooks.md`, `p/panels/src/View/PanelsRenderHook.php`.

- **Registration:** `FilamentView::registerRenderHook(PanelsRenderHook::BODY_START, fn (): string|View => ..., scopes: EditUser::class|[...]|UserResource::class)`, or per panel with `$panel->renderHook(...)`.
- Scopes can be page or component classes, or a resource class (covers all its pages). Hook callbacks receive `array $scopes` to inspect the active scopes.
- Data can be passed when rendering: `FilamentView::renderHook(name, scopes:, data:)`.
- **Panel hooks** (`panels::` + name):
  - **Auth:** `auth.login.form.before|after`, `auth.password-reset.request.form.before|after`, `auth.password-reset.reset.form.before|after`, `auth.register.form.before|after`
  - **Document:** `head.start|end`, `styles.before|after`, `scripts.before|after`, `body.start|end`
  - **Layout:** `layout.start|end`, `simple-layout.start|end`, `simple-page.start|end`, `content.before|after|start|end`, `footer`
  - **Page:** `page.start|end`; `page.header.actions.before|after`; `page.header.heading.before|after`; `page.header-widgets.before|after|start|end`; `page.footer-widgets.before|after|start|end`
  - **Sub-navigation:** `page.sub-navigation.start.before|after`, `.end.before|after`, `.top.before|after`, `.sidebar.before|after`, mobile-menu `before|after`
  - **Resource:** `resource.pages.list-records.table.before|after`, `resource.pages.list-records.tabs.start|end`, `resource.pages.manage-related-records.table.before|after`, `resource.relation-manager.before|after`, `resource.tabs.start|end`
  - **Sidebar:** `sidebar.start`, `sidebar.logo.before|after`, `sidebar.nav.start|end`, `sidebar.footer`
  - **Topbar:** `topbar.before|after|start|end`, `topbar.logo.before|after`, `global-search.before|after|start|end`
  - **Menus:** `user-menu.before|after`, `user-menu.profile.before|after`, `tenant-menu.before|after`
- **Table hooks** (`TablesRenderHook`):
  - `CONTENT_BEFORE` / `AFTER`, `FILTER_INDICATORS`, `HEADER_CELL`, `HEADER_BEFORE` / `AFTER`
  - `SELECTION_INDICATOR_ACTIONS_BEFORE` / `AFTER`
  - `TOOLBAR_BEFORE` / `AFTER` / `START` / `END`
  - `TOOLBAR_GROUPING_SELECTOR_*`, `TOOLBAR_REORDER_TRIGGER_*`, `TOOLBAR_SEARCH_*`, `TOOLBAR_COLUMN_MANAGER_TRIGGER_*`
- **Action hooks:** `MODAL_CUSTOM_CONTENT_BEFORE|AFTER`, `MODAL_CUSTOM_CONTENT_FOOTER_BEFORE|AFTER`, `MODAL_SCHEMA_BEFORE|AFTER`.
- **Widget hooks:** `TABLE_WIDGET_START|END`.
- Inside schemas, `RenderHook::make(name)` places a hook outlet as a component.

## 16. Theming and i18n

Sources: `docs/08-styling/*.md`, `p/*/resources/lang`.

- **Colors:**
  - Six semantic colors: `primary`, `danger`, `warning`, `success`, `info`, `gray`.
  - Set them with `FilamentColor::register([...])` or the panel's `colors()`. Values can be `Color::Amber` (all Tailwind palettes) or an OKLCH array of shades 50–950. A single hex or rgb value generates a palette (`Color::generateV3Palette` is also mentioned).
  - Extra named colors can be registered and used anywhere `color('x')` is accepted.
  - Shade selection is **contrast-aware** (WCAG 2.1: 4.5:1 for text, 3:1 for non-text). Override per component with `ComponentColorMap`, `ButtonComponentColorMap` or `IconButtonComponentColorMap`.
- **Fonts:** `font('Inter')` by default, via the Bunny Fonts provider. Alternatives: `GoogleFontProvider`, `LocalFontProvider`, `SpatieGoogleFontProvider`. `monoFont` and `serifFont` are separate.
- **Icons:**
  - Heroicons by default. Any blade-icons set or a custom SVG can be used.
  - `FilamentIcon::register(['panels::sidebar.collapse-button' => ...])` replaces icons by alias. There are alias tables per package.
  - Enums: `HasLabel`, `HasColor`, `HasIcon` and `HasDescription` on PHP enums feed options, badges and colors automatically (`docs/09-advanced/03-enums.md`).
- **Dark mode:** on by default with a switcher. `darkMode(false)`, `darkMode(true, isForced: true)`, `defaultThemeMode(ThemeMode::Light|Dark|System)`, `themeSwitcher(false)`.
- **Branding:** `brandLogo` (+ `darkModeBrandLogo`, `brandLogoHeight`), `favicon`. There is no compact-density config method. The docs point to the separate "Compact theme" plugin, or to theme CSS rules.
- **Themes:**
  - `make:filament-theme [panel] [--pm=bun]` generates `resources/css/filament/{panel}/theme.css` (Tailwind v4), adds it to the Vite inputs, and registers it with `->viteTheme('resources/css/filament/admin/theme.css')`.
  - **CSS hook classes** are prefixed `fi-`, with package abbreviations `fi-ac`, `fi-fo`, `fi-in`, `fi-no`, `fi-sc`, `fi-ta`, `fi-wi` (e.g. `.fi-sidebar`). Style them with `@apply` in the theme.
- **i18n:**
  - Every package ships `resources/lang/{locale}/*.php` in about 60 locales. Panels alone have translation files for auth pages, MFA, resource pages, global search, layout and widgets.
  - `filament:check-translations {locale}` lists missing keys.
  - Labels are auto-generated from field, column and relation names (`title_case` from `snake_case`). Pass `__()` strings to `label()`, or use `translateLabel()`.
  - Model labels: `getModelLabel()` / `getPluralModelLabel()`.
  - Enum `getLabel()` is used in options and badges.

## 17. Console generators

Sources: `p/*/src/Commands/*Command.php`, docs usages.

| Command | Generates / does |
|---|---|
| `filament:install [--panels] [--scaffold] [--notifications] [--force]` | `--panels`: creates `AdminPanelProvider` (id `admin`) and registers it in `bootstrap/providers.php`. `--scaffold`: installs Tailwind, Vite config and layout for standalone package use. Then publishes and upgrades assets (`filament:upgrade`), adds the upgrade script to composer, and git-ignores published assets |
| `make:filament-panel {id}` | new `XPanelProvider` |
| `make:filament-resource {Model} [--simple] [--generate] [--soft-deletes] [--view] [--model] [--migration] [--factory] [--model-namespace] [--nested] [--embed-schemas] [--embed-table] [--not-embedded] [--record-title-attribute] [--cluster] [--panel] [--resource-namespace]` | resource + pages (+ `Schemas/XForm`, `XInfolist`, `Tables/XTable` classes unless embedded) |
| `make:filament-relation-manager {Resource} {relationship} {titleAttr} [--attach] [--associate] [--soft-deletes] [--view] [--generate] [--related-resource] [--form-schema] [--infolist-schema] [--table]` | relation manager |
| `make:filament-page {Name} [--resource=] [--type=ManageRelatedRecords\|...] [--cluster]` | custom or resource page + Blade view |
| `make:filament-cluster {Name}` | cluster class |
| `make:filament-widget {Name} [--stats-overview\|--chart\|--table] [--resource=] [--js\|--react\|--vue\|--svelte] [--ts]` | widget |
| `make:filament-user` | creates a user (prompts) |
| `make:filament-theme [panel] [--pm] [--skip-install] [--skip-build]` | Tailwind theme |
| `make:filament-form`, `make:filament-livewire-form [--generate] [--edit]` | schema class / Livewire form component |
| `make:filament-table`, `make:filament-livewire-table` | table class / Livewire table component |
| `make:filament-schema`, `make:filament-livewire-schema` | schema class / Livewire schema component |
| `make:filament-form-field [--js\|--react\|--vue\|--svelte] [--ts]` | custom field class (+ view or renderer) |
| `make:filament-infolist-entry`, `make:filament-table-column`, `make:filament-schema-component [--js\|--react…]` | custom entry, column or component |
| `make:filament-rich-content-custom-block` | RichEditor custom block |
| `make:filament-importer {Model} [--generate]`, `make:filament-exporter {Model} [--generate]` | importer / exporter |
| `make:filament-settings-page` (spatie settings plugin) | settings page |
| `filament:assets` | publish registered CSS/JS to `public/` |
| `filament:cache-components` / `filament:clear-cached-components` | cache discovery results |
| `filament:optimize` / `filament:optimize-clear` | components + icons caching for production |
| `filament:upgrade`, `filament:about`, `filament:check-translations`, `make:filament-issue` | maintenance |

- `--generate` introspects DB columns to scaffold fields and columns.
- Generators are replaceable class-generator objects built on nette/php-generator (`docs/09-advanced/04-file-generation.md`).

## 18. Testing helpers

Sources: `p/*/src/Testing/*.php`, `docs/10-testing/*.md`.

- Tests mount pages as Livewire components with Pest (`livewire(EditPost::class, ['record' => $post->getRouteKey()])`).
- Helper macros chain on the testable.
- `Filament::setCurrentPanel('app')` and `Filament::setTenant($team)` set the panel and tenant context.

| Area | Helpers |
|---|---|
| Forms (`TestsForms`) | `fillForm([...], formName)`, `assertFormSet`, `assertHasFormErrors(['title' => 'required'])`, `assertHasNoFormErrors`, `assertFormExists`, `assertFormFieldExists` / `DoesNotExist`, `assertFormFieldDisabled` / `Enabled`, `assertFormFieldReadOnly`, `assertFormFieldHidden` / `Visible`, `assertFormComponentExists` / `DoesNotExist` |
| Schemas (`TestsSchemas`) | `assertSchemaExists`, `assertSchemaStateSet`, `assertSchemaComponentExists` / `DoesNotExist` / `Visible` / `Hidden`, `assertSchemaComponentStateSet` / `NotSet`, `assertWizardStepExists`, `assertWizardCurrentStep`, `goToWizardStep`, `goToNextWizardStep`, `goToPreviousWizardStep`; `Repeater::fake()` gives predictable item keys (returns an undo closure); builders have a matching section (UNVERIFIED that `Builder::fake()` exists) |
| Actions (`TestsActions`, unified) | `mountAction`, `unmountAction`, `setActionData`, `assertActionDataSet`, `callAction(name or TestAction, data, arguments)`, `callMountedAction`, `assertActionExists` / `DoesNotExist` / `Visible` / `Hidden` / `Enabled` / `Disabled`, `assertActionHasIcon` / `Label` / `Color` / `Url` (+ negations), `assertActionShouldOpenUrlInNewTab`, `assertActionMounted` / `NotMounted`, `assertMountedActionModalSee` / `DontSee` / `SeeHtml`, `assertActionHalted`, `assertHasActionErrors` / `NoActionErrors`, `assertActionListInOrder`. **`TestAction::make('send')->table($record)` / `->table()->bulk()` / `->schemaComponent('customer.name')` / `->arguments([...])`**, with arrays for nested action chains |
| Table actions (legacy aliases) | `callTableAction`, `mountTableAction`, `setTableActionData`, `assertTableActionVisible`…, `assertTableActionsExistInOrder`, `assertTableRecordActionsExistInOrder`, `assertTableHeaderActionsExistInOrder`, `assertTableEmptyStateActionsExistInOrder`; bulk: `selectTableRecords`, `callTableBulkAction`, `assertTableBulkAction*`; also `*FormComponentAction*` and `*InfolistAction*` families |
| Table records / columns | `loadTable`, `assertCanSeeTableRecords($records, inOrder:)`, `assertCanNotSeeTableRecords`, `assertCountTableRecords`, `sortTable(col, dir)`, `searchTable(term)`, `searchTableColumns([...])`, `assertCanRenderTableColumn` / `CanNotRender…`, `assertTableColumnExists` / `Visible` / `Hidden` / `Enabled` / `Disabled`, `assertTableColumnStateSet` / `FormattedStateSet` (+ Not), `assertTableColumnHasDescription`, `assertTableColumnHasExtraAttributes`, `assertTableSelectColumnHasOptions`, `callTableColumnAction`, `toggleAllTableColumns` |
| Filters | `filterTable(name, data)`, `resetTableFilters`, `removeTableFilter(s)`, `assertTableFilterExists` / `Visible` / `Hidden` |
| Summaries | `assertTableColumnSummarySet(col, summarizerId, value, isCurrentPaginationPageOnly:)`, `assertTableColumnSummaryNotSet`, `assertTableColumnSummarizerExists` |
| Notifications | `assertNotified(title or Notification)`, `assertNotNotified`; helper `Notification::assertNotified()` |
| Import / export | `ImportFake` / `ExportFake`; testing a row with column map, options and context; asserting skipped rows, validation errors and row failures |

## Livewire-coupled mechanisms the port must replace

- **Server-held component state + diffing:**
  - Every page, table, relation manager, widget and notification tray is a Livewire component with public properties: `$data`, `$mountedActions`, `$tableFilters`, `$tableSearch`, `$tableSortColumn`, `$tableGrouping`, `$activeTab`, `$pageFilters`, selected records…
  - Livewire serializes them into a snapshot, and every interaction POSTs the snapshot plus updates, re-hydrates, re-builds all schemas and re-renders HTML.
  - The port needs explicit state transport, e.g. Inertia partial reloads / JSON endpoints carrying `{statePath → value}`, plus a server-side "rebuild schema from state" step.
- **`live()` / deferred `wire:model`:**
  - Deferred fields only sync with the next request. `live()` triggers a full schema re-evaluation round-trip.
  - The port needs a "reactive field" protocol: POST the current form state with the changed path, then receive a re-evaluated schema JSON (visibility, options, labels, disabled flags, `$set` side effects) and errors. Field-level opt-in via `live` is needed to avoid chattiness.
  - Partial rendering (`partiallyRenderComponentsAfterStateUpdated`, `skipRenderAfterStateUpdated`) maps to returning only affected component JSON.
- **Closures as configuration:**
  - Configuration closures are re-evaluated on each request with reflection-based DI by parameter **name** (`$state`, `$get`, `$set`, `$record`, `$operation`, `$livewire`, `$component`, `$data`, `$arguments`, `$selectedRecords`, `$mountedActions`…).
  - Go has no parameter-name reflection. Replace this with a typed context struct per context (e.g. `FieldCtx{State, Get, Set, Record, Operation, Component, Page}`, `ActionCtx{Data, Arguments, Record, SelectedRecords, Schema, Parent}`) and `func(ctx) T` options.
- **`$livewire` access:** many closures reach into the page component (`$livewire->ownerRecord`, `$this->record`). This needs an explicit page/context handle.
- **Action stack in client state:**
  - `mountedActions` (name, arguments, context, data) is a Livewire property. Actions are *re-resolved by name* on each request from the page's action registry, the table record, the schema component path and parent actions.
  - The port must define stable action addressing (page, table row, schema path, nested chain) and a mount/submit endpoint pair, keeping the stack client-side (or signed) and re-authorizing on submit.
- **Model restoration:** Livewire re-hydrates Eloquent models between requests. Filament re-queries the page `$record` through the resource query, but relation-manager owner records and widgets rely on Livewire restoration, a documented security gap. A stateless Go port must reload records by key through scoped queries on every request.
- **URL-synced state:** `#[Url]` properties (`filters`, `search`, `sort`, `tab`, `action`, `tableAction`…) become Inertia query params.
- **Session persistence:** `persistXInSession` becomes a server session store keyed by table identifier.
- **Alpine-driven client features:**
  - `hiddenJs` / `visibleJs` / `afterStateUpdatedJs` / `Text::js` are JS expressions with `$get` / `$set`.
  - Input masks, JS select, date picker, file upload (FilePond temp uploads via Livewire `WithFileUploads`), rich editor (TipTap), markdown editor, charts (Chart.js), modals and slide-overs, dropdowns, key bindings (Mousetrap), unsaved-changes alert, SPA `wire:navigate`.
  - Most become React/shadcn components. File uploads need their own temporary-upload endpoint.
- **Lazy loading and polling:** `lazy()` widgets, relation managers and schemas; `poll('10s')`; `$pollingInterval` for widgets, stats, notifications. Use Inertia deferred props or polling plus partial reloads.
- **Events:** `dispatch()` Livewire events (global search actions, notification actions, `open-modal`, refresh sidebar) need an event bus on the React side.
- **Blade views and render hooks:** render hooks return HTML strings or Blade views. The port needs slot names mapped to React components or server-provided component descriptors.
- **Rate limiting:** keyed on the Livewire component class plus the method and mounted-actions JSON.
- **Exposed methods** (`#[Exposed]` field methods callable from JS, v5): an RPC endpoint per component path.
- **Persistent middleware:** "persistent" middleware exists because Livewire update requests skip route middleware. In an Inertia/Go port all requests go through the router, so the distinction largely disappears.
- **v5 renderer contract worth mirroring:** JS-framework fields get `host`, `props {value, onChange, onBlur, id, isDisabled, isReadOnly, isRequired, isInvalid, ariaDescribedBy, configuration}` and `utilities {$get, $set, $statePath, $state, $wire}`, and return `{update, destroy}`. This is effectively the props contract a React-native port would give every field.

## Lifecycles worth copying

1. **Schema state lifecycle:**
   1. `fill` with default or formatted values, casts, then `afterStateHydrated`, with relationship loading.
   2. Interaction: `afterStateUpdated` with `$old` / `$set`, optionally live.
   3. Re-evaluate the dynamic config.
   4. `getState`: validate (hidden skipped, rule set built from field methods) → `beforeStateDehydrated` → `dehydrateStateUsing` / `mutateDehydratedState` → drop `dehydrated(false)` / `saved(false)` keys.
   5. Persist the owner record.
   6. `saveRelationships` (fields and layouts that own a relationship save after the owner exists).
   - Model it as a component tree with a path-addressed state map, pure "evaluate config given ctx" functions, and explicit phase hooks.
2. **Resource page pipelines:**
   - Create: authorize → tx → beforeValidate → validate+dehydrate → afterValidate → `mutateFormDataBeforeCreate` → beforeCreate → `handleRecordCreation` → saveRelationships → afterCreate → events → commit → notification → redirect (or create-another reset).
   - Edit: fill via `mutateFormDataBeforeFill`, and save via `mutateFormDataBeforeSave` → `handleRecordUpdate`.
   - `Halt` (stop, keep the UI) vs `Cancel` (stop, close) as control-flow signals, with per-signal rollback choice.
3. **Action lifecycle:** mount (authorize, `beforeFormFilled`, fill, `afterFormFilled`, run immediately if modal-less) → submit (re-authorize the whole stack, rate limit, tx, `beforeFormValidated`, validate, `afterFormValidated`, set data, `before`, `action`, `after`, success/failure notification + redirect) → unmount. Nested stack with parent-data access, `cancelParentActions`, `replaceMountedAction` chaining, and URL deep-linking that never auto-executes.
4. **Authorization mapping:** policy abilities → pages and actions (`viewAny`/`create`/`update`/`view`/`delete(Any)`/`forceDelete(Any)`/`restore(Any)`/`reorder`/`replicate`), re-checked on every request; strict mode for missing policies; bulk `*Any` with an opt-in per-record check.
5. **Table query pipeline:** resource `getEloquentQuery` (tenant scope) → tab `modifyQueryUsing` → `modifyQueryUsing` → filters (`baseQuery`, then each filter's `query` with form `$data`) → search (global + per-column, term splitting) → sort (default + persisted) → grouping order → pagination. State comes from URL, then session, then defaults.
6. **Import and export as batched jobs:** chunked rows, per-row validate/fill/save hooks, failed-row CSV, completion notification to the initiating user via DB notifications. Cleanly portable to Go workers.
7. **Tenancy:** route-param or domain tenant resolution → `canAccessTenant` check → query scope + auto-association on create → tenant-aware URL generation everywhere (`getUrl(tenant:)`).
8. **Panel boot:** request matches the panel route → current panel set → middleware (persistent and non-persistent) → `canAccessPanel` → MFA required check → tenant resolution → plugin `boot()` + `bootUsing`. Navigation is built lazily from registered resources and pages, filtered by `canAccess`.
