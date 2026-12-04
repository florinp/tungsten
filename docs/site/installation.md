# Installation

## Requirements

- Go 1.27 or later.
- Node.js and npm, for the app's Vite frontend.
- A Laravel for Go app with a React frontend, made with `laravel new --go`.

The current version is `0.2.3`. Tungsten's major and minor version follow Laravel for Go's, so 0.2.x works with `go.laravel.com` v0.2.x; the patch version is Tungsten's own. The version is the value of `panel.Version`, and the installer pins the npm package and the registry to it.

## Add the Go module

```sh
go get github.com/florinp/tungsten
```

## Register a panel

Panels are served by one Laravel for Go package, `tungsten.New`. List it in `Packages` in `bootstrap/app.go`:

```go
import (
	"github.com/florinp/tungsten"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"

	"app/admin"
	"app/models"
)

func Options() laravel.Options {
	return laravel.Options{
		// ...
		Packages: []laravel.Package{
			tungsten.New(
				panel.New[models.User]("admin").
					Resources(resource.New[models.Post](admin.PostResource{})),
			),
		},
	}
}
```

`tungsten.New` takes any number of panels. The blog passes two: `tungsten.New(admin.Panel(), writer.Panel())`.

The package checks every panel when the app starts. A form field that is not a column of the model, a table filter on a missing column or a resource without `Can` under `StrictAuthorization` stops the app with a list of every problem.

The user type, here `models.User`, is the model your app signs in with `auth.Session[models.User]`. See [Authentication](./auth.md) for who may open a panel.

## Install the admin UI

```sh
laravel tungsten:install
```

The command asks no questions. It:

1. Runs `shadcn init` if the app has no `components.json`.
2. Picks the base adapter for the `style` in `components.json`: `slot` for `base-*` styles, `slot-radix` for `radix-*` ones.
3. Installs `@tungsten-admin/core` at the framework's exact version.
4. Runs `npx tungsten sync` with the panel and the base adapter from the [GitHub registry](https://github.com/florinp/tungsten-registry) at `v0.2.3`, which installs the registry items and never overwrites a file that exists. It keeps the exact versions the registry pins its npm dependencies to, such as `recharts@3.8.0`. `resources/js/tungsten.tsx` is written on the first install only.
5. Writes `resources/js/components/tungsten/.tungsten-lock.json`.
6. Writes the [agent skills](#agent-skills) to `.agents/skills/`.

Its flags:

| Flag | Default | Use |
|---|---|---|
| `--dry-run` | off | Print each step's command without running it. |
| `--skip-npm` | off | Only check that the app has a frontend; run no npm or npx command. |
| `--base` | `base` | The component library `shadcn init` sets up when the app has none: `base` or `radix`. |
| `--preset` | `nova` | The shadcn preset `shadcn init` uses when the app has none. |
| `--registry` | `florinp/tungsten-registry#v0.2.3` | Where the `@tungsten` items come from: a GitHub repository and ref, or a directory built by the registry's `scripts/build-local.mjs`. |
| `--core` | `@tungsten-admin/core@0.2.3` | The npm package spec of the core package, such as a path to a packed `.tgz`. |
| `--skip-skills` | off | Don't write the agent skills. |

See [Commands](./commands.md) for every command.

## Agent skills

Laravel for Go's starter keeps skills for coding agents in `.agents/skills/` and lists them in `AGENTS.md`. `tungsten:install` adds Tungsten's next to them:

| Skill | Covers |
|---|---|
| `writing-tungsten-panels` | Finding the docs, panels, resources, generators, startup checks, conventions |
| `tungsten-forms-and-infolists` | Fields, layouts, conditions, validation, live fields, uploads, view pages |
| `tungsten-tables-and-actions` | Columns, filters, tabs, actions, modals, exports, imports, data sources |
| `tungsten-widgets-and-pages` | Dashboards, widgets, custom pages |
| `tungsten-auth-and-tenancy` | Access gates, `Can`, sign-in features, tenant scoping |
| `tungsten-frontend` | Custom React components, the installed UI, theming, upgrades |
| `testing-tungsten-panels` | `tungstentest` |

The skills send the agent to these docs, as Markdown in the Go module at the version the app uses (`.agents/skills/writing-tungsten-panels/scripts/docs-path.sh` prints where), so it reads the real API instead of guessing from Filament. The command doesn't edit `AGENTS.md`: it prints the lines that list the skills, to paste under the Laravel for Go ones.

The skills are yours to edit. The lock records each file's hash, so [`tungsten:upgrade`](./upgrading.md#agent-skills) replaces only the ones you haven't changed.

## Add the head script

Paste the script `tungsten:install` prints into `resources/views/app.html`, right after <code v-pre>{{.Head}}</code>. It sets dark mode, text direction and language before the first paint, so a dark panel does not flash white on reload. On pages outside a panel it does nothing.

```html
<head>
    {{viteReactRefresh}}
    {{vite "resources/js/app.tsx" (print "resources/js/pages/" .Component ".tsx")}}
    {{.Head}}
    <script>
    (function () {
        var d = document.documentElement;
        function meta(name) {
            var el = document.querySelector('meta[name="' + name + '"]');
            return el && el.content;
        }
        var policy = meta('tungsten-dark-mode');
        if (!policy) return;
        if (meta('tungsten-dir')) d.dir = meta('tungsten-dir');
        if (meta('tungsten-locale')) d.lang = meta('tungsten-locale');
        var mode = policy === 'off' ? 'light' : policy;
        if (policy !== 'off') {
            try { mode = localStorage.getItem('tungsten.appearance') || mode; } catch (e) {}
        }
        var dark = mode === 'dark' || (mode === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches);
        d.classList.toggle('dark', dark);
    })();
    </script>
</head>
```

The same script is the Go constant `tungsten.HeadScript`.

## Migrate

```sh
laravel migrate
```

Run it before creating a user, and again after turning on a panel feature that brings its own tables, such as database notifications or MFA.

## Create an admin user

```sh
laravel make:tungsten-user
```

See [Commands](./commands.md#make-tungsten-user) for its options. Any existing user works too, as long as the panel's [Access gate](./auth.md#who-may-open-a-panel) lets them in.

## Run the app

```sh
laravel dev
```

`laravel dev` starts the app, a queue worker and Vite. Open `/admin` and sign in.

## Scheduled tasks

The package schedules `tungsten:prune-uploads` hourly. It deletes files that [file uploads](./forms.md#file-uploads) staged more than a day ago and no form saved. Run the app's scheduler in production for it to run.
