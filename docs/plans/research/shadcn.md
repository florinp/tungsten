# shadcn/ui research: installation, CLI, theming, components, registry

- **Date checked:** 2026-12-03
- **Versions seen:** `shadcn` CLI **4.24.0** on npm (`npm view shadcn version`, modified 2026-12-03). The `main` branch of github.com/shadcn-ui/ui was last pushed 2026-12-03. The latest changelog entry is "October 2026 - Trace, Code Block and AI Elements".
- **Sources:**
  - Docs: https://ui.shadcn.com/docs. I read the MDX source of every page cited here from `apps/v4/content/docs/**` on `main`, which is the source the site renders. Each fact cites the public page URL.
  - JSON schemas, fetched live: https://ui.shadcn.com/schema.json, https://ui.shadcn.com/schema/registry.json, https://ui.shadcn.com/schema/registry-item.json
  - CLI source on `main`: `packages/shadcn/src/**` and `packages/registry/src/**`. Each source fact cites a GitHub URL.
- **Convention:** facts taken from source code rather than docs say "(source)". Anything I could not confirm is marked UNVERIFIED and repeated in the last section.

---

## 1. Installation

### Recommended flow (all frameworks)
- The docs recommend shadcn/create (https://ui.shadcn.com/create) as the starting point for new projects. You build a "preset" visually and get a setup command such as `npx shadcn@latest init --preset [CODE] --template vite` (https://ui.shadcn.com/docs/installation).
- Without shadcn/create, run `npx shadcn@latest init -t [framework]`. The installation page lists the templates `next`, `vite`, `start`, `react-router` and `astro`, and says: "For Laravel, create the app first with `laravel new`, then run `npx shadcn@latest init`" (https://ui.shadcn.com/docs/installation).
  - Inconsistency: the CLI page's `init --help` lists `laravel` as a template value (https://ui.shadcn.com/docs/cli), and the CLI v4 changelog says `init` "scaffolds full project templates for Next.js, Vite, Laravel, React Router, Astro and TanStack Start" (https://ui.shadcn.com/docs/changelog/2026-03-cli-v4). The Laravel page says "The shadcn CLI does not scaffold a new Laravel app" (https://ui.shadcn.com/docs/installation/laravel).

### Vite (https://ui.shadcn.com/docs/installation/vite)
- New project: `npx shadcn@latest init -t vite`, with `--monorepo` available. The command prompts for base, preset and monorepo.
- Existing project, manual path:
  1. `npm create vite@latest` with the React + TypeScript template.
  2. `npm install tailwindcss @tailwindcss/vite`, then replace `src/index.css` with `@import "tailwindcss";`. This is the Tailwind v4 Vite plugin; there is no `tailwind.config.js`.
  3. Add `baseUrl` and `paths: {"@/*": ["./src/*"]}` to both `tsconfig.json` and `tsconfig.app.json`.
  4. `npm i -D @types/node`. In `vite.config.ts`, add `plugins: [react(), tailwindcss()]` and `resolve.alias["@"] = path.resolve(__dirname, "./src")`.
  5. Run `npx shadcn@latest init`, then `npx shadcn@latest add button`.

### Laravel / Inertia (https://ui.shadcn.com/docs/installation/laravel)
- Run `laravel new my-app` and choose the **React** starter kit (Inertia + React). If React and Inertia are already set up, skip this step.
- Then either `npx shadcn@latest init --preset [CODE] --template laravel` (from shadcn/create) or plain `npx shadcn@latest init`. The docs say: "When asked to overwrite `components.json` and components, choose `Yes`". The starter kit already ships a shadcn setup.
- `npx shadcn@latest add switch` writes `resources/js/components/ui/switch.tsx`, imported as `@/components/ui/switch`.
- How the CLI detects Laravel (source): a `composer.json` within 3 levels of cwd means framework `laravel`. Next, Astro and Gatsby configs are checked first; Vite is checked later. A `./resources/js/*` tsconfig path is recognised as the alias root (https://github.com/shadcn-ui/ui/blob/main/packages/registry/src/get-project-info.ts).
  - Consequence for a **Go** host app: with no `composer.json` and a `vite.config.*`, the project is detected as `vite`, not `laravel`. That matters for `registry:page` files (see §9).
- Special case (source): for `laravel` projects, a `registry:lib` file named `utils.ts` is **always skipped** if it already exists (https://github.com/shadcn-ui/ui/blob/main/packages/registry/src/updaters/update-files.ts).

### `init` / `create` options (https://ui.shadcn.com/docs/cli)
`create` is an alias of `init`. Options:
- `-t, --template` (next, vite, start, react-router, laravel, astro)
- `-b, --base` (base, radix, aria)
- `-p, --preset [name]`
- `-y, --yes` (default **true**)
- `-d, --defaults` (`--template=next --preset=nova`)
- `-f, --force` (overwrite existing configuration)
- `-c, --cwd`
- `-n, --name` (new project name)
- `-s, --silent`
- `--css-variables` / `--no-css-variables`
- `--monorepo` / `--no-monorepo`
- `--rtl` / `--no-rtl`
- `--pointer` / `--no-pointer`
- `--reinstall` / `--no-reinstall` (re-install existing UI components)

`init` "installs dependencies, adds the `cn` util and configures CSS variables".

### Tailwind version
- The docs target **Tailwind v4**. The Legacy page says: "You're looking at the docs for shadcn/ui + Tailwind v4. … for shadcn/ui + Tailwind v3 … https://v3.shadcn.com" (https://ui.shadcn.com/docs/legacy).
- What changed in v4: `@theme` / `@theme inline` support, `forwardRef` removed, a `data-slot` attribute on every primitive, `toast` deprecated in favour of `sonner`, the `default` style deprecated in favour of `new-york`, HSL colours converted to OKLCH. Existing Tailwind v3 / React 18 apps keep getting v3 components (https://ui.shadcn.com/docs/tailwind-v4).
- `components.json` → `tailwind.config` should be left blank for v4 (https://ui.shadcn.com/docs/components-json).
- `init` adds `@import "shadcn/tailwind.css"`. That file holds shared custom variants (`data-open:`, `data-closed:`), accordion keyframes, `no-scrollbar`, `scroll-fade` and `shimmer`. `shadcn eject` inlines it and removes the `shadcn` dependency (https://ui.shadcn.com/docs/cli#eject, https://ui.shadcn.com/docs/changelog/2026-05-shadcn-eject).
- `tw-animate-css` is installed as a devDependency and imported in the CSS. The base styles list `devDependencies: ["tw-animate-css", "shadcn"]` (source: https://github.com/shadcn-ui/ui/blob/main/apps/v4/registry/bases/base/registry.ts).

### React 19
- "All components are updated for Tailwind v4 and React 19" (https://ui.shadcn.com/docs/tailwind-v4). The React 19 page still describes peer-dependency workarounds (`--force` / `--legacy-peer-deps`) and a prompt in `init` (https://ui.shadcn.com/docs/react-19).
- The programmatic `addRegistryItems` "npm uses `--force` for React 19 peer dependency conflicts" (https://ui.shadcn.com/docs/registry/api-reference).

### Primitive library: a choice of three "bases"
- Dec 2025: `shadcn create` let you choose Radix or Base UI. "We rebuilt every component for Base UI, keeping the same abstraction… When you pull down components, we auto-detect your library and apply the right transformations" (https://ui.shadcn.com/docs/changelog/2025-12-shadcn-create).
- Jan 2026: full Base UI docs (https://ui.shadcn.com/docs/changelog/2026-01-base-ui).
- Feb 2026: the `new-york` (Radix) style moved from separate `@radix-ui/react-*` packages to the unified `radix-ui` package. Migrate with `shadcn migrate radix` (https://ui.shadcn.com/docs/changelog/2026-02-radix-ui).
- **July 2, 2026: Base UI is the default.** "New projects default to Base UI… The docs default to Base UI… Radix is not being deprecated… every update and new component will ship for both libraries (unless a component only exists in Base UI)". For non-interactive or CI `init` that expects Radix, add `-b radix`. "Building a registry? Ship a `registry:base` config if you want to pin a specific library. Items without one now init as Base UI." Migrating Radix to Base UI is done by an agent skill, not a codemod (https://ui.shadcn.com/docs/changelog/2026-07-base-ui-default).
- **July 17, 2026: React Aria is a third base** (`--base aria`). It works with all eight styles (https://ui.shadcn.com/docs/changelog/2026-07-react-aria).
- Each base's style item pulls in the primitive package (source, `apps/v4/registry/bases/{base,radix,aria}/registry.ts`):
  - base → `@base-ui/react`
  - radix → `radix-ui`
  - aria → `react-aria-components`
  - all three also take `class-variance-authority`, `cn` and `lucide-react`.
- Every component has three doc pages: `/docs/components/base/<name>`, `/docs/components/radix/<name>` and `/docs/components/aria/<name>`.
- Base UI version cited: "Base UI is stable. It's at 1.6.0" (as of July 2026, https://ui.shadcn.com/docs/changelog/2026-07-base-ui-default).

### Styles and presets
- Visual styles: **Vega** (classic look), **Nova** (reduced padding), **Maia** (soft and rounded), **Lyra** (boxy, pairs with mono fonts) and **Mira** (compact) came in Dec 2025 (https://ui.shadcn.com/docs/changelog/2025-12-shadcn-create). **Luma** followed in Mar 2026 (https://ui.shadcn.com/docs/changelog/2026-03-luma), **Sera** in Apr 2026 (editorial, serif headings, square corners; https://ui.shadcn.com/docs/changelog/2026-04-sera) and **Rhea** in May 2026 (a compact Luma; https://ui.shadcn.com/docs/changelog/2026-05-rhea). React Aria supports "all eight styles".
- "This goes beyond theming… it rewrites the component code to match your setup" (https://ui.shadcn.com/docs/changelog/2025-12-shadcn-create).
- `components.json` `style` enum (https://ui.shadcn.com/schema.json):
  - `default`, `new-york`
  - `{radix|base|aria|ui-sdk}-{vega|nova|maia|lyra|mira|luma|sera|rhea}`
  - `ui-sdk-*` does not appear in any doc page (UNVERIFIED what it is).
- **Preset** = one short code that packs style, base colour, theme, chart colour, icon library, font, heading font, radius, menu accent and menu colour (https://ui.shadcn.com/docs/changelog/2026-04-preset-commands). Commands:
  - `init --preset CODE`
  - `apply --preset CODE [--only theme,font]`, which reinstalls existing components unless `--only` is used
  - `preset decode|resolve|info|url|open`
  - Sources: https://ui.shadcn.com/docs/cli, https://ui.shadcn.com/docs/changelog/2026-04-shadcn-apply, https://ui.shadcn.com/docs/changelog/2026-04-partial-preset-apply
- `--rtl` and `--pointer` are setup options that are not part of preset codes (https://ui.shadcn.com/docs/changelog/2026-04-pointer-cursor).

### Icon libraries
- `iconLibrary` in `components.json`. Supported by `migrate icons`: `lucide`, `tabler`, `hugeicons`, `phosphor`, `remixicon` and `radix` (legacy). `migrate icons --from X --to Y --yes` rewrites imports and JSX in the `ui` dir, installs the target library and updates `iconLibrary` (https://ui.shadcn.com/docs/cli#migrate-icons).
- Registry components use lucide in source. The CLI's `transformIcons` step rewrites icons at install time according to `iconLibrary` (source: the transformer list in `update-files.ts`).

### `cn` utility (Sept 2026)
"Every shadcn component now imports `cn` from the `cn` package". `init` installs `cn` and generates a one-line `lib/utils.ts` (`export { cn } from "cn"`). Registry items that use `cn` declare it as a dependency. `migrate cn` converts `clsx` + `tailwind-merge` (https://ui.shadcn.com/docs/changelog/2026-09-cn, https://ui.shadcn.com/docs/cli#migrate-cn).
- Partial conflict (source): `transformImport` still rewrites `import { cn } from "@/lib/utils"` to `aliases.utils` (https://github.com/shadcn-ui/ui/blob/main/packages/registry/src/transformers/transform-import.ts). So older registry items that import `@/lib/utils` still resolve.

---

## 2. components.json

Docs: https://ui.shadcn.com/docs/components-json. Schema: https://ui.shadcn.com/schema.json (required fields: `style`, `tailwind`, `rsc`, `aliases`). The file is "only required if you're using the CLI".

| Field | Meaning |
|---|---|
| `$schema` | `https://ui.shadcn.com/schema.json` |
| `style` | Component style, e.g. `base-nova`, `radix-luma`, legacy `new-york`. Docs say it "cannot be changed after initialization", yet `apply --preset` now switches presets in place (https://ui.shadcn.com/docs/changelog/2026-04-shadcn-apply). `default` is deprecated. |
| `tailwind.config` | Path to `tailwind.config.(js\|ts)`. **Leave blank for Tailwind v4.** Required key in the schema. |
| `tailwind.css` | Path to the CSS file that imports Tailwind. The CLI writes CSS variables and `css` rules here. |
| `tailwind.baseColor` | `neutral`, `stone`, `zinc`, `mauve`, `olive`, `mist` or `taupe`. Generates the default tokens. Docs say it cannot be changed after init, but `migrate base-color --to X` now exists (https://ui.shadcn.com/docs/cli#migrate-base-color). |
| `tailwind.cssVariables` | `true` (default): semantic tokens. `false`: inline utilities such as `bg-zinc-950 dark:bg-white`. Install-time choice; to switch, delete and reinstall components. |
| `tailwind.prefix` | Tailwind class prefix, e.g. `tw-`. Components are rewritten with it (`transformTwPrefixes`). |
| `rsc` | If true, the CLI adds `"use client"` to client components (`transformRsc`). |
| `tsx` | `false` writes `.jsx`/`.js` and strips types. |
| `aliases.components` | Import alias and install dir for components/blocks (required). |
| `aliases.utils` | Alias of the utils module, e.g. `@/lib/utils` (required). |
| `aliases.ui` | Alias and install dir for `registry:ui` files, e.g. `@/components/ui`. Can be moved, e.g. `@/app/ui`. |
| `aliases.lib` | Alias and dir for `registry:lib`. |
| `aliases.hooks` | Alias and dir for `registry:hook`. |
| `iconLibrary` | Icon library name (see §1). In the schema, not documented on the page. |
| `menuColor` | `default` \| `inverted` \| `default-translucent` \| `inverted-translucent` (schema; also a `registry:base` config key, https://ui.shadcn.com/docs/registry/examples). |
| `menuAccent` | `subtle` \| `bold` (schema). |
| `rtl` | If true, `add` converts physical classes to logical ones at install time (https://ui.shadcn.com/docs/changelog/2026-01-rtl). |
| `registries` | Map of `@namespace` to a URL template string containing `{name}`, or `{ url, headers?, params? }`. `${ENV}` expansion works in url, headers and params. Keys must match `^@`. See §9. |

- Aliases can be backed by `tsconfig` `paths` or by `package.json#imports` (`#components/*` and so on, with `moduleResolution: "bundler"` and `resolvePackageJsonImports`). Added in `shadcn@4.7.0` (https://ui.shadcn.com/docs/components-json, https://ui.shadcn.com/docs/changelog/2026-05-package-imports-target-aliases, https://ui.shadcn.com/docs/package-imports).
- Monorepo: every workspace needs its own `components.json`, with the same `style`, `iconLibrary` and `baseColor` in each. `add` run in `apps/web` installs primitives into `packages/ui` and rewrites imports to `@workspace/ui/components/...` (https://ui.shadcn.com/docs/monorepo).
- The programmatic `getRegistriesConfig` reads `components.json`. If that file is absent, it reads a top-level `registries` field in `package.json` (https://ui.shadcn.com/docs/registry/api-reference).

---

## 3. Theming

Docs: https://ui.shadcn.com/docs/theming

- **Convention:** pairs of `X` (surface) and `X-foreground` (text and icons on that surface). Tokens live in `:root` and `.dark` in the CSS file.
- **Token list:**
  - `background`/`foreground`, `card`/`card-foreground`, `popover`/`popover-foreground`
  - `primary`/`primary-foreground`, `secondary`/`secondary-foreground`, `muted`/`muted-foreground`, `accent`/`accent-foreground`
  - `destructive` (no `destructive-foreground` in the default scaffold)
  - `border`, `input`, `ring`
  - `chart-1` … `chart-5`
  - `sidebar`/`sidebar-foreground`, `sidebar-primary`/`sidebar-primary-foreground`, `sidebar-accent`/`sidebar-accent-foreground`, `sidebar-border`, `sidebar-ring`
  - `radius`
- **Colour format: OKLCH.** For example, `--primary: oklch(0.205 0 0)` and `--border: oklch(1 0 0 / 10%)` in dark mode. The default `--radius` is `0.625rem`.
- **Tailwind 4 mapping:** an `@theme inline { --color-background: var(--background); … }` block maps each token to `--color-*`. Utilities such as `bg-background`, `border-border` and `ring-ring` come from that block. The radius scale is derived from `--radius`:
  - `--radius-sm: calc(var(--radius) * 0.6)`
  - `--radius-md: * 0.8`
  - `--radius-lg: var(--radius)`
  - `--radius-xl: * 1.4`
  - `--radius-2xl: * 1.8`
  - `--radius-3xl: * 2.2`
  - `--radius-4xl: * 2.6`
- **Default scaffold:**
  - Imports: `@import "tailwindcss"; @import "shadcn/tailwind.css";`
  - Dark variant: `@custom-variant dark (&:is(.dark *));`
  - Base layer: `@layer base { * { @apply border-border outline-ring/50 } body { @apply bg-background text-foreground } }`
- **Adding a token:** define it in `:root` and `.dark`, then expose it with `@theme inline { --color-warning: var(--warning); }`.
- **Base colours:** Neutral, Stone, Zinc, Mauve, Olive, Mist, Taupe.
- **Without CSS variables:** `init --no-css-variables`.
- **Dark mode with Vite** (https://ui.shadcn.com/docs/dark-mode/vite): **class strategy**. The docs give a hand-written `ThemeProvider` (React context, `"dark" | "light" | "system"`, `localStorage` key `vite-ui-theme`). It toggles the `light`/`dark` class on `document.documentElement` and resolves `system` with `matchMedia("(prefers-color-scheme: dark)")`. A `useTheme()` hook and a mode-toggle dropdown complete it. The Vite page has no `next-themes`. The **Sonner** component still depends on `next-themes` in every base (source: `ui/_registry.ts`).
- Chart colours: the 2026 presets include a separate `chartColor` (https://ui.shadcn.com/docs/changelog/2026-04-preset-commands).
- There is no Laravel-specific dark-mode page. Dark-mode guides exist for Next, Vite, Astro, Remix and TanStack Start (https://ui.shadcn.com/docs/dark-mode).

---

## 4. CLI

Docs: https://ui.shadcn.com/docs/cli. Command registration (source: https://github.com/shadcn-ui/ui/blob/main/packages/shadcn/src/index.ts): `init`, `apply`, `add`, `diff`, `docs`, `view`, `search`/`list`, `migrate`, `eject`, `info`, `build`, `mcp`, `preset`, `registry` (subcommands `add` and `validate`).

| Command | Purpose and key flags |
|---|---|
| `init` / `create` | See §1. `-y` defaults to true. `-f` force-overwrites config. `--reinstall` re-installs existing UI components. |
| `add [items...]` | `-y` skip confirmation · `-o, --overwrite` overwrite existing files · `-c, --cwd` · `-a, --all` · `-p, --path <path>` · `-s, --silent` · `--dry-run` · `--diff [path]` · `--view [path]`. Items can be bare names, `@ns/name`, `owner/repo/name[#ref]`, URLs or local `.json` paths. |
| `apply [preset]` | Applies a preset to an existing project and reinstalls components. `--only theme,font`, `-y`, `-c`, `-s`. Keeps the current base and RTL settings. |
| `preset decode\|resolve(info)\|url\|open` | Inspect preset codes. `--json` on decode and resolve. |
| `view <items...>` | Prints item payloads (metadata, deps, file contents, cssVars, envVars) before install. `-c`. |
| `search\|list <registries...>` | `-q`, `-l/--limit` (default 100), `-o/--offset`, `-c`. Registry names must start with `@`, or be URLs or GitHub `owner/repo`. Forwards `q`/`limit`/`offset` to registries that support dynamic search (https://ui.shadcn.com/docs/registry/dynamic-search). |
| `build [registry.json]` | Writes `public/r/*.json` by default; `-o/--output`, `-c`. Resolves `include` and flattens. |
| `registry add @ns=url` | Adds a namespace to `components.json` (https://ui.shadcn.com/docs/registry/getting-started). |
| `registry validate [source]` | Validates a source registry, including GitHub `owner/repo[#ref]`, without building (https://ui.shadcn.com/docs/changelog/2026-05-registry-include). |
| `docs <component>` | Docs, examples and API links per base. `-b base\|radix\|aria`, `--json`. |
| `info` | Framework, versions, CSS vars, installed components, docs links. `--json` (agents use it, https://ui.shadcn.com/docs/skills). |
| `migrate <name> [path]` | `cn`, `icons`, `base-color`, `radix`, `rtl`. `-l` list, `-y`, `-f/--from`, `-t/--to`, `-c`. |
| `eject` | Inlines `shadcn/tailwind.css` and removes the `shadcn` dependency (irreversible). `-y`, `-c`, `-s`. |
| `mcp` / `mcp init --client claude\|cursor\|vscode\|codex\|opencode` | MCP server and client config (https://ui.shadcn.com/docs/mcp). |
| `diff [component]` | **Deprecated**: "[DEPRECATED] Use `add [component] --diff` instead." Still registered (source: https://github.com/shadcn-ui/ui/blob/main/packages/shadcn/src/commands/diff.ts). Not on the docs CLI page. |
| `registry:build`, `registry:mcp` | Old commands still in source and marked `[EXPERIMENTAL]` / `[DEPRECATED]`. `registry:build` and `registry:mcp` are not in the CLI's `index.ts`. |

There is **no `update` command**. The update path is `add <item> --diff` (inspect) followed by `add <item> --overwrite` (replace). The docs also suggest asking an agent to "check for updates from @shadcn and merge with my local changes" (https://ui.shadcn.com/docs/changelog/2026-03-cli-v4).

### What happens when `add` targets an existing file (source: https://github.com/shadcn-ui/ui/blob/main/packages/registry/src/updaters/update-files.ts)
The CLI transforms each incoming file first: aliases, rsc, CSS vars, prefix, icons, menu, asChild, RTL, font, cleanup. Then:
1. **File exists and the transformed content is identical** (`isContentSame`): skipped silently and reported as "Skipped … (files might be identical, use --overwrite to overwrite)".
2. **File exists, content differs, no `--overwrite`:**
   - In interactive mode, a per-file `prompts` confirm appears: "The file X already exists. Would you like to overwrite?" The default is **No**.
   - In non-interactive mode the file is skipped.
   - The `add` command never sets `interactive: false`; `addComponents` defaults it to `true` (source: `packages/registry/src/add-components.ts`, `packages/shadcn/src/commands/add.ts`). So **`shadcn add` without `-o` can prompt per file even when `-y` is given**. `-y` only skips the other confirmations (the "proceed" pre-flight and the style/theme confirm).
3. **`--overwrite`:** overwrites without asking.
4. **`.env*` files:** never overwritten. Only new keys are appended ("Existing variables are not overwritten", https://ui.shadcn.com/docs/registry/registry-item-json#envvars).
5. **CSS variables:** for normal items (`registry:ui`, `block` and so on), existing user-defined vars are not overwritten. For `registry:theme`, `registry:style`, `registry:font` and `registry:base` items they are (source: `resolveOverwriteCssVars` in `add-components.ts`; changelog "do not overwrite user defined vars" in https://github.com/shadcn-ui/ui/blob/main/packages/shadcn/CHANGELOG.md).

### Non-interactive use (for a Go CLI shelling out)
- `npx shadcn@latest add <items> --yes --overwrite [--silent] -c <dir>` is the fully prompt-free form. Without `--overwrite`, a differing existing file may trigger a prompt. How that prompt behaves without a TTY is **UNVERIFIED**.
- If there is no `components.json`, `add` runs an init flow that can prompt for base and preset (source: `add.ts`). Run `init` first with explicit flags (`init -t … -b … -p … -y`) to avoid this. The docs warn that non-interactive `init` now defaults to Base UI (https://ui.shadcn.com/docs/changelog/2026-07-base-ui-default).
- **`--dry-run`** previews without writing. Its per-file actions are `create` / `overwrite` / `skip`, and CSS and env files report `create` / `update` (source: https://github.com/shadcn-ui/ui/blob/main/packages/shadcn/src/utils/dry-run.ts). **`--diff [path]`** prints a diff of the incoming transformed file against the local file. **`--view [path]`** prints the incoming contents. `--diff` and `--view` imply dry-run.
- **Programmatic alternative:** `addRegistryItems(items, { cwd, config, overwrite, silent })` from `shadcn/registry` is "the programmatic equivalent of `shadcn add`… throws errors instead of exiting the process and **never prompts**. Existing files are skipped unless `overwrite` is enabled." The CLI commands themselves are "not part of the public API" (https://ui.shadcn.com/docs/registry/api-reference).
- `info --json`, `preset resolve --json`, `docs --json` and `preset decode --json` give machine-readable output.

### `--path` and `--cwd`
- `-c, --cwd` sets the project root, where `components.json` lives. In monorepos, pass `-c apps/web` (https://ui.shadcn.com/docs/installation/vite).
- `-p, --path` (source: `resolveFilePath` in https://github.com/shadcn-ui/ui/blob/main/packages/registry/src/resolve-file-path.ts):
  - If the value looks like a **file** (has an extension), only the item's **first** file goes there.
  - If it is a **directory**, all files of the item go there under their basenames.
  - It overrides `target` and the alias directories.

### Inspecting and syncing upstream changes into edited files
- There is no built-in three-way merge. Options in the docs:
  - `add X --diff`, to see upstream against local
  - `add X --overwrite`, to replace local
  - an agent skill (`npx skills add shadcn/ui`) for merges
  - per-release "LLM prompt" blocks in changelog entries for manual migration (e.g. https://ui.shadcn.com/docs/changelog/2026-01-inline-side-styles)
- `apply --preset` reinstalls all existing components (https://ui.shadcn.com/docs/changelog/2026-04-shadcn-apply). Whether it preserves local edits is not stated (UNVERIFIED; the reinstall implies overwrite).

---

## 5. Component list

Source for dependencies: the per-base registries `apps/v4/registry/bases/{base,radix,aria}/ui/_registry.ts` on `main`. Docs pages: `https://ui.shadcn.com/docs/components/{base|radix|aria}/<name>`. Every item also inherits the style's deps: `class-variance-authority`, `cn`, `lucide-react` and the primitive package (`@base-ui/react` / `radix-ui` / `react-aria-components`). "Reg deps" are `registryDependencies`.

| Component | npm deps beyond the base primitive | Reg deps / notes |
|---|---|---|
| Accordion | – | |
| Alert | – | |
| Alert Dialog | – | button |
| Aspect Ratio | – | |
| Attachment | – | button. Chat component, June 2026. |
| Avatar | – | |
| Badge | – | |
| Breadcrumb | – | |
| Bubble | – | Chat component, June 2026. |
| Button | – | |
| Button Group | – | separator |
| Calendar | base/radix: `react-day-picker@latest`, `date-fns`. aria: React Aria Calendar, no react-day-picker. | button (aria: button, select) |
| Card | – | |
| Carousel | `embla-carousel-react` | |
| Chart | `recharts@3.8.0` | Uses `--chart-1..5`. |
| Checkbox | – | |
| Code Block | – | button, `use-highlighted-code`. Oct 2026. |
| Collapsible | – | |
| Combobox | base: Base UI Combobox. **radix: also `@base-ui/react`** (the Radix variant is built on Base UI Combobox; docs link base-ui.com). aria: React Aria ComboBox. | button, input-group. A real component now, not only a Popover+Command recipe. |
| Command | `cmdk` (base/radix). aria: none listed. | dialog, input-group |
| Context Menu | – | |
| Data Table | `@tanstack/react-table` (guide, **TanStack Table v9**) | A guide, not a registry item. Built on `table`. |
| Date Picker | (via calendar) | Composition guide: Popover + Calendar. Not a registry item. |
| Dialog | – | button |
| Direction | base: `@base-ui/react` | Text-direction provider (RTL). |
| Drawer | **radix: `vaul`**. base/aria: `@base-ui/react` (Base UI Drawer). | |
| Dropdown Menu | – | |
| Empty | – | |
| Field | – | label, separator. Field, FieldSet, FieldLegend, FieldGroup, FieldContent, FieldLabel, FieldTitle, FieldDescription, FieldError, FieldSeparator. |
| Form | – | A nav entry linking to the Forms guides. The registry item `form` has no files. |
| Hover Card | – | |
| Input | – | |
| Input Group | – | button, input, textarea |
| Input OTP | `input-otp` | |
| Item | – | separator |
| Kbd | – | |
| Label | – | |
| Marker | – | Chat component. |
| Menubar | – | base: dropdown-menu. **Not available for aria.** |
| Message | – | Chat component. |
| Message Scroller | `@shadcn/react` | button. Headless primitive in `@shadcn/react/message-scroller`. |
| Native Select | – | |
| Navigation Menu | – | **Not available for aria.** |
| Pagination | – | button |
| Popover | – | |
| Progress | – | |
| Questionnaire | `@shadcn/react` | button. Aug 2026. Multi-step question flows. |
| Radio Group | – | |
| Resizable | `react-resizable-panels` | |
| Scroll Area | – | |
| Select | – | aria: input-group |
| Separator | – | |
| Sheet | – | button |
| Sidebar | – | button, input, separator, sheet, skeleton, tooltip, `use-mobile` hook |
| Skeleton | – | |
| Slider | – | |
| Sonner | `sonner`, `next-themes` | Docs page for radix and aria. For base, the registry item exists but the docs nav lists Toast instead. |
| Spinner | – | |
| Switch | – | |
| Table | – | |
| Tabs | – | |
| Textarea | – | |
| Toast | base: `@base-ui/react` (Base UI Toast, July 2026) | button. **radix/aria: "The toast component has been deprecated. Use sonner."** |
| Toggle | – | |
| Toggle Group | – | toggle |
| Tooltip | – | |
| Trace | – | collapsible. Agent step list, Oct 2026. |
| Typography | – | Docs page of styles, not a registry item. Separate CSS system: shadcn/typeset (https://ui.shadcn.com/docs/typeset). |

Notes:
- October 2025 added Spinner, Kbd, Button Group, Input Group, Field, Item and Empty (https://ui.shadcn.com/docs/changelog/2025-10-new-components). Native Select is not in that entry; its introduction date was not checked. All of them exist for all three bases (source: `ui/_registry.ts`).
- **Forms guide deps** (not registry deps): React Hook Form guide uses `react-hook-form`, `@hookform/resolvers`, `zod`. There are also TanStack Form and Formisch guides (https://ui.shadcn.com/docs/forms).
- AI Elements (Oct 2026): 21 copy-paste patterns built from the chat components, under `/docs/ai-elements/{base|radix|aria}/*`. There is no package (https://ui.shadcn.com/docs/changelog/2026-10-ai-elements).

### Blocks (source: `apps/v4/registry/bases/base/blocks/_registry.ts`; page https://ui.shadcn.com/blocks)
- **Login and signup:** `login-01`…`login-05`, `signup-01`…`signup-05`. Each has a `registry:page` with target `app/login/page.tsx` (or the signup equivalent) plus `components/login-form.tsx`.
- **`dashboard-01`:** "A dashboard with sidebar, charts and data table".
  - npm deps: `@dnd-kit/core`, `@dnd-kit/modifiers`, `@dnd-kit/sortable`, `@dnd-kit/utilities`, `@tanstack/react-table`, `zod`.
  - Reg deps: sidebar, breadcrumb, separator, label, chart, card, select, tabs, table, toggle-group, badge, button, checkbox, dropdown-menu, drawer, input, avatar, sheet, sonner.
- **Sidebar blocks:**
  - `sidebar-01`: navigation grouped by section
  - `sidebar-02`: collapsible sections
  - `sidebar-03`: submenus
  - `sidebar-04`: floating with submenus
  - `sidebar-05`: collapsible submenus
  - `sidebar-06`: submenus as dropdowns
  - `sidebar-07`: collapses to icons
  - `sidebar-08`: inset with secondary nav
  - `sidebar-09`: collapsible nested sidebars
  - `sidebar-10`: in a popover
  - `sidebar-11`: collapsible file tree
  - `sidebar-12`: with calendar
  - `sidebar-13`: in a dialog
  - `sidebar-14`: right side
  - `sidebar-15`: left and right
  - `sidebar-16`: sticky site header
- All blocks exist for Radix and Base UI, and the CLI picks the variant for the project's base (https://ui.shadcn.com/docs/changelog/2026-02-blocks).

### Sidebar component (https://ui.shadcn.com/docs/components/base/sidebar)
- **Parts:**
  - `SidebarProvider` (required wrapper; props `defaultOpen`, `open`, `onOpenChange`)
  - `Sidebar` (`side: left|right`; `variant: sidebar|floating|inset`; `collapsible: offcanvas|icon|none`)
  - `SidebarHeader`, `SidebarFooter`, `SidebarContent` (scrollable), `SidebarGroup`, `SidebarGroupLabel`, `SidebarGroupAction`
  - `SidebarMenu`, `SidebarMenuButton` (`isActive`, `render` prop on Base UI), `SidebarMenuAction`, `SidebarMenuSub`, `SidebarMenuBadge`, `SidebarMenuSkeleton`
  - `SidebarSeparator`, `SidebarRail`, `SidebarInset` (for the inset variant), `SidebarTrigger`
  - `useSidebar()` returns `{ state: expanded|collapsed, open, setOpen, openMobile, setOpenMobile, isMobile, toggleSidebar }`.
- **Keyboard shortcut:** cmd/ctrl+b (`SIDEBAR_KEYBOARD_SHORTCUT = "b"`). **Widths:** `SIDEBAR_WIDTH` 16rem, `SIDEBAR_WIDTH_MOBILE` 18rem, `SIDEBAR_WIDTH_ICON` 3rem, or the CSS vars `--sidebar-width` / `--sidebar-width-mobile`.
- **Mobile:** below the breakpoint (from the `use-mobile` hook) the sidebar renders inside a `Sheet` (source: https://github.com/shadcn-ui/ui/blob/main/apps/v4/registry/bases/base/ui/sidebar.tsx).
- **Cookie persistence** (source): `SIDEBAR_COOKIE_NAME = "sidebar_state"`, max-age 7 days, written as `document.cookie` on toggle. The current docs page has no cookie section. Reading the cookie server-side to set `defaultOpen` is left to the app (UNVERIFIED whether the docs still show an example).
- Collapsible groups: wrap a `SidebarGroup` in `Collapsible`. Theming uses the `sidebar-*` tokens.

---

## 6. Forms

- The Forms hub lists guides for **React Hook Form**, **TanStack Form** and **Formisch**, plus a "useActionState (Coming Soon)" card (https://ui.shadcn.com/docs/forms).
- All guides build on the **`Field`** family. The old `<Form>` / `FormField` / `FormItem` wrapper is no longer documented: the `form` registry item has no files, and the nav entry links to the Forms guides (source: `ui/_registry.ts`; https://ui.shadcn.com/docs/components/base/field).
- **React Hook Form guide** (https://ui.shadcn.com/docs/forms/react-hook-form): `useForm` + `zodResolver` (zod v3 in the example; "any Standard Schema validation library" works), with each control wrapped in `<Controller render={({field, fieldState}) => <Field data-invalid={fieldState.invalid}>…<Input {...field} aria-invalid={fieldState.invalid}/>…{fieldState.invalid && <FieldError errors={[fieldState.error]} />}</Field>} />`. Validation modes: onChange, onBlur, onSubmit (default), onTouched, all.
- **How to display errors** (https://ui.shadcn.com/docs/components/base/field#validation-and-errors):
  - Put `data-invalid` on `Field` to style the whole block.
  - Put `aria-invalid` on the control.
  - Render `FieldError` right after the control.
- `FieldError` takes children (a string) or `errors: Array<{ message?: string } | undefined>`, and renders a list when there are several messages. It also accepts Standard Schema `issues` arrays from Zod, Valibot or ArkType.
- **Server errors:** the Next.js guide (https://ui.shadcn.com/docs/forms/next) uses `useActionState` + Server Actions. The server validates with `safeParse()`, returns `formState.errors`, and the client renders `<FieldError>{formState.errors.title[0]}</FieldError>`. `pending` disables inputs. This page is hidden from the forms nav (the forms `meta.json` lists only react-hook-form, tanstack-form and formisch) but is still published.
- **Inertia:** no docs page mentions Inertia, apart from the Laravel installation page that recommends the React starter kit. For an Inertia app, server validation errors (`usePage().props.errors` / `useForm().errors` from `@inertiajs/react`) map straight onto `<FieldError>{errors.field}</FieldError>` plus `data-invalid` / `aria-invalid`. That is my inference, not shadcn guidance.

---

## 7. Data Table guide

https://ui.shadcn.com/docs/components/base/data-table (the radix and aria pages are the same)

- "It doesn't make sense to combine all of these variations into a single component." The guide is a recipe on top of the `<Table />` component and **TanStack Table v9** (`npm install @tanstack/react-table`). It is not an installable component.
- v9 is feature-based: you declare `tableFeatures()` (for example `rowPaginationFeature`) and register `filterFns` / `sortFns`; anything unlisted is tree-shaken. The guide uses `useTable`, `createColumnHelper`, `createPaginatedRowModel()` and `<table.FlexRender />`. The v8 `flexRender` still works.
- Sections: basic table, cell formatting, row actions (dropdown menu), pagination, sorting, filtering (on the email column), visibility, row selection. Reusable pieces: `DataTableColumnHeader`, `DataTablePagination` (page size and selection count), and a view-options column toggle.
- **Server-side pagination and sorting are not covered.** The only pointer is "See the pagination docs [TanStack] for … implementing manual pagination". The project structure assumes a server component `page.tsx` fetching all the data.
- `dashboard-01` contains a richer data table: dnd-kit row reordering, tabs and a drawer (source: blocks registry).

---

## 8. Date Picker, Combobox, Calendar

- **Calendar** (https://ui.shadcn.com/docs/components/base/calendar): built on **React DayPicker** (`react-day-picker`, `date-fns`). Persian calendar via `react-day-picker/persian`. The **aria** Calendar is built on React Aria Calendar, with `I18nProvider` for other calendar systems (https://ui.shadcn.com/docs/components/aria/calendar). June 2025: "Upgraded Calendar component with React DayPicker and 30+ calendar blocks" (https://ui.shadcn.com/docs/changelog/2025-06-calendar). The 2026 blocks registry I checked lists only login, signup, dashboard and sidebar blocks; where calendar blocks live now was not checked.
- **Date Picker** (https://ui.shadcn.com/docs/components/base/date-picker): "built using a composition of the `<Popover />` and the `<Calendar />` components". There is **no `date-picker` registry item**; you add `popover` and `calendar` and compose `PopoverTrigger` → `PopoverContent` → `<Calendar mode="single" …/>`, formatting with `date-fns`.
- **Combobox** is now a **native component** (`npx shadcn add combobox`):
  - Built on Base UI Combobox in both the base and the **radix** variants. The radix item adds `@base-ui/react`, and the radix docs link to base-ui.com.
  - The aria variant is built on React Aria ComboBox (https://ui.shadcn.com/docs/components/base/combobox, https://ui.shadcn.com/docs/components/radix/combobox, https://ui.shadcn.com/docs/components/aria/combobox).
  - Parts: `Combobox`, `ComboboxInput`, `ComboboxContent`, `ComboboxList`, `ComboboxItem`, `ComboboxEmpty`, among others.
  - Features: chips, groups, multiple selection, clear button, invalid and disabled states, auto-highlight, input-group integration.
- **Command** (`cmdk`) is still available for command palettes.

---

## 9. Registry

Pages, in sidebar order (https://ui.shadcn.com/docs/registry): Introduction, Getting Started, GitHub, Registry Index, Health, Examples, Namespaces, Authentication, Dynamic Search, MCP, Open in v0, FAQ, API Reference, registry.json, registry-item.json.

### Concept
"Run your own code registry… distribute your custom components, hooks, pages, config, rules and other files to any project… works with any project type and any framework, and is not limited to React" (https://ui.shadcn.com/docs/registry). The only requirement is that the catalog and items conform to the schemas. "Your registry can be a Next.js, Vite, Vue, Svelte, PHP or any other framework as long as it supports serving JSON over HTTP", or a GitHub repo (https://ui.shadcn.com/docs/registry/getting-started).

### registry.json schema (https://ui.shadcn.com/docs/registry/registry-json, https://ui.shadcn.com/schema/registry.json)
- `$schema`
- `name`, `homepage`: required on the root registry, optional on included chunks.
- `include[]`: relative paths to other `registry.json` files (no folder shorthand).
- `items[]`: registry-item objects.
- `pagination {total, offset, limit, hasMore}`: only in dynamic-search responses.
- The root needs `items` or `include`. Item names must be unique across the resolved registry. In included files, file paths are relative to the declaring `registry.json`.

### registry-item.json schema (https://ui.shadcn.com/docs/registry/registry-item-json, https://ui.shadcn.com/schema/registry-item.json)
- `name` (required)
- `type` (required): `registry:base` | `block` | `component` | `font` | `lib` | `hook` | `ui` | `page` | `file` | `style` | `theme` | `item`
  - `base`: entire design systems
  - `block`: complex multi-file components
  - `component`: simple components
  - `ui`: UI and single-file primitives
  - `page`: page or file-based routes
  - `file`: miscellaneous files
  - `style`: e.g. new-york
  - `theme`: themes
  - `item`: universal items
  - `font`: fonts
- `title`, `description`, `author` ("username <url>")
- `dependencies[]`: npm, with `name@version` allowed. `devDependencies[]`.
- `registryDependencies[]`: item addresses:
  - bare `button` = **always the built-in shadcn item**
  - `@ns/item`
  - GitHub `owner/repo/item[#ref]`; "Refs are not inherited across dependencies"
  - a full URL
  - a local `./x.json`
- `files[]`: `{ path, content?, type, target? }`. `target` is **required for `registry:page` and `registry:file`**. The file `type` enum is the same as the item types minus `font`.
- `cssVars { theme, light, dark }`: `theme` goes into `@theme` (Tailwind v4); `light` and `dark` go into `:root` and `.dark`. They are merged into the project CSS file.
- `css`: an object of at-rules and selectors (`@layer base`, `@utility x`, `@keyframes`, `@plugin "…"`, `@import "…"`). Imports go first, then plugins, then the rest; plugins are deduplicated (https://ui.shadcn.com/docs/registry/examples).
- `envVars`: written to `.env.local` or `.env`. Existing keys are not overwritten. Meant for development or example values only.
- `tailwind.config` (**deprecated**; use `cssVars.theme` for v4)
- `docs`: a markdown string printed after install
- `categories[]`, `meta{}` (free-form)
- `extends`: "Set to none to start fresh". The schema says it is for `registry:style` only; the examples also use it on `registry:base`.
- `registry:base`-only fields: `style`, `iconLibrary`, `baseColor`, `theme` (in the schema). The Examples page documents a `config` object instead (`style`, `iconLibrary`, `rsc`, `tsx`, `rtl`, `menuColor`, `menuAccent`, `tailwind.baseColor|css|prefix`, `aliases.*`, `registries`). That object is not in the published JSON schema (discrepancy; https://ui.shadcn.com/docs/registry/examples#registrybase).
- `font` (required for `registry:font`): `family`, `provider: "google"`, `import`, `variable`, `weight[]`, `subsets[]`, `selector` (default `html`), `dependency` (the npm package for non-Next projects, e.g. `@fontsource-variable/inter`).

### `shadcn build` and hosting
- `npx shadcn@latest build [./registry.json] [-o ./public/r]` reads source files at `files[].path`, inlines them as `content`, and writes one `<name>.json` per item plus a flattened `registry.json` (https://ui.shadcn.com/docs/cli#build, https://ui.shadcn.com/docs/registry/getting-started).
- **Hosting:** any static host serving JSON works. Dynamic route handlers can use `loadRegistry()` / `loadRegistryItem(name)` from `shadcn/registry`, which resolve `include` without a build step. The CLI sends `User-Agent: shadcn` and `Accept: application/vnd.shadcn.v1+json, application/json;q=0.9`, so one URL can serve HTML to browsers and JSON to the CLI (content negotiation; https://ui.shadcn.com/docs/registry/getting-started).
- **MCP:** works with any registry that serves its catalog at `<base>/registry.json` (https://ui.shadcn.com/docs/registry/mcp).
- **Dynamic search:** the CLI calls `registry.json?q=&limit=&offset=`. If the response contains `pagination`, the CLI uses the results as they are; static registries ignore the query params (https://ui.shadcn.com/docs/registry/dynamic-search).
- **GitHub registries** (public since June 2026, private since Aug 2026): a `registry.json` at the repo root is enough, with **no build and no server**. Install with `shadcn add owner/repo/item[#ref]`; refs are branches, tags or SHAs, and the default branch is used when none is given. Private repos are read through the `gh` CLI credentials or `GH_TOKEN` / `GITHUB_TOKEN` (sent only to api.github.com). Limits: 5 MiB per file, github.com only, no GitHub Enterprise (https://ui.shadcn.com/docs/registry/github, https://ui.shadcn.com/docs/changelog/2026-08-private-github-registries).
- **Registry index:** open-source namespaces listed at https://ui.shadcn.com/r/registries.json. "When you run `shadcn add` or `shadcn search`, the CLI will automatically check the registry index for the registry you are looking for and add it to your `components.json`". The Namespaces page still says the CLI "never automatically adds registries" (contradiction). To be listed: open source, a flat `/registry.json` plus `/<item>.json`, and no `content` in the catalog `files` (https://ui.shadcn.com/docs/registry/registry-index). The **Health** page scores listed registries on reliability, correctness and installability (https://ui.shadcn.com/docs/registry/health).

### Namespaces and authentication (https://ui.shadcn.com/docs/registry/namespace, https://ui.shadcn.com/docs/registry/authentication)
- `components.json` → `registries`:
  - `"@acme": "https://acme.com/r/{name}.json"`, or
  - `{ "url": "…{name}…", "headers": { "Authorization": "Bearer ${TOKEN}" }, "params": { "version": "${REGISTRY_VERSION}" } }`
- Placeholders: `{name}` (required) and `{style}` (optional, replaced with the project's style).
- Env vars `${VAR}` are expanded from `process.env`, including `.env` / `.env.local` (the CLI loads env files: `loadEnvFiles` in `add.ts`, source). The docs mention `${VAR:-default}` under best practices (UNVERIFIED that the default syntax is implemented). If a variable is missing, the CLI errors and lists it.
- Namespace names: `@` followed by alphanumerics, `-` or `_`. Parser regex: `^(@[a-zA-Z0-9](?:[a-zA-Z0-9-_]*[a-zA-Z0-9])?)\/(.+)$`.
- Auth patterns: Bearer, API-key header, Basic, query-param, or several combined.
- Error handling: 401, 403 and 429 are handled. A JSON body `{ error, message }` from the server is shown to the user.
- **Versioning** is up to the registry operator, through `params` (e.g. `version=v2`, `semver=^2.0.0`) or separate namespaces (`@stable`, `@latest`). The CLI has **no built-in versioning or lockfile**.
- `shadcn registry add @acme=https://…/{name}.json` writes the namespace into `components.json`.
- **Open in v0** supports only query-param `token` auth (https://ui.shadcn.com/docs/registry/open-in-v0).

### How `shadcn add @namespace/item` resolves (https://ui.shadcn.com/docs/registry/namespace#dependency-resolution)
1. Parse the namespace.
2. Look it up in `registries` (and, per the Registry Index page, in the public index).
3. Build the URL from the template.
4. Set headers.
5. Fetch.
6. Validate against the item schema.
7. Resolve `registryDependencies` recursively, each from its own registry with its own auth context.
8. Topologically sort, with circular-dependency detection.
9. **Deduplicate files by target path; the last one wins.**
10. Deep-merge `tailwind`, `cssVars`, `css` and `envVars`.

### Cross-registry dependencies: yes
- An item may list `["@shadcn/card", "@v0/chart", "@acme/data-table", "https://…/x.json", "owner/repo/item#v1"]`. Every custom namespace referenced must be configured in the consumer's `components.json`, or be in the public index (https://ui.shadcn.com/docs/registry/namespace, https://ui.shadcn.com/docs/registry/api-reference).
- **Overriding third-party items:** a custom item can depend on `@vendor/button` and then override its `cssVars` or ship a file with the same target. Resolved later means it wins. Installing `login-01` plus URL-referenced `button` / `input` / `label` replaces those primitives (https://ui.shadcn.com/docs/registry/examples#install-a-block-and-override-primitives).

### `target`: where files land (docs plus source `resolve-file-path.ts`)
- **No target:** the directory comes from the file `type`: `registry:ui` → `aliases.ui`, `registry:lib` → `lib`, `registry:hook` → `hooks`, `registry:block` / `component` / anything else → `components`. Nested sub-paths after the matching directory segment are kept.
- **`~/…`:** relative to the project root (cwd). Example: `~/.env`, `~/hello.config.ts`.
- **Target placeholders** (`shadcn@4.7.0`): `@components/`, `@ui/`, `@lib/`, `@hooks/` at the start of `target` resolve to the configured alias directories, whatever the import prefix (`@/`, `#`, workspace). The path must stay inside the alias root or an error is thrown. `@utils/` is unsupported. Unknown `@foo/bar.ts` becomes `foo/bar.ts`. The target overrides the type-based directory (https://ui.shadcn.com/docs/registry/registry-item-json#target).
- **Other relative paths** (e.g. `resources/js/pages/admin/Page.tsx`): joined to cwd, **but if the project has a `src/` dir at cwd, the CLI writes to `src/<target minus "src/">`** (source).
- **`registry:page`:** the target goes through `resolvePageTarget(target, framework)` (source):
  - `next-app`: as written
  - `next-pages`: `app/` → `pages/`, `/page.tsx` → `.tsx`
  - `react-router`: `app/` → `app/routes/`
  - **`laravel`: `app/` → `resources/js/pages/`, and `x/page.tsx` → `x.tsx`**, so `app/login/page.tsx` becomes `resources/js/pages/login.tsx`
  - **any other framework (including `vite`, `manual`, `tanstack-start`, `astro`): returns `""` and the file is silently skipped**
- So, for a Go-hosted Vite project, a `registry:page` item would not be written. To write `resources/js/pages/admin/Page.tsx`, use `registry:component` / `registry:file` / `registry:item` with an explicit target (`~/resources/js/pages/admin/Page.tsx` or a plain relative path).
- **Transforms by file type** (source, `update-files.ts`): files of type **`registry:file` and `registry:item` are copied verbatim**, with no import or alias rewriting, no icon/RTL/prefix transforms, and no TSX→JSX. All other types (ui, component, block, page, lib, hook) go through the transformer pipeline. `.env*` files are merged, never transformed.
- **Universal items** (since 2.9.0): if every file has an explicit target, the item installs without framework detection or `components.json` (https://ui.shadcn.com/docs/registry/examples#universal-items).

### `@/` alias rewriting inside registry files (source: https://github.com/shadcn-ui/ui/blob/main/packages/registry/src/transformers/transform-import.ts)
- Only `.ts` / `.tsx` files (not `.d.ts`). The rewrite covers import, export-from, dynamic `import()` and `import type` specifiers.
- Author convention: "Imports should always use the `@/registry` path" (https://ui.shadcn.com/docs/registry/getting-started). The rules:
  - `@/registry/<style>/ui/x` → `aliases.ui/x`
  - `@/registry/<style>/lib/utils` → `aliases.utils`
  - `@/registry/<style>/components/x` → `aliases.components/x`
  - `@/registry/<style>/lib/x` → `aliases.lib/x`
  - `@/registry/<style>/hooks/x` → `aliases.hooks/x`
  - other `@/registry/<style>/…` → `aliases.components/…`
  - `@/registry` → `aliases.components`
- Plain `@/…` imports also map:
  - `@/components/ui` → `aliases.ui`
  - `@/components` → `aliases.components`
  - `@/hooks` → `aliases.hooks`
  - `@/lib` → `aliases.lib`
  - `@/lib/utils` → `aliases.utils`
  - any other `@/x` → `<first segment of aliases.components>/x`
- `#/…` and `#registry/…` are normalised to `@/…` first, which supports `package.json#imports` projects.
- Bare package imports and relative imports are left untouched. After writing, `resolveImports` also fixes imports between files planned in the same install.

### Items depending on other registries' items
Supported (see above). Bare names always mean shadcn's built-ins, so same-repo GitHub dependencies must use the full address (https://ui.shadcn.com/docs/registry/faq).

### Theme and style distribution via the registry
- `registry:theme` items ship `cssVars.light` / `cssVars.dark` (OKLCH), including the `sidebar-*` tokens.
- `registry:style` (with `extends` or `extends: none`) can bundle dependencies, registry dependencies and CSS vars that apply on `init`.
- `registry:base` ships a whole design system config.
- `registry:font` installs a font (https://ui.shadcn.com/docs/registry/examples).
- Installing theme, style, font or base items overwrites existing CSS vars. Other items only add missing vars (source, see §4).

### Programmatic API (https://ui.shadcn.com/docs/registry/api-reference)
- `shadcn/registry`: `getRegistriesConfig`, `getRegistry`, `getRegistryItems`, `resolveRegistryItems`, `addRegistryItems`, and the loaders `loadRegistry` / `loadRegistryItem`. There is an in-process cache (`useCache`). Errors are thrown; the functions never prompt.
- `shadcn/schema`: zod schemas such as `registryItemSchema`.

---

## 10. Versioning and upgrades of copied components

- **Model:** components are copied into the app ("the code is yours"). The CLI keeps **no record of what it installed or from which version**: there is no lockfile or manifest in `components.json` (schema fields in §2). `info` lists installed components by scanning the project (https://ui.shadcn.com/docs/changelog/2026-03-cli-v4).
- **Upstream changes arrive by:**
  1. `add X --diff`, then a manual or agent merge, or `add X --overwrite`. The `diff` command is deprecated.
  2. `migrate` codemods for cross-cutting changes (radix, icons, base-color, rtl, cn).
  3. Changelog "LLM Prompt" blocks to paste into an agent (e.g. https://ui.shadcn.com/docs/changelog/2026-01-inline-side-styles).
  4. Agent skills (`npx skills add shadcn/ui`), e.g. Radix→Base UI migration "progressive… one commit per component… a report per component in `.migration/`" (https://ui.shadcn.com/docs/changelog/2026-07-base-ui-default).
  5. `apply --preset` / `init --reinstall`, which reinstall all components.
- shadcn's stated position against codemods for owned code: "A codemod handles the components you never touched and breaks on the ones you did. So we shipped knowledge instead" (https://ui.shadcn.com/docs/changelog/2026-07-base-ui-default).
- **Hybrid "behaviour in a package, styling copied":** shadcn itself now puts tricky behaviour in npm packages (`@shadcn/react` for MessageScroller and Questionnaire; `cn`; `shadcn/tailwind.css`) while the styled shell stays copy-paste. "This lets us ship behavior without locking it to a visual style. You still get copy-and-paste components that match your project, and the hard interaction logic stays tested in one place" (https://ui.shadcn.com/docs/changelog/2026-06-chat-components).
- **Registry-side version pinning:**
  - GitHub refs (`#v1.2.0` or a SHA; refs are not inherited by dependencies)
  - `params` such as `version` in the namespace config
  - separate namespaces per channel
  - `dependencies: ["pkg@x.y.z"]` pins npm versions (https://ui.shadcn.com/docs/registry/namespace#versioning, https://ui.shadcn.com/docs/registry/github)
- **Identical files are skipped.** Re-running `add` for unchanged upstream files is a no-op. Only differing files hit the overwrite prompt or skip, which makes `--dry-run` output (create / overwrite / skip) a usable "what changed" signal (source: `dry-run.ts`, `update-files.ts`).

---

## Implications for a framework that ships upgrades

Facts only. The planner decides.

1. **Primitive library is not fixed.** A host app may be on Base UI (the default since July 2026), Radix or React Aria. The same `@/components/ui/dialog` import path hides different props: e.g. `asChild` on Radix versus `render` on Base UI, and Menubar / Navigation Menu are missing for Aria. An npm package importing the host's `@/components/ui/*` would compile against whichever base is installed.
2. **Styles rewrite component code.** There are 8 styles × 3 bases, plus `rtl`, `tailwind.prefix`, `iconLibrary`, `cssVariables`, `tsx`, `menuColor` and `menuAccent`, all applied by CLI transforms at install time. A prebuilt bundle would not get those transforms. Registry items do (except `registry:file` / `registry:item`).
3. **The registry handles custom namespaces.** It supports auth headers and params, `{name}` / `{style}` URL templates, cross-registry `registryDependencies` (bare names = shadcn built-ins), static hosting via `shadcn build` or a plain GitHub repo (`owner/repo/item#tag`, no build), and `cssVars` / `css` / `envVars` / fonts / whole design systems (`registry:base`).
4. **Pages outside `components/`:**
   - `registry:page` is only written for next-app, next-pages, react-router and **laravel** (where `app/x/page.tsx` → `resources/js/pages/x.tsx`). It is silently skipped for `vite` / `manual`.
   - A Go host without `composer.json` is detected as `vite` (or `manual`).
   - Explicit `target` paths on `registry:component` / `block` / `lib` / `hook` files are honoured relative to cwd, with an automatic `src/` prefix if cwd has `src/`.
   - `~/` targets on `registry:file` are honoured, but those files are copied verbatim with no alias rewriting.
   - The placeholders `@ui/`, `@components/`, `@lib/` and `@hooks/` place files under the user's configured dirs.
5. **Non-interactive installs:**
   - `shadcn add … --yes --overwrite -c <dir>` never prompts.
   - Without `--overwrite`, differing files prompt per file (default No), even with `--yes`.
   - Identical files are skipped.
   - `--dry-run` / `--diff` / `--view` give machine-readable-ish previews.
   - `addRegistryItems()` from `shadcn/registry` never prompts and skips existing files unless `overwrite: true`.
   - The CLI commands are explicitly "not part of the public API". Only the `shadcn/registry` and `shadcn/schema` imports are stable.
6. **No upgrade mechanism for copied code:** no install manifest, no version tracking, no three-way merge. The available tools are diff/overwrite, codemods (`migrate`), and agent skills or prompts. CSS variables already in the user's file are preserved, except when theme/style/base/font items are installed.
7. **`.env` handling:** append-only. **Last-one-wins file dedup** across a dependency tree allows deliberate overrides of shadcn primitives by a framework registry. The same rule can clobber user files at the same target when `--overwrite` is used.
8. **Fast-moving surface:** 30+ changelog entries in 2026, a CLI major (v4) in March 2026 and 4.24.0 by December. In 2026 alone: the `cn` package replaced `clsx` + `tailwind-merge`, `radix-ui` replaced `@radix-ui/*`, TanStack Table v9 appeared in the guides, Base UI became the default, and `diff` was deprecated.
9. **Laravel-specific CLI behaviour exists** (framework detection via `composer.json`, page target mapping to `resources/js/pages`, `utils.ts` never overwritten). The docs' Laravel flow assumes the Laravel React starter kit, which already contains a shadcn setup.

---

## UNVERIFIED

- How `shadcn add` behaves when it hits the per-file overwrite prompt without a TTY (stdin not interactive): hang, abort or default "No". Source shows `interactive` defaults to `true` for `add` and the prompt uses the `prompts` package. Runtime behaviour was not tested.
- What the `ui-sdk-*` style values in `https://ui.shadcn.com/schema.json` are. No docs page mentions "ui-sdk", although a `apps/v4/registry/bases/ui-sdk/` directory exists in the repo.
- Whether `${VAR:-default}` syntax in registry config is implemented. It is mentioned once under best practices on the Namespaces page.
- Whether `apply --preset` keeps local edits. Docs say it "reinstall[s] your existing components", which implies overwrite.
- Whether current docs still show reading the `sidebar_state` cookie for SSR `defaultOpen`. The cookie write is in the source, but no cookie text appears on the current Sidebar page.
- The `registry:base` `config` object (Examples page) against the published `registry-item.json` schema, which has top-level `style` / `iconLibrary` / `baseColor` / `theme` and no `config`. Which one the CLI accepts was not tested.
- Automatic registry-index lookup: the Registry Index page says `add` / `search` auto-add namespaces from the index, while the Namespaces page says the CLI never automatically adds registries.
- Whether `init -t laravel` scaffolds a Laravel app. The CLI help lists it; the Laravel and installation pages say to use `laravel new` first.
- Exact React and Base UI minimum versions required by current components. No peer-dependency table was checked; "Base UI 1.6.0" is the July 2026 figure from the changelog.
- What `transformMenu`, `transformAsChild` and `transformFont` do in detail. Their names were seen in the transformer pipeline only.
- How the Inertia error mapping in §6 behaves. It is my inference; shadcn has no Inertia forms guidance.
