# ADR-003: Frontend distribution with shadcn/ui

- **Status:** Accepted (planning). Two parts need a spike in Milestone 1 (see "Spikes").
- **Related:** ADR-001 (wire protocol), ADR-011 (single page component), `subsystems/plugins-and-extensibility.md`, `subsystems/console-generators.md`

## Context

shadcn/ui components are source files that the shadcn CLI copies into the host app, and the developer owns and edits them (research/shadcn.md §10). A framework, by contrast, has to ship upgrades. The research adds facts that make this harder than it first looks:

1. **Three primitive bases.** A host app may be on Base UI (the default since July 2026), Radix, or React Aria. The same `@/components/ui/dialog` import hides different APIs: `asChild` on Radix, `render` on Base UI. Aria has no Menubar or Navigation Menu (research/shadcn.md §1 "Primitive library", "Implications" 1).
2. **Install-time rewriting.** There are eight visual styles, plus prefix, icon-library, RTL and `cn` transforms, all applied when a file is installed (research/shadcn.md §1, §9 "Transforms by file type"). Code compiled ahead of time never gets these transforms.
3. **No upgrade mechanism for copied code.** There is no lockfile, no version tracking and no three-way merge. The tools are `add X --diff`, `add X --overwrite`, codemods and agent skills (research/shadcn.md §4, §10).
4. **Prompts.** `shadcn add` prompts per differing file unless `--overwrite` is given, and `-y` does not suppress that prompt. The programmatic `addRegistryItems()` from `shadcn/registry` never prompts and skips existing files unless `overwrite` is set (research/shadcn.md §4).
5. **Page targets.** A Go host has no `composer.json`, so the CLI detects it as `vite`, and `registry:page` files are silently skipped. `registry:file` items with `~/` targets are copied verbatim, and `@components/` target placeholders resolve to the host's configured directories (research/shadcn.md §9 "target").
6. **Registry URL templates.** `components.json` `registries` URL templates may contain `{style}`, which is replaced with the project's style, for example `base-nova` or `radix-luma`. The style value therefore encodes the primitive base (research/shadcn.md §2, §9 "Namespaces").
7. **Page resolution.** The host app's page resolution, root view and `AssertInertia` all require page files under `resources/js/pages` (research/laravel-go.md Part A; research/inertia-client.md §2).
8. **Second Inertia app.** A second Inertia client with its own asset version on routes that also run the app's `inertia.Middleware` hits a 409 loop. The middleware returns 409 before the handler whenever versions differ (src: inertia/inertia.go `Handle`).

## Options

Each option answers the same six questions:

1. How does a framework update reach files the developer edited?
2. What happens when the host's shadcn components differ from what the framework expects?
3. How does the host's page resolver find framework pages?
4. How does a developer register a custom React component by key?
5. How do the Go module and the frontend stay on matching versions?
6. Does the Go CLI run `shadcn init` and `shadcn add`?

### Option 1: the framework publishes its own shadcn registry (UI lands in the host as source)

| Question | Answer |
|---|---|
| 1. Updates to edited files | Untouched files can be replaced safely. Edited files get a diff and a manual or agent-assisted merge. There is no automatic merge. |
| 2. Host components differ | Our files are installed through the CLI, so they receive the host's style, icon, prefix and RTL transforms. Base differences are handled by serving a per-base variant through `{style}`. Developer edits to `@/components/ui/*` that change props break our files at `tsc` time, not silently. |
| 3. Page resolution | The registry writes `resources/js/pages/tungsten/Page.tsx` (a `registry:file` with a `~/` target). The host's default resolver finds it, and `AssertInertia("tungsten/Page")` passes. |
| 4. Custom components | Registered in a host-owned file, `resources/js/tungsten.tsx`, that the page imports. |
| 5. Version matching | The registry URL is versioned, and every item carries `meta.protocol`. Nothing enforces a match unless we build the check. |
| 6. Go CLI runs shadcn | Yes, it has to. |

Risk: the whole renderer (state handling, the condition evaluator, the action stack) becomes developer-owned source. Bug fixes in logic then need diff and merge on every app, and a developer who "just tweaks" the condition evaluator forks the protocol.

### Option 2: an npm package that imports the host's `@/components/ui/*` through the alias

| Question | Answer |
|---|---|
| 1. Updates to edited files | Framework files live in `node_modules`, so nobody edits them. Updates arrive with `npm update`. Customization is limited to whatever override points we expose. |
| 2. Host components differ | The package is compiled once, against one assumed API, but the host may be on any of three bases and eight styles, with local edits. A Radix-built package calling `<DialogTrigger asChild>` against a Base UI host breaks at runtime. To cover that we would ship three builds and still not survive local edits. TypeScript cannot check our calls against the host's actual component types, because the `.d.ts` files we ship refer to an alias the package cannot see. |
| 3. Page resolution | Either a stub page in `resources/js/pages` that re-exports from the package, or a custom `resolve` with `import.meta.glob` into `node_modules`, which needs `exhaustive: true` (research/inertia-client.md §2, UNVERIFIED for globs rooted in `node_modules`). |
| 4. Custom components | The same registration API as option 1. |
| 5. Version matching | An npm version pinned to the Go module version, plus a runtime check. |
| 6. Go CLI runs shadcn | Yes, for `init` and for the primitives the package imports. |

The package's dist would also contain unresolved `@/components/ui/...` imports. Those resolve only if the host bundler applies its alias inside `node_modules` and excludes the package from dependency pre-bundling, which is fragile (UNVERIFIED against Vite+).

### Option 3: a prebuilt bundle served through `app.Assets`, with its own copy of shadcn compiled in

This is the pattern Laravel for Go documents for packages: build with Vite using `base: '/vendor/<ns>/'`, commit and embed `dist`, so that "applications then need no Node". The docs' own example is "an admin dashboard's scripts" (https://laravel.com/go/docs/packages#building-assets-with-vite). It is therefore the default a package author would reach for, and it has to be rejected on its merits.

| Question | Answer |
|---|---|
| 1. Updates to edited files | `go get -u` updates everything. Nothing is editable, so there is nothing to merge. |
| 2. Host components differ | Irrelevant to correctness: the bundle has its own copy. The admin then never matches the host's style, base or tweaks, and the developer does not own the shadcn components, which goes against the spirit of fixed decision 3. |
| 3. Page resolution | Needs its own root view (`app.Views`) and its own `inertia.Middleware` with its own `Version`. Because of the 409 behaviour, it must run on `app.Bare` routes with a self-assembled stack (session, CSRF, `auth.Session[U]`, Inertia), and it cannot reuse the app's `m.Web` (https://laravel.com/go/docs/packages#routes). |
| 4. Custom components | Hard. The host must build a second bundle that registers into the admin's global registry, and both bundles must share one React instance (an import map or externals). Developers writing React escape hatches get the worst experience of all options. |
| 5. Version matching | Perfect: the assets are embedded in the Go module. |
| 6. Go CLI runs shadcn | No. Node is not even needed in the host. |

### Option 4 (chosen): a hybrid where behaviour ships in npm and the UI ships through the registry

Split the frontend by who should own it:

- **`@tungsten-admin/core` (npm, headless, no UI).** It contains:
  - the generated wire types (ADR-001)
  - the node-type to component registry
  - the condition evaluator (ADR-002)
  - form-state glue on React Hook Form (ADR-004)
  - the eval and options client on Inertia's `http`/`useHttp`
  - the action stack store (ADR-007)
  - table-state hooks (ADR-006)
  - the theme applier (ADR-009)
  - the i18n lookup (ADR-012)
  - a small `tungsten` bin used by the Go installer (see below)

  It imports **no** shadcn components and has no opinion on markup. Developers do not edit it, and it upgrades with npm.
- **The `@tungsten` shadcn registry (UI as source).** It contains every visual component:
  - the shell (Sidebar, header, breadcrumbs, user menu)
  - one React component per field, column, entry, layout, action modal and widget type
  - the table
  - the notification toaster
  - the page entry

  Each component is thin: it reads its `wire.Node` props, calls hooks from `@tungsten-admin/core`, and renders host shadcn components. Developers own and edit these files.

This is the pattern shadcn itself adopted for complex components: "behavior without locking it to a visual style … the hard interaction logic stays tested in one place" (research/shadcn.md §10, the 2026-06 chat components changelog).

## Decision

**Option 4.** The details follow.

### What lands where in the host app

| Path | Source | Owner | Upgraded by |
|---|---|---|---|
| `node_modules/@tungsten-admin/core` | npm | framework | `npm install @tungsten-admin/core@<version>` (run by `tungsten:upgrade`) |
| `resources/js/pages/tungsten/Page.tsx` | registry item `@tungsten/page` (`registry:file`, target `~/resources/js/pages/tungsten/Page.tsx`) | framework (tiny; edits discouraged) | `tungsten:upgrade` (replaced when unmodified) |
| `resources/js/components/tungsten/**` | registry items, `registry:component` files with `@components/tungsten/...` targets | developer | `tungsten:upgrade` (unmodified files replaced; modified files get a diff) |
| `resources/js/components/ui/**` | stock shadcn items pulled in through `registryDependencies` | developer | the developer, with the shadcn CLI as usual |
| `resources/js/tungsten.tsx` | registry item `@tungsten/config` (`registry:file`, installed once) | developer | never touched after install |
| `resources/js/components/tungsten/.tungsten-lock.json` | written by the installer | tooling | `tungsten:install` and `tungsten:upgrade` |

`Page.tsx` is about 20 lines. It imports `AdminPage` from `@/components/tungsten/page` and the developer's `@/tungsten` config, and renders them. Because every admin route renders the same component type, React keeps the shell (sidebar state, open dialogs) mounted across admin visits.

### Registry structure

- `@tungsten/panel`: a meta item that pulls in the shell, the page entry, the config and the v1 field, column, entry, layout and action UI through `registryDependencies`. That list also includes the stock shadcn items we use: `sidebar`, `button`, `input`, `textarea`, `field`, `input-group`, `select`, `native-select`, `combobox`, `checkbox`, `switch`, `radio-group`, `toggle-group`, `popover`, `calendar`, `dialog`, `alert-dialog`, `sheet`, `dropdown-menu`, `table`, `pagination`, `badge`, `card`, `tabs`, `separator`, `skeleton`, `tooltip`, `sonner`, `breadcrumb`, `avatar`, `command`, `scroll-area`, `label`, `collapsible`, `empty`, `spinner`, `kbd`, `chart`, `alert`, `button-group`, `progress`, `item`. `chart` (Recharts) is in the base install because the stats-widget sparkline needs it. The full list is in `02-component-map.md`.
- **Opt-in items for heavy dependencies:**
  - `@tungsten/field-rich-editor` adds Tiptap
  - `@tungsten/field-code-editor` adds CodeMirror
  - `@tungsten/field-file-upload`

  A Go field whose UI item is not installed renders a placeholder that names the `npx shadcn add` command. `tungsten:doctor` lists missing items by scanning the panel definitions at startup.
- **Per-base variants through `{style}`.** The registry is published at:

  ```
  https://registry.tungsten.dev/v<version>/{style}/{name}.json
  ```

  We author against Base UI, the shadcn default. A build step generates the `radix` and `aria` variants. Most components need no change, because they use only props shared by all bases. The few trigger compositions that differ (`render` against `asChild`) go through one adapter file per base, `components/tungsten/lib/slot.tsx`. The build writes the same three variants under every style name, for example `base-vega`, `base-nova` and the rest.
- **CI compiles every variant.** It type-checks and renders every variant against three fixture host apps, one per base, created with stock shadcn. That turns "the host's components differ from what we expect" into a CI failure for us instead of a runtime failure for users. The stated contract is: we rely only on the documented props of each stock primitive, as listed per component in `02-component-map.md`.

### Drift between the host's components and ours

| Kind of drift | Detected by | Result |
|---|---|---|
| Style, base, icon library, prefix, RTL | Not drift: install-time transforms and per-base variants handle it | The admin matches the host |
| The developer changed a primitive's props, for example renamed a Button variant | `npm run types:check` (`tsc --noEmit`; laravel/go:package.json) | A compile error that points at the admin file |
| The developer changed a primitive's behaviour or markup | Not detectable | The admin inherits the change, intentionally |
| Upstream shadcn changed a primitive | `tungsten:doctor` runs `shadcn add <deps> --dry-run` and reports primitives that differ from upstream | Informational |

### How an update reaches edited files: `laravel tungsten:upgrade`

1. Read the target version from the Go module's build info (`runtime/debug.ReadBuildInfo`, module `github.com/florinp/tungsten`).
2. Rewrite the `@tungsten` entry in `components.json` `registries` to the versioned URL.
3. Run `npm install @tungsten-admin/core@<version> --save-exact`.
4. Read `.tungsten-lock.json`, which holds the SHA-256 of each file as it was written at install time (after the CLI's transforms), and classify each tracked file as **pristine** (hash unchanged) or **modified**.
5. Delete pristine files. Then run `npx tungsten sync @tungsten/panel <extra items>`. This bin calls `addRegistryItems(items, { cwd, overwrite: false })` from `shadcn/registry`, which never prompts and skips existing files (research/shadcn.md §4 "Programmatic alternative"). Deleted pristine files are recreated at the new version with the host's transforms applied. Modified files are left alone.
6. For each modified file, run `npx shadcn add <item> --diff <path>` and save the diff to `storage/framework/tungsten-upgrade/<version>/<path>.diff`. The command then prints a summary listing each modified file, its diff path, the upstream changelog entry, and a ready-made prompt for an agent-assisted merge.
7. Rewrite the lock file and run `tungsten:doctor`.

The Go command shells out with `process.Run`. There is no TTY passthrough, so every subprocess must be non-interactive (https://laravel.com/go/docs/processes#running-processes; research/laravel-go.md Part C, "Shelling out"). That is why steps 5 and 6 avoid the plain `shadcn add` prompt.

### Version matching

- **One version number.** Go module `vX.Y.Z` ↔ npm `@tungsten-admin/core@X.Y.Z` ↔ registry path `/vX.Y.Z/`. They are released together by one release script.
- **At runtime, in the browser.** Every page carries `tungsten.protocol` and `tungsten.version`. `@tungsten-admin/core` compares them with its own and shows a blocking error overlay on a protocol mismatch, or a dismissible warning on a minor version mismatch, naming the fix (`laravel tungsten:upgrade`).
- **At startup, in debug mode.** The package reads the host's `package.json` and `node_modules/@tungsten-admin/core/package.json` relative to `config.App.BasePath` and logs a warning when they differ. It never fails startup, because production binaries may run without `node_modules`.
- **In CI.** `laravel tungsten:doctor --strict` exits non-zero on any mismatch, for the host's CI.

### Custom components by key

```tsx
// resources/js/tungsten.tsx (developer-owned, installed once)
import { defineAdmin } from '@tungsten-admin/core';
import { RatingField } from '@/components/rating-field';
import { RevenueMap } from '@/components/revenue-map';

export default defineAdmin({
    components: {
        'app.rating': RatingField,      // used by form.Custom("app.rating", "score")
        'app.revenue-map': RevenueMap,  // used by widget.Custom("app.revenue-map")
    },
    // Override a built-in renderer for every panel:
    overrides: { 'field.toggle': MyToggle },
});
```

- A value may also be `{ kind: 'field' | 'column' | 'entry' | 'layout' | 'widget' | 'action-modal', component }`, so core can warn when Go uses a key as the wrong kind (`subsystems/plugins-and-extensibility.md`).
- The Go side references the key: `form.Custom("app.rating", "score").Props(map[string]any{"max": 5})`.
- At startup, in debug mode, the panel collects every custom key in its definitions and exposes the list at `/{panel}/-/doctor`. The browser compares it with the keys registered in `tungsten.tsx` and logs the missing ones.
- Plugins ship their own registry items that register their keys through a `registerAdminComponents()` call imported from `tungsten.tsx` (`subsystems/plugins-and-extensibility.md`).

### Does the Go CLI run `shadcn init` and `shadcn add`?

**Yes.** `laravel tungsten:install` runs these steps:

1. Checks that `node`, `npx` and `package.json` exist. If not, it prints the manual steps and exits with an error.
2. If there is no `components.json`, runs `npx shadcn@<pinned> init --base <base> --yes`. `--base` defaults to `base`, matching shadcn; the developer can pass `--base=radix|aria`. A `--preset` flag is passed through when given.
3. Adds the namespace with `npx shadcn@<pinned> registry add @tungsten=<versioned URL>`.
4. Runs `npm install @tungsten-admin/core@<version> --save-exact`.
5. Runs `npx tungsten sync @tungsten/panel`, which never prompts.
6. Writes `.tungsten-lock.json`.
7. Prints the Go snippet to add to `bootstrap/app.go`. It does not edit Go files itself, because registration is explicit (fixed decision 6).

Flags: `--dry-run` prints every command without running it, and `--skip-npm` performs only the Go-side checks. The shadcn CLI version is pinned per framework release, because the CLI's commands are "not part of the public API" (research/shadcn.md §4).

### Spikes (Milestone 1, before building the renderer)

1. **Install into a fresh Laravel for Go app.** Run `init --base base`, `registry add`, `addRegistryItems` with `~/resources/js/pages/...` and `@components/tungsten/...` targets, and check that `@/` imports survive the transforms (research/shadcn.md §9 "@/ alias rewriting").
2. **Per-base variants.** Build one variant per base for the dialog and dropdown triggers. Confirm that `{style}` URL substitution picks the right one, and whether the CLI's `transformAsChild` already converts `asChild` (UNVERIFIED in research/shadcn.md).

## Consequences

- Developers own every pixel and every visual component, which satisfies fixed decision 3. Logic fixes ship through npm without merges.
- The host app keeps one React, one Vite build, one Inertia app and one asset version. It needs no `Bare` routes, no second root view and no import maps.
- **Cost: the installer is real software.** The install and upgrade tooling (lock file, sync bin, diff export, doctor) is a subsystem in its own right (`subsystems/console-generators.md`).
- **Cost: hosting.** We host a static registry with three base variants times eleven or more style names, generated, plus per-version paths. A GitHub-hosted registry (`owner/repo/item#tag`) cannot do `{style}` substitution, so it is not enough on its own (research/shadcn.md §9 "GitHub registries").
- **Cost: CI matrix.** A three-fixture CI matrix runs for every frontend change.
- **Cost: two release channels.** Go and npm must release in lockstep, so a broken npm publish blocks a Go release.
- **Risk:** the shadcn CLI and registry change fast; there were 30+ changelog entries in 2026. The pinned CLI version and the programmatic API reduce the exposure but do not remove it. The risk is tracked in `91-risks-and-open-questions.md`.
