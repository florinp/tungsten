# ADR-009: Theming

- **Status:** Accepted (planning)
- **Related:** ADR-003 (distribution), `subsystems/theming-and-i18n.md`, `subsystems/panels.md`

## Context

Filament themes a panel from PHP: `->colors(['primary' => Color::Amber])`, `->font('Inter')`, `->darkMode()`, `->viteTheme('resources/css/filament/admin/theme.css')`. It generates an 11-shade palette per colour and emits it as CSS variables, and each panel can have its own compiled Tailwind theme (research/filament.md §16).

shadcn themes through CSS variables in the host's global stylesheet (research/shadcn.md §5):

- Tailwind v4 only. Tokens use OKLCH: `--background`, `--foreground`, `--primary`, `--primary-foreground`, `--muted`, `--accent`, `--destructive`, `--border`, `--input`, `--ring`, `--radius`, `--chart-1..5` and `--sidebar-*`.
- The tokens are mapped to utilities with `@theme inline`.
- Dark mode is a `.dark` class on an ancestor (`@custom-variant dark (&:is(.dark *))`).
- Registry `registry:theme` and `registry:style` items can write `cssVars` (`theme`, `light`, `dark`) and overwrite existing variables.
- `sonner` reads the theme from `next-themes`.
- A Laravel for Go host compiles one CSS entry through Vite (laravel/go starter: `resources/css/app.css`; research/laravel-go.md Part A, "Vite").

Questions: how does Go configuration reach the CSS? How is dark mode controlled? Can two panels in one app look different? How do semantic colours (`success`, `warning`, `info`) that shadcn lacks get defined?

## Options

### A. Runtime CSS variables from Go config, applied by React (chosen)

`theme.Theme` in Go is serialized into the shared `tungsten.theme` prop. A `PanelTheme` component in core writes CSS custom properties to `document.documentElement.style` and toggles the `dark` class.

- **For:** no rebuild when the config changes, per-panel themes without per-panel CSS builds, and it composes with shadcn tokens because those are the same variables.
- **Against:** a brief mismatch before React mounts on first load (a flash); see the mitigation below.

### B. Generated CSS through a registry `registry:theme` item, compiled by Vite

`tungsten:install --theme amber` writes `cssVars` into the host's `app.css` via the shadcn CLI.

- **For:** no runtime work, and no flash.
- **Against:** Go config cannot change it without re-running the CLI. Per-panel themes need scoped selectors and duplicate CSS, and theme items overwrite variables the developer may have tuned.

### C. Per-panel compiled CSS entries (Filament's `viteTheme`)

- **For:** full Tailwind freedom per panel.
- **Against:** Vite needs one entry per panel, the root view (the app's `app.html`) must load the right entry per route, and Laravel for Go's `vite.Tags` errors on a missing entry (research/laravel-go.md Part A, "Vite"). It is too much machinery for v1.

## Decision

**Option A, with B as an optional starting point.** The host's `app.css` keeps shadcn's tokens as the base, and Go configuration overrides only what it sets.

### Go API

```go
panel.New[models.User]("admin").
	Theme(theme.Theme{
		Primary:  palette.Amber,             // a palette, or palette.Hex("#4f46e5")
		Gray:     palette.Zinc,
		Radius:   theme.Rem(0.5),
		Font:     theme.Font{Family: "Inter", URL: "https://fonts.bunny.net/css?family=inter:400,500,600"},
		DarkMode: theme.DarkModeSystem,      // Off | Light | Dark | System (user-switchable unless Off)
		Colors:   map[string]palette.Color{"brand": palette.Hex("#0f766e")},
	})
```

- `palette.Color` (package `theme/palette`) is a palette with shades 50 to 950 in OKLCH. `theme.Color` is a *semantic* colour (`theme.Primary`, `theme.Success`, `theme.Gray`, `theme.Named("brand")`), the only colour type components accept. Named palettes (the Tailwind v4 colours) ship as `palette.*` values. `palette.Hex` and `palette.OKLCH` generate a palette from one colour: lightness steps fixed, chroma scaled, hue kept. The generation runs once at startup.
- **Semantic colours** `primary`, `success`, `warning`, `danger`, `info` and `gray` map to tokens. `primary` and `danger` set shadcn's `--primary` and `--destructive`. `success`, `warning` and `info` are new tokens: `--success`, `--success-foreground`, `--warning`, … The `@tungsten/theme` registry item adds them to `app.css` under `@theme inline`, so `bg-success` utilities exist.
- Components choose colours by **semantic name only**. A Go API like `.Color(theme.Success)` sets `data-color="success"` on the node, and the registry components map that to classes (`bg-success text-success-foreground`). Developers editing a component see plain Tailwind classes.

### Delivery

| Step | Mechanism |
|---|---|
| Go → browser | `tungsten.theme` is a shared prop. It is sent once per page load and on panel switch, wrapped in Inertia `Once` (https://laravel.com/go/docs/inertia#once-props). Contents: `{vars: {light: {...}, dark: {...}}, darkMode, font}`. |
| Applying | `<PanelTheme>` in the shell sets each variable on `document.documentElement` in a layout effect, before paint. It sets the `dark` class from the user's choice (`localStorage['tungsten.appearance']`, or the `prefers-color-scheme` media query for System). Setting on `documentElement` rather than a wrapper div means portalled content (dialogs, popovers, toasts) inherits it. |
| First-paint flash | `tungsten:install` adds a five-line inline script to the root view's `<head>` that reads `localStorage['tungsten.appearance']` and sets `.dark` before CSS applies. That is the same technique shadcn's dark-mode guide uses for Vite (research/shadcn.md §5). Colour variables can flash for one frame on the very first visit only. To avoid even that, `tungsten:install --theme` also writes the panel's colours as a `registry:theme` item (option B) into `app.css`. |
| Fonts | The font `URL` is added through head metadata (`head.Merge` with a stylesheet link; https://laravel.com/go/docs/inertia#head-metadata), and `--font-sans` is set as a variable. |
| Toasts | The registry's `toaster.tsx` passes `theme` from our appearance store to Sonner. The `next-themes` dependency of shadcn's `sonner` item stays installed, but we do not use it (research/shadcn.md §8, "sonner"). |

### Multiple panels

Each panel's `tungsten.theme` replaces the variables when it mounts. Only one panel renders per page, so there is no conflict. When the app's own non-admin pages share the root view, `PanelTheme` restores the previous inline variables on unmount.

### What developers can change and where

| Change | Where |
|---|---|
| Brand colours, radius, font, dark mode | Go `theme.Theme` |
| Token values beyond those | `resources/css/app.css` (developer-owned; shadcn standard) |
| Component look | The registry files in `resources/js/components/tungsten/` (developer-owned) |
| shadcn style (nova, vega, …) and base | `components.json`, at install (ADR-003) |

## Consequences

- One CSS build serves every panel, and theme changes in Go need no frontend rebuild.
- The admin looks like the rest of the host app by default, because both use the same tokens and the same shadcn components.
- **Cost:** palette generation in Go (OKLCH maths, about 150 lines), plus tests against the Tailwind palettes.
- **Cost:** three new semantic tokens that must be added to the host's CSS. `tungsten:doctor` checks that they are present.
- **Rejected for v1:** per-panel Tailwind builds (option C). A plugin can add CSS through its own registry item instead.

## Milestone 5 result (2026-12-03): theming as built

- `theme.Theme{Primary, Gray, Danger, Success, Warning, Info, Radius, Font, DarkMode}` takes `palette.Color` values: the 22 Tailwind palettes (`palette.Indigo`), `palette.Hex("#…")` or `palette.FromOKLCH`. Generated palettes keep the input's hue on a fixed lightness curve (the mean of Tailwind's chromatic palettes) and lower chroma per shade until it fits sRGB. Against Tailwind's own blue the shades land within 0.065 L and 0.08 C, because Tailwind's lightness varies by hue; a hue-dependent curve was out of scope.
- `Theme.Wire()` sends only the custom properties a theme sets, as `light` and `dark` maps: accents at 600 (light) and 500 (dark), the gray scale onto shadcn's surface tokens, and each `-foreground` picked by WCAG contrast (white when it reaches 4.5:1). `PanelTheme` in `@tungsten-admin/core` writes them as inline properties on `<html>` and restores the previous values on unmount, so two panels never leak into each other. `--font-sans` is inlined by `@theme inline`, so the font is set as `font-family` instead.
- Dark mode is `off`, `light`, `dark` or `system`. The panel puts `tungsten-dark-mode`, `tungsten-dir` and `tungsten-locale` meta tags in the head. `tungsten.HeadScript`, printed by `tungsten:install` and pasted after `{{.Head}}`, reads them and `localStorage['tungsten.appearance']` before first paint. It does nothing on pages outside a panel.
- Q4: the registry item `theme` (`registry:theme`) adds `--success`, `--warning` and `--info` with their foregrounds and the `@theme inline` mappings to `app.css`; `lib/theme.ts` now uses those token classes.
