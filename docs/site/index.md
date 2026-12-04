# Tungsten

Tungsten is an admin panel framework for [Laravel for Go](https://go.laravel.com), in the style of Filament. You describe panels, resources, forms, tables, actions and widgets in Go. The browser draws them with Inertia, React and shadcn/ui.

```go
panel.New[models.User]("admin").
	Brand("Blog Admin").
	Resources(resource.New[models.Post](PostResource{}))
```

That panel serves a list, create, edit and view page for posts at `/admin/posts`, with its own login page, navigation and dashboard. The current version is `1.0.0-rc.1`.

## How a page is drawn

Go owns behaviour. Each request runs your resource definition on the server and sends a page description to the browser: a tree of nodes such as `field.text-input`, `column.text` or `widget.stats`, with their props. Every panel page renders one Inertia component, `tungsten/Page`, which looks up a React renderer for each node and draws it.

Validation, authorization, queries and actions run on the server. Conditions such as `VisibleWhen` run in both places, so the form reacts as the user types and the server checks the same rule on submit.

## The three parts

| Part | What it is | Who owns it |
|---|---|---|
| `github.com/florinp/tungsten` | The Go module: panels, resources, forms, tables, actions, widgets, auth, the install commands. | The framework. Update it with `go get`. |
| `@tungsten-admin/core` | A headless npm package: the wire types, the renderer registry, and the form, table, action and widget hooks. It has no markup. | The framework. `tungsten:install` pins its exact version. |
| The `@tungsten` shadcn registry ([florinp/tungsten-registry](https://github.com/florinp/tungsten-registry)) | The React components: the shell, fields, columns, entries, modals and widgets, built on shadcn/ui. | You. They are copied into your app. |

The registry items are installed into your app as source files:

- `resources/js/components/tungsten/`: the shell and every built-in renderer.
- `resources/js/pages/tungsten/Page.tsx`: the one Inertia page every panel page renders.
- `resources/js/tungsten.tsx`: where you register your own components. It is installed once and never replaced.

These files are yours to edit, as with any shadcn component. `.tungsten-lock.json` records the hash of each file as it was installed, so [upgrades](./upgrading.md) can tell your edits apart from pristine files.

## A sample app

The repository's `examples/blog` is a Laravel for Go app with two panels. It uses every field, column, entry and widget type, a custom data source, custom pages and an example plugin. Most examples in these docs come from it.

## Next steps

- [Install Tungsten](./installation.md) into a Laravel for Go app.
- Build a [panel](./panels.md) and its first [resource](./resources.md).
