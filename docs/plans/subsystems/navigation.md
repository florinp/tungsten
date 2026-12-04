# Subsystem: Navigation

Navigation builds the panel's sidebar tree, breadcrumbs and user menu from what was registered. That covers resources, custom pages, items added by plugins and explicit items. Unlike Filament, nothing is discovered from directories: an item exists because something was registered (fixed decision 6). The server computes the whole tree per request, filtered by authorization, and ships it in the shared `tungsten.navigation` prop. The shadcn `Sidebar` renders it.

**Status**

| Feature | Status | Reason |
|---|---|---|
| Items from resources and custom pages; groups; sort; icons | v1 | Every panel needs it |
| Badges (count, colour, tooltip) as a deferred prop | v1 | ADR-001 `tungsten.badges` |
| Explicit items (`NavItem`) and groups (`NavGroup`, collapsible) | v1 | Links to app pages and external tools |
| Nesting under a parent item (one level) | v1 | Cheap with `SidebarMenuSub` |
| Breadcrumbs | v1 | Generated from resource, record and page |
| User menu (profile, logout, custom items, locale and appearance switchers) | v1 | |
| Collapsible sidebar (icon mode, offcanvas on mobile) | v1 | Built into shadcn `Sidebar` |
| Clusters (sub-navigation between grouped pages) | later | A layout variant. Breadth of fields matters more (00) |
| Record sub-navigation (tabs between a record's pages) | later | Listed under resources in 00 |
| Top navigation layout | later | A layout variant; shadcn `navigation-menu` is missing on the aria base (research/shadcn.md §5) |
| Global search (`mod+k`, cmdk) | M12 | Needs a per-resource search contract; `/-/search` is reserved (ADR-011) |
| Full navigation override callback | v1 | `panel.NavigationUsing(fn)` for full control |

## Responsibilities

- Collect navigation entries from:
  - resources (`resource.Config.Navigation`)
  - custom pages (`CustomPage.Navigation`)
  - `panel.NavigationItems`
  - plugins (`panel.Registrar.NavigationItems`)
- Filter entries per request: a resource item needs `Can(ViewAny)`, and a page item needs its `Can` function. Hidden entries are not sent.
- Order groups (registration order of `NavigationGroups`, then first appearance) and items (`Sort`, then label).
- Mark the active item from the current route name. A resource item is active on every route `<panel>.<slug>.*`.
- Compute breadcrumbs for every page kind.
- Resolve badge values in a deferred prop group, so the first paint does not wait for count queries.
- Build the user menu.

**Not responsible for:** URL generation (`panels.md`), page authorization itself (`resources-and-pages.md`; navigation only mirrors it), or global search (later).

## Go API sketch

```go
package resource

type Nav struct {
	Label  string      // default: plural model label
	Group  string      // matches a panel.NavGroup label, or creates one
	Icon   icon.Name   // icon.FileText; Lucide names (theming-and-i18n.md)
	Sort   int
	Parent string      // label of a parent item in the same group (one level)
	Hidden bool        // register routes but no navigation item
}

// Optional: a badge on the resource's item. Runs in the deferred "badges" group.
type WithNavigationBadge interface {
	NavigationBadge(c Context) (panel.Badge, error)
}
```

```go
package panel

type Badge struct {
	Text    string       // "12"; empty hides the badge
	Color   theme.Color  // theme.Danger, theme.Gray, ...
	Tooltip string
}

type NavGroup struct{ /* ... */ }
func Group(label string) *NavGroup
func (g *NavGroup) Icon(i icon.Name) *NavGroup
func (g *NavGroup) Collapsible(on bool) *NavGroup     // default true
func (g *NavGroup) Collapsed() *NavGroup              // start collapsed

type NavItem struct{ /* ... */ }
func Item(label string) *NavItem
func (i *NavItem) URL(url string) *NavItem            // absolute, or panel-relative when it starts with "/"
func (i *NavItem) Route(name string, params ...any) *NavItem  // resolved with urls.Route per request
func (i *NavItem) Icon(n icon.Name) *NavItem
func (i *NavItem) Group(label string) *NavItem
func (i *NavItem) Sort(n int) *NavItem
func (i *NavItem) NewTab() *NavItem
func (i *NavItem) Badge(fn func(ctx context.Context) (Badge, error)) *NavItem
func (i *NavItem) ActiveWhen(routePatterns ...string) *NavItem  // matched with r.RouteIs
func (i *NavItem) VisibleUsing(fn func(ctx context.Context) bool) *NavItem

type MenuItem struct{ /* ... */ }
func MenuLink(label, url string) *MenuItem
func MenuAction(a action.Any) *MenuItem               // runs through /-/actions like any action
func MenuSeparator() *MenuItem

// Full override: receives the computed tree and may reorder, drop or add.
func (p *Panel[U]) NavigationUsing(fn func(ctx context.Context, tree *Tree) error) *Panel[U]
```

**Usage:**

```go
panel.New[models.User]("admin").
	NavigationGroups(
		panel.Group("Content").Icon(icon.Newspaper),
		panel.Group("Settings").Collapsed(),
	).
	NavigationItems(
		panel.Item("Docs").URL("https://docs.acme.test").Icon(icon.BookOpen).NewTab().Sort(99),
	).
	UserMenu(panel.MenuLink("Billing", "/billing"))
```

```go
func (PostResource) NavigationBadge(c resource.Context) (panel.Badge, error) {
	n, err := model.Query[models.Post]().Where("status", "=", "draft").Count(c)
	if err != nil { return panel.Badge{}, err }
	return panel.Badge{Text: strconv.Itoa(n), Color: theme.Warning, Tooltip: "Drafts"}, nil
}
```

`(*model.Builder[T]).Count(ctx) (int, error)` exists (src: model/query.go:625).

## Wire / TypeScript

```ts
export interface NavGroup {
    label: string | null;          // null: ungrouped items at the top
    icon?: IconName;
    collapsible: boolean;
    collapsed: boolean;            // initial state; the client remembers the user's choice
    items: NavItem[];
}
export interface NavItem {
    id: string;                    // "resource.posts", "page.settings", "item.docs"
    label: string;
    url: string;
    icon?: IconName;
    active: boolean;               // computed on the server from the route name
    newTab?: boolean;
    badge?: string;                // key into tungsten.badges, e.g. "resource.posts"
    children?: NavItem[];          // one level
}
export interface Badge { text: string; color: SemanticColor; tooltip?: string }
export type Badges = Record<string, Badge>;   // tungsten.badges (deferred group "badges")
export interface Crumb { label: string; url?: string }   // page.breadcrumbs (ADR-001)
export type MenuItem =
    | { kind: 'link'; label: string; url: string; icon?: IconName }
    | { kind: 'action'; action: WireNode }
    | { kind: 'separator' };
```

**React contract.** The registry files are:

- `components/tungsten/shell/app-sidebar.tsx` (sidebar)
- `nav-main.tsx` (groups and items)
- `nav-user.tsx` (user menu)
- `site-header.tsx` (breadcrumbs and the sidebar trigger)

They receive no props. They read `useShell()`, `useBadges()` (a deferred prop that renders a `Skeleton` until loaded), and `usePageMeta()` for breadcrumbs. Links use Inertia `<Link prefetch>` for hover prefetching (research/inertia-client.md §4.7).

**Sidebar state.** shadcn's `SidebarProvider` persists open/closed in a `sidebar_state` cookie (research/shadcn.md §8, "Sidebar"). Laravel for Go encrypts cookies by default through `middleware.EncryptCookies{Except}` (research/laravel-go.md Part B §4). A cookie written by the browser would fail decryption; what EncryptCookies does with an undecryptable cookie is UNVERIFIED. **Decision:** run `SidebarProvider` as a controlled component (`open`, `onOpenChange`), persisted in `localStorage['tungsten.sidebar']`. Collapsed groups persist under `localStorage['tungsten.nav.<group>']`.

## shadcn components

- `sidebar` (`SidebarProvider`, `Sidebar`, `SidebarHeader`, `SidebarContent`, `SidebarGroup`, `SidebarGroupLabel`, `SidebarMenu`, `SidebarMenuItem`, `SidebarMenuButton`, `SidebarMenuBadge`, `SidebarMenuSub`, `SidebarFooter`, `SidebarRail`, `SidebarTrigger`)
- `collapsible` (collapsible groups, as in the `sidebar-02` block; research/shadcn.md §5, "Blocks")
- `breadcrumb`
- `dropdown-menu` and `avatar` (user menu)
- `badge`
- `tooltip` (icon mode)
- `skeleton`
- `separator`

Later: `command` + `dialog` (global search, `cmdk`), `kbd`. Gap: none.

## Server behaviour

Per request, inside `panel.Share` (`panels.md`):

1. Collect entries from resources, pages, panel items and plugin items. Each carries a stable ID.
2. Authorize each entry:
   - resources: `Can(ctx, resource.ViewAny, nil)` through `panel.Before`, then the resource's `Can` (ADR-010)
   - pages: `CustomPage.Can`
   - items: `VisibleUsing`
3. Resolve URLs with `urls.Route(ctx, name, params...)` (https://laravel.com/go/docs/urls#urls-for-routes). The tenant parameter is added automatically (later).
4. Mark the active item with `r.RouteIs(pattern)` (https://laravel.com/go/docs/routing#accessing-the-current-route).
5. Group, sort and nest the entries, then apply `NavigationUsing` if set.
6. Register `tungsten.badges` as `inertia.Defer(func(ctx) (Badges, error), "badges")` (https://laravel.com/go/docs/inertia#deferred-props). Each badge callback runs with a 2-second timeout. A failing badge is logged and omitted; it never fails the page.
7. Breadcrumbs per page kind:

   | Page | Crumbs |
   |---|---|
   | List | Resource plural label |
   | Create | Resource plural label (link) › "Create" |
   | Edit | Resource plural label (link) › record title (link to view if it exists) › "Edit" |
   | View | Resource plural label (link) › record title |
   | Custom | Group › page title |

   The record title comes from `Config.RecordTitle` (a state key) or the optional `RecordTitle(rec T) string` (`resources-and-pages.md`).

Badges can be live: when broadcasting is configured, `inertia.Defer(...).Live(event)` refreshes them when an event arrives (https://laravel.com/go/docs/inertia#live-props). Otherwise there is no automatic refresh; v1 has no badge polling.

## Dependencies

- **Subsystems:** `panels.md` (shared prop, middleware), `resources-and-pages.md` (`Config.Navigation`, `RecordTitle`, `Can`), `auth-and-mfa.md` (profile and logout menu items), `theming-and-i18n.md` (icons, labels, appearance switcher).
- **Laravel for Go:** `urls.Route` (https://laravel.com/go/docs/urls#urls-for-routes), `r.RouteIs` (https://laravel.com/go/docs/routing#accessing-the-current-route), `inertia.Defer` and `.Live` (https://laravel.com/go/docs/inertia#deferred-props, #live-props).

## Testing

- `tungstentest.Panel(c, "admin").Get("/").AssertNavigation(func(n tungstentest.Nav))` with `n.HasItem("Content", "Posts")`, `n.Missing("Users")` and `n.Active("resource.posts")`.
- `AssertBadge("resource.posts", "3")` loads the deferred group with `LoadDeferredGroups("badges")` (https://laravel.com/go/docs/inertia#testing-partial-reloads).
- `AssertBreadcrumbs("Posts", "Hello world", "Edit")`.

## Open questions

1. **Should navigation be cached per user?** Recommended: no in v1. It is computed per request from in-memory definitions plus cheap `Can` calls; only badges touch the database, and they are deferred.
2. **What about ungrouped items, at the top or the bottom?** Recommended: the top, as in Filament.
3. **Should the server send the active flag, or should the client compute it?** Recommended: the server sends it. The client re-derives it after a client-side visit only when the shared prop was not reloaded, which cannot happen because shared props come with every visit.
4. **Do icons come from a fixed set or any Lucide name?** Recommended: any Lucide name, as a `string` type `icon.Name` with constants for common icons. The registry's `icon.tsx` maps names to a lazily imported `lucide-react` icon (`theming-and-i18n.md`).

## As built (M5)

- `NavigationGroups(panel.Group("Content").Icon(icon.Inbox), panel.Group("Examples").Collapsible())` declares groups in order; undeclared groups follow in the order they first appear. `Collapsed()` starts a group folded.
- `NavigationItems(panel.Item(label, url).Icon(…).Group(…).Sort(…).NewTab().ActiveOn(…).VisibleWhen(…).Badge(fn))` adds custom links. `UserMenu(panel.MenuLink(…), panel.MenuSeparator())` adds user-menu entries between the profile link and Sign out. `NavigationUsing(fn)` adjusts the built groups.
- Item IDs are `dashboard`, `resource.<slug>` and `item.<n>`. Badges come from a resource's `NavigationBadge(ctx)` or an item's `Badge(fn)`, and load as the deferred prop `tungsten.badges` (group `badges`), so a slow count never holds up the page; a failing badge is reported and left out.
- S15: the sidebar's open state is in `localStorage['tungsten.sidebar']`, and each collapsible group's in `localStorage['tungsten.nav.<label>']`.

## As built (M10)

- In a panel with tenancy, every navigation URL, the brand link, breadcrumbs and the profile link carry the tenant, and the sidebar header shows `TenantSwitcher` (`components/tungsten/tenant-switcher.tsx`) under the brand. Its menu lists the user's tenants, each linking to that tenant's dashboard, then the tenant menu: "Team settings" when the profile page is on and `CanEditProfile` allows, "New team" when registration is on. With more than ten tenants it is a popover with a search box (`filterTenants` in core), not `command`.
- Core's `useTenant()` returns `tungsten.tenant`, or undefined in a panel without tenancy.

## As built (M12)

- `panel.GlobalSearch()` turns the search on and shares `tungsten.search` (`{keys, url}`); `GlobalSearchKeys(...)` changes the shortcuts (default `mod+k`). The topbar shows a search button only when the panel enables it and the `global-search` item is installed (`shell.global-search` renderer). The dialog is shadcn `Command` in `Dialog`, cmdk 1.1.1 with its own filtering off, loaded lazily on first open.
- `GET /{panel}/-/search?q=` (throttled at 240 a minute) answers `wire.SearchResults`: groups per resource in navigation order. A resource takes part when `Config.GlobalSearch` lists attributes (fields, or belongs_to fields such as `author.name`). Each word must match one attribute. A group holds at most `GlobalSearchLimit` results (default 5), ordered by the record title, and only resources the user may list (`ViewAny`) answer, through the resource's scoped query, so the tenant applies. Terms over 200 characters are 400. Results link to the view page, else edit, else the list; `GlobalSearchDetails` adds lines.
- A panel with `GlobalSearch()` and no searchable resource fails at startup, and so does an attribute that is not a field.
