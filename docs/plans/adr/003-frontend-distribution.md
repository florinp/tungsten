# ADR-003: Frontend distribution with shadcn/ui

- **Status:** Accepted. The Milestone 1 spikes passed, with corrections; see "Spike results".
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

## Spike results (Milestone 1, 2026-12-03)

Run against shadcn CLI 4.24.0, `@shadcn/registry` 0.3.0 and a fresh `laravel new --go` starter (Vite, React 19, Inertia 3.11). The install was run with stdin closed, so any prompt would have failed it.

### Spike 1: install into a fresh Laravel for Go app (passed, with three corrections)

- **`init` needs `--preset`.** `npx shadcn@4.24.0 init --base base --yes` still prompts for a preset. `init --base <base> --preset nova --yes` does not. The installer passes `--preset nova` by default, and `--preset` is a flag. Step 2 of the installer above should read `init --base <base> --preset <preset> --yes`.
- **`addRegistryItems` needs the resolved config.** Called with only `{cwd}`, it fails with `NOT_CONFIGURED`, because it does not read `registries` from `components.json`. Passing the raw `components.json` fails with "A full project config is required". It works with `config: await getConfig(cwd)` from `@shadcn/registry/internal/get-config`, an exported `./internal/*` subpath. The `tungsten sync` bin does exactly this. The import path is internal, which is another reason to pin the CLI version.
- **Targets.** `~/resources/js/pages/tungsten/Page.tsx` (`registry:file`) is written to that path. `@components/tungsten/...` resolves through the `components` alias to `resources/js/components/tungsten/...`. Bare registry dependencies such as `button` install from the host's own style.
- **`@/` rewriting.** Imports of `@/components/...` and `@/lib/...` survive unchanged, because they match aliases in `components.json`. An `@/` import that matches no alias is rewritten: `@/tungsten` became `@/resources/js/tungsten` and broke `tsc`. Registry files therefore import non-alias paths relatively (`Page.tsx` imports `../../tungsten`).
- **`registry add` is not needed.** The installer writes the `@tungsten` namespace into `components.json` itself, keeping the file's key order, instead of running `shadcn registry add`. That is one fewer CLI call and one fewer place where the CLI could prompt.
- **Exact pins and the owned file (review fix after M12).** `addRegistryItems` installs a pinned dependency such as `recharts@3.8.0` through the package manager's default range, so `package.json` and the lock got `^3.8.0`. The `tungsten sync` bin now resolves the items' tree first (`resolveRegistryItems`), and after the install writes each dependency the registry pins to one version back as that version (`bin/pins.mjs`; only a `^` or `~` of the same version, so a version the developer chose stays), then runs the package manager's `install` to update the lock. `tungsten:install` reads `resources/js/tungsten.tsx` before the sync and writes it back if the sync changed it. With shadcn 4.24.0 the sync already skips the existing file; the installer no longer depends on that.
- **Result.** On the starter with no `components.json`, `laravel tungsten:install` completes in about 17 seconds without prompting, and `npm run types:check` and `npm run build` pass.

### Spike 2: per-base variants (passed; `transformAsChild` is not enough on its own)

- Components are authored once against Base UI (`render` props). The two trigger styles differ in one small adapter, `lib/slot.tsx`:
  - `slot(element, children)` returns `{render, children}` for base and `{asChild: true, children: cloneElement(element, …, children)}` for radix.
  - `linkSlot` adds `nativeButton: false` for base only.
  - `selectRoot(items)` passes Base UI's `items` (which Select needs to show labels) and nothing for radix.
- `registry/build.mjs` overlays `variants/<base>/` on the sources and runs `shadcn build` once per base and style, giving `public/base-nova` and `public/radix-nova`. The AlertDialog trigger and the link-as-button cases go through the adapter. There is no DropdownMenu in M1, but it uses the same `slot`.
- **`{style}` substitution works.** With `@tungsten` set to `http://localhost:8765/{style}/{name}.json`, a base-nova host fetched `base-nova/*.json` and a radix-nova fixture fetched `radix-nova/*.json`. The radix fixture installed the `asChild` adapter and passed `tsc --noEmit`.
- **What `transformAsChild` does (now verified).** It runs only when the host's style starts with `base-`. It rewrites literal JSX of the form `<X asChild><Child …/></X>` into `<X render={<Child …/>}>` and adds `nativeButton={false}` when a `Button` wraps an `a`, `Link` or similar. It does not see through a spread such as `{...slot(<Link/>)}`, and it does nothing for `aria`. Authoring in radix style with literal `asChild` and letting the CLI convert for base is possible, but it limits how triggers can be written and still leaves `aria` uncovered. We keep the adapter and per-base builds.

### Spike 3 (roadmap spike 4): shell persistence (passed)

- `Page.layout = [AdminLayout, { config }]` keeps the shell mounted. The sidebar was the same DOM node, with an expando property intact, after list → edit → list visits.
- Table visits use `router.get(pathname, query, {only: ['data.tables.<id>'], preserveState: true, replace: true})`. The URL updates (`?sort=-title&page=2`), only the table prop is reloaded, and a full reload of that URL renders the same rows.
- Action runs post with `only: ['data.tables.<id>']` and `preserveState: true`. After a delete, the row disappears and the flash toast shows, with no full visit.
- Form submits use `preserveState: 'errors'`. A failed submit keeps the typed state, and a successful one lands on the edit page with fresh state.

### Other M1 findings

- **Core ships as a packed tarball during development.** A `file:` link to `packages/core` makes Vite resolve a second React and a second `@inertiajs/react` from `packages/core/node_modules`. `npm pack` plus `--core path/to.tgz` avoids that.
- **Browser automation note.** A password manager's "save login" overlay swallowed real mouse clicks on one tab. It was not an app bug, since the same handler worked through `element.click()` and in a fresh tab.

## Milestone 8 result, first half (2026-12-04)

Plugins ship UI as a registry of their own, under their own namespace. `laravel tungsten:plugin @ns=<url with {name}> <items...>` adds the namespace to `components.json`, installs the items with `npx tungsten sync` (never overwriting), and records the written files in `.tungsten-lock.json` under `plugins.<ns>` (`url`, `items`, `files`), so `tungsten:upgrade` and `tungsten:doctor` can tell them apart. The command prints the import line for a `register.ts` file and leaves `tungsten.tsx` to the developer. The example plugin (`examples/plugins/announcements`) builds its registry with `shadcn build` into `public/r`. The core gained `HookSlot`, `useHook`, `useWidgetFilter` and the `page` component kind.

## Milestone 8 result, second half (2026-12-04)

- **Version.** Go, npm and the registry moved to `1.0.0-rc.1` together: `panel.Version`, `packages/core/package.json` and `VERSION` in `protocol.ts`. The target version is the `panel.Version` constant, not `ReadBuildInfo`, which reports `(devel)` under `replace` and `go run`.
- **Bases.** Only `base` and `radix` are built. shadcn 4.24.0 also has an `aria` base, and its stock components install, but they are a different API (react-aria-components: no `DialogContent`, `PopoverContent`, `TooltipContent` or `DropdownMenuContent`; `isDisabled` and `onPress` on Button; `selectedKey` on Select), so `slot.tsx` cannot cover it. Built from our sources, 21 of the 43 installed files fail `tsc`. `tungsten:install --base` accepts `base` and `radix`. An aria variant would mean a second set of sources, not an adapter.
- **Styles.** shadcn 4.24.0 has eight styles: nova, vega, maia, lyra, mira, luma, sera, rhea. `registry/build.mjs` builds each base once (`shadcn build` takes no style; style transforms run in the host) and copies it under each style name: 16 directories per version, at `registry/public/v<version>/<base>-<style>/<name>.json`, plus `_headers` (CORS, JSON type, caching) and an `index.html` listing the versions. Unversioned copies are kept for the dev loop unless `--no-dev`.
- **Hosting.** `tungsten.dev` is taken (U29), so the default registry is `https://registry.tungsten-admin.dev/v<version>/{style}/{name}.json`. `registry/wrangler.toml` and `registry/deploy.sh` deploy to Cloudflare Pages: the script rebuilds every `v*` tag and the working tree into one site, since a Pages deployment is a full snapshot. Nothing is deployed and the domain is not registered.
- **Upgrade as built** (`upgrade.go`). It follows the plan's steps with these differences. The diff is computed in Go (`internal/udiff`, a unified diff with three lines of context) between the developer's file and the file the sync just wrote, instead of `shadcn add --diff`: that needs no network round trip per file, never prompts, and gives a diff that takes the developer's file to the new version. Modified files are moved aside during the sync and put back after. Next to each `.diff` the command saves the new version as `.upstream`, and writes `PROMPT.md`. The lock records the new upstream hash for modified files instead of an `"upstream"` field, so a file merged up to the new version counts as pristine next time. The lock gained `protocol`. `resources/js/tungsten.tsx` is never touched. There is no changelog URL yet.
- **Doctor as built** (`doctor.go`). Not built from the plan's table: the `password.reset` route check, the translation completeness check, the shadcn drift check (it would run `shadcn add --dry-run`, which can prompt; U4) and the `/-/doctor` runtime endpoint. The doctor runs no subprocess at all. Node types are checked against the keys in the installed `renderers.tsx`, not against lock items.
- **CI.** `.github/workflows/ci.yml` runs gofmt, vet and tests for the root, the blog and the plugin; Vitest, `tsc`, build and pack for the core; the registry build; the docs site build; and a fixture job for base-nova, radix-nova and base-maia through `scripts/fixture.sh`, which creates a stock starter, installs with the real Go installer against the built registry, and runs `types:check` and `build`. The three fixtures passed locally; the workflow has not run on GitHub.

## Milestone 12 result, first half (2026-12-04)

Opt-in items as built. The plan named `field-rich-editor`, `field-code-editor` and `field-file-upload`; file upload went into the base install in M5, and M12 ships four items: `rich-editor` (Tiptap), `markdown-editor` (react-markdown for the preview), `code-editor` (CodeMirror) and `builder` (no heavy library, but opt-in with the other content fields). `editor-toolbar` is a shared dependency of the two text editors. None is in the `admin` or `panel` dependencies.

- **Install.** `laravel tungsten:install --with rich-editor,builder` syncs `@tungsten/panel` and `@tungsten/<item>` in one `npx tungsten sync`. Names are checked against a fixed list (`tungsten.OptInItems`). The lock records the items in `items`; a later install adds to them, and `tungsten:upgrade` syncs them again with the panel. Running `npx shadcn add @tungsten/rich-editor` by hand also works, but the lock then doesn't know about it.
- **Registration without editing developer files.** Each item writes `components/tungsten/extras/<item>.ts`, which exports `renderers`. The base `renderers.tsx` merges every module matching `./extras/*.ts` through `import.meta.glob` (eager: the modules are small). So the developer-owned `tungsten.tsx` and the pristine `renderers.tsx` stay untouched, and an app without extras compiles the glob to nothing.
- **Lazy libraries.** Each field component is a thin shell; the part that imports the library (`rich-editor-view.tsx`, `code-editor-view.tsx`, `markdown-preview.tsx`) loads through `React.lazy`, and CodeMirror loads each language with a dynamic import. Measurements are in the roadmap's M12 status and R12.
- **Missing items.** A node whose type belongs to an opt-in item (`optInItems` in the core) and has no renderer renders a short note naming `laravel tungsten:install --with <item>`, not the `npx shadcn add` command the plan named. `tungsten:doctor` also reads the `extras/` modules and reports a panel's missing items in one row with the `--with` command, apart from missing built-in renderers.
- **CI.** `scripts/fixture.sh` takes `WITH`, and the fixture matrix adds base-nova and radix-nova runs with all four items.

## Milestone 12 result, second half (2026-12-04)

Five more opt-in items: `query-builder`, `table-grouping`, `table-summaries`, `table-reorder` (dnd-kit) and `global-search` (cmdk, shadcn `command`). They use the same mechanism: an `extras/<item>.ts` module of renderers, keyed by pseudo node types that the table and the panel report to the inventory. dnd-kit and cmdk load with `React.lazy`. Without the items the blog's tungsten chunk grows 1.7 kB (0.5 kB gzipped) over 69ed602 and the fixture's page chunk 1.7 kB; the numbers are in the roadmap's M12 status.
