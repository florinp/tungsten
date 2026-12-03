# Plugins

A plugin adds resources, pages, widgets, navigation, render hooks, middleware and translations to a panel. It is one Go module, plus a shadcn registry of its own when it has React components, plus migrations when it stores data. The repository's `examples/plugins/announcements` is a complete example.

## Using a plugin

Two commands install one:

```sh
go get github.com/florinp/tungsten/examples/plugins/announcements
laravel tungsten:plugin @announcements=https://example.com/r/{name}.json @announcements/banner
```

Then add it to a panel and run its migrations:

```go
panel.New[models.User]("admin").
	Plugins(announcements.New().NavigationGroup("Content").NavigationSort(3))
```

```sh
laravel migrate
```

`tungsten:plugin` prints the import line for the plugin's components. Add it to `resources/js/tungsten.tsx`:

```tsx
import { defineAdmin } from '@tungsten-admin/core';
import { components as announcements } from '@/components/announcements/register';

export default defineAdmin({
  components: {
    ...announcements,
  },
});
```

## Writing a plugin

A plugin implements `plugin.Plugin`: an `ID` and a `Register` method that adds its parts through `panel.Registrar`.

```go
type Plugin struct {
	group  string
	sort   int
	banner bool
}

var (
	_ plugin.Plugin = (*Plugin)(nil)
	_ plugin.Booter = (*Plugin)(nil)
)

// New returns the plugin, with the banner on.
func New() *Plugin { return &Plugin{banner: true} }

// NavigationGroup puts the resource in the navigation group name.
func (p *Plugin) NavigationGroup(name string) *Plugin {
	p.group = name

	return p
}

func (*Plugin) ID() string { return "announcements" }

// Register adds the resource, the banner and the plugin's strings.
func (p *Plugin) Register(r panel.Registrar) error {
	r.Resources(resource.New[Announcement](announcementResource{group: p.group, sort: p.sort})).
		Translations(translations)
	if p.banner {
		r.RenderHook(hook.ContentStart, layout.Custom("announcements.banner").PropsUsing(banner))
	}

	return nil
}
```

A plugin is a value, so it carries its own configuration through methods such as `NavigationGroup`. One panel may use the same plugin type twice with different IDs.

`panel.Registrar` has `ID`, `Path`, `Resources`, `Pages`, `Widgets` (added to the dashboard), `NavigationGroups`, `NavigationItems`, `UserMenuItems`, `RenderHook`, `ScopedRenderHook`, `Middleware`, `Translations` and `Plugin(id)`, which returns another plugin of the panel to read its configuration.

`Register` runs each time the app starts, before the panel is checked. It must add the same things every time. The app's own settings come first, then each plugin in list order. An empty or duplicate plugin ID, or an error from `Register`, stops the app.

### Boot

A plugin that also adds app-level parts, such as migrations, commands, jobs or routes, implements `plugin.Booter`. `Boot` gets the Laravel for Go package registrar:

```go
// Boot adds the plugin's migration to the app.
func (*Plugin) Boot(app *laravel.Registrar) error {
	app.Migrations(Migrations...)

	return nil
}
```

`Boot` runs once per plugin ID, before the panels are checked, even when several panels use the plugin. Laravel for Go may register a package more than once, so `Boot` must also add the same things each time.

### Translations

`Registrar.Translations(fsys)` adds the plugin's `<locale>.json` catalogues. They are sent to the browser, so the plugin's React components can use `useT()`. The app's catalogues win over a plugin's, so an app can reword a plugin's strings. See [Translations](./i18n.md).

## Render hooks

A render hook places components in a named slot of the shell or a page. Apps use them through the panel; plugins through the registrar:

```go
panel.New[models.User]("admin").
	RenderHook(hook.SidebarFooter, layout.Custom("app.version").Props(map[string]string{"version": panel.Version}))
```

Hook components are rendered on the server for each request, so their conditions apply. `layout.Custom(key).PropsUsing(fn)` computes the component's config each time, such as the active announcements. A hook may not hold a form field.

The slots, as `hook.Name` constants:

| Area | Slots |
|---|---|
| Shell | `BodyStart`, `BodyEnd`, `SidebarStart`, `SidebarNavStart`, `SidebarNavEnd`, `SidebarFooter`, `TopbarStart`, `TopbarEnd`, `UserMenuBefore`, `UserMenuAfter`, `Footer` |
| Page | `ContentStart`, `ContentEnd`, `PageHeaderActionsBefore`, `PageHeaderActionsAfter`, `PageHeaderWidgetsBefore`, `PageFooterWidgetsAfter` |
| List and table | `ListTableBefore`, `ListTableAfter`, `TableToolbarStart`, `TableToolbarEnd` |
| Form and modal | `FormBefore`, `FormAfter`, `ModalSchemaBefore`, `ModalSchemaAfter` |
| Login | `AuthLoginFormBefore`, `AuthLoginFormAfter` |

Guests see only the login slots. An unknown slot name is a startup error. There is no slot in `<head>`; use `head.Merge` in a middleware.

`ScopedRenderHook(name, scope, components...)` limits a hook to some pages:

```go
panel.New[models.User]("admin").
	ScopedRenderHook(hook.FormBefore, hook.ScopeResource("posts"), layout.Custom("app.post-tips"))
```

The scopes are `hook.ScopeResource(slug)`, `hook.ScopePage(kind)` (such as `"resource.edit"`, `"dashboard"`, `"custom"` or `"auth.login"`) and `hook.ScopeRoute(pattern)` (such as `"admin.posts.*"`).

The registry's shell draws each slot with `<HookSlot name="..." />` from `@tungsten-admin/core`.

## The plugin's registry

A plugin with React components ships a shadcn registry. The announcements plugin's `registry.json` has one item, `banner`, with two files:

```json
{
  "name": "banner",
  "type": "registry:block",
  "dependencies": ["lucide-react"],
  "registryDependencies": ["alert", "button"],
  "files": [
    { "path": "registry/announcements/banner.tsx", "type": "registry:component", "target": "@components/announcements/banner.tsx" },
    { "path": "registry/announcements/register.ts", "type": "registry:lib", "target": "@components/announcements/register.ts" }
  ]
}
```

`register.ts` exports `components`, keyed as the Go code refers to them, with their kind:

```ts
import type { ComponentEntry } from '@tungsten-admin/core';
import { AnnouncementsBanner } from '@/components/announcements/banner';

export const components: Record<string, ComponentEntry> = {
  'announcements.banner': { kind: 'layout', component: AnnouncementsBanner },
};
```

Build it with `npx shadcn build registry.json -o public/r` and serve `public/r`. Its URL, with a `{name}` placeholder, is what users pass to `tungsten:plugin`.

`tungsten:plugin` adds the namespace to `components.json`, installs the items without overwriting existing files, and records the files they wrote in `.tungsten-lock.json` under the namespace. The namespace must be lower-case kebab case and may not be `@tungsten` or `@shadcn`. See [Commands](./commands.md#tungsten-plugin).

## Testing a plugin

`tungstentest/testuser` is a small app for testing a plugin without one of your own. See [Testing](./testing.md#testing-a-plugin).
