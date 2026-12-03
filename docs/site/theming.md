# Theming

A panel's look is a `theme.Theme`. It sets shadcn's CSS custom properties at run time, so one CSS build serves every panel and two panels in one app can look different.

```go
panel.New[models.User]("admin").Theme(theme.Theme{
	Primary:  palette.Indigo,
	Gray:     palette.Zinc,
	DarkMode: theme.DarkModeSystem,
})
```

```go
panel.New[models.User]("app").Theme(theme.Theme{
	Primary:  palette.Emerald,
	Gray:     palette.Stone,
	Radius:   theme.Rem(0.75),
	Font:     theme.Font{Family: "'Instrument Sans', ui-sans-serif, sans-serif", URL: "https://fonts.bunny.net/css?family=instrument-sans:400,500,600"},
	DarkMode: theme.DarkModeLight,
})
```

Every field is optional. Only what a theme sets is sent; your `resources/css/app.css` supplies the rest.

| Field | Sets |
|---|---|
| `Primary` | Buttons, links, the active navigation item and focus rings: `--primary`, `--sidebar-primary`, `--ring`. |
| `Gray` | Backgrounds, borders and muted text: shadcn's surface tokens, in light and dark. |
| `Danger` | `--destructive`. |
| `Success`, `Warning`, `Info` | `--success`, `--warning`, `--info`. |
| `Radius` | `--radius`, such as `theme.Rem(0.5)`. |
| `Font` | The font family, and a stylesheet URL that loads it. |
| `DarkMode` | The dark-mode policy. |

Each accent's `-foreground` token is picked for contrast: white when it reaches 4.5:1, else a dark shade.

## Palettes

Colours are `palette.Color` values, palettes with shades 50 to 950:

- The 22 Tailwind palettes: `palette.Slate`, `Gray`, `Zinc`, `Neutral`, `Stone`, `Red`, `Orange`, `Amber`, `Yellow`, `Lime`, `Green`, `Emerald`, `Teal`, `Cyan`, `Sky`, `Blue`, `Indigo`, `Violet`, `Purple`, `Fuchsia`, `Pink` and `Rose`.
- `palette.Hex("#0ea5e9")` generates a palette from one colour, keeping its hue.
- `palette.FromOKLCH(l, c, h)` does the same from OKLCH values.

A malformed hex value fails at startup.

## Dark mode

| Policy | Behaviour |
|---|---|
| `theme.DarkModeSystem` | Follows the system setting; the user may pick light or dark. The default. |
| `theme.DarkModeLight` | Starts light; the user may switch. |
| `theme.DarkModeDark` | Starts dark; the user may switch. |
| `theme.DarkModeOff` | Always light, with no switch. |

The user's choice is kept in `localStorage['tungsten.appearance']`. The [head script](./installation.md#add-the-head-script) applies it before the first paint, so the page does not flash.

## Semantic colours

Go code never names a palette for a component. It names a semantic colour, a `theme.Color`: `theme.Primary`, `theme.Gray`, `theme.Success`, `theme.Warning`, `theme.Danger` or `theme.Info`.

```go
t.Badge("status").Color(func(p models.Post) theme.Color {
	if p.Status == models.PostPublished {
		return theme.Success
	}
	return theme.Gray
})
```

The registry's components map each name to Tailwind classes on the app's tokens, such as `bg-success text-success-foreground`. shadcn has `--primary` and `--destructive` but no success, warning or info tokens. The `@tungsten/theme` registry item adds `--success`, `--warning` and `--info`, with their foregrounds and `@theme inline` mappings, to `app.css`. Keep them there if you edit the file.

## Changing the components

The components themselves are in `resources/js/components/tungsten/` and are yours to edit. Change classes there for anything a theme does not cover. To replace one renderer everywhere, see [Custom components](./custom-components.md#replacing-a-built-in-renderer).
