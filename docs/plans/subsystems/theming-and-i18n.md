# Subsystem: theming and i18n

This subsystem covers how a panel looks and what language it speaks.

- **Theming** turns a Go `theme.Theme` (brand colours, gray scale, radius, font, dark-mode policy, brand logo) into shadcn's CSS variables at runtime (ADR-009).
- **i18n** supplies a translation catalogue, per-request locale resolution, translated validation messages, and locale-aware number and date formatting, because Laravel for Go has no translation system (ADR-012; research/laravel-go.md Part B §11).

**Status:**

| Feature | Status | Reason |
|---|---|---|
| `theme.Theme`: primary, gray, radius, font, extra named colours | v1 | ADR-009 |
| Palette generation from one colour (OKLCH 50–950) | v1 | Filament parity (research/filament.md §16) |
| Semantic colours `success`, `warning`, `info` as new tokens | v1 | shadcn has only `primary` and `destructive` (research/shadcn.md §3) |
| Dark mode: off, light, dark, system, with a user switcher | v1 | ADR-009 |
| Brand name, logo, dark-mode logo, favicon | v1 | Shell basics |
| Per-panel themes (several panels with different colours) | v1 | Runtime CSS variables make this free |
| Contrast-aware shade selection | v1 (generation-time check) | Filament picks shades by WCAG contrast. We compute `-foreground` tokens by contrast at generation time |
| Per-panel compiled Tailwind builds (`viteTheme`) | later | ADR-009 option C rejected for v1 |
| CSS hook classes (`fi-*`) | dropped | Developers edit the component source instead (ADR-003). Stable `data-slot` attributes come from shadcn |
| Translation catalogue, `lang.T`, `lang.Key`, locale switcher | v1 | ADR-012 |
| English catalogue | v1 | |
| Other locales | later (community) | CI checks for missing keys |
| Translated validation messages | v1 (mechanism) | ADR-008, ADR-012 |
| RTL | v1 | The shadcn CLI's `rtl` transform plus `dir` on `<html>` (research/shadcn.md §9) |
| Auto-translating derived labels | dropped | Derived labels are English; use `lang.Key` |
| Enum label, colour and icon metadata (`HasLabel`, …) | v1 as Go interfaces | `Label()`, `Color()` and `Icon()` methods on named string types feed options and badges |

## Responsibilities

**Theming:**

- `theme.Theme` and colour types; palette generation; mapping to CSS variables for light and dark.
- The shared prop `tungsten.theme`, and `<PanelTheme>` applying it (ADR-009).
- The `@tungsten/theme` registry item, which adds the `success`, `warning` and `info` tokens to `app.css`.
- The appearance switcher (light, dark, system) in the user menu.
- The inline head script that prevents a dark-mode flash, inserted by `tungsten:install`.

**i18n:**

- The `lang` package: the catalogue loader (embedded framework JSON plus app `fs.FS`), `lang.T` and `lang.Key`, plural rules and placeholders.
- Locale middleware and the switcher.
- The `tungsten.messages` client catalogue and `useT()`.
- Locale-aware formatting for numbers, money, dates and relative times in cells and entries.
- Wrapped validation rules with translated messages (ADR-008).

**Not responsible for:**

- the app's own pages or the app's own translation needs (the `lang` package is usable by the app, but it is not a general i18n framework)
- shadcn style and base selection, which happen at install (ADR-003)

## Go API sketch

```go
package theme

type Theme struct {
	Primary  palette.Color
	Gray     palette.Color
	Danger   palette.Color            // default palette.Red
	Success  palette.Color            // default palette.Green
	Warning  palette.Color            // default palette.Amber
	Info     palette.Color            // default palette.Blue
	Colors   map[string]palette.Color // extra named colours, usable as theme.Named("brand")
	Radius   Length           // theme.Rem(0.5)
	Font     Font
	MonoFont Font
	DarkMode DarkMode         // DarkModeOff | DarkModeLight | DarkModeDark | DarkModeSystem
	Brand    Brand
}

type Color struct{ name string } // a semantic colour: "primary", "success", …, or "named:brand"

// package theme/palette: Tailwind v4 palettes and generation
// var Slate, Gray, Zinc, Neutral, Stone, Red, Orange, Amber, Yellow, Lime, Green, Emerald,
//     Teal, Cyan, Sky, Blue, Indigo, Violet, Purple, Fuchsia, Pink, Rose palette.Color
// func Hex(s string) palette.Color        // generate a palette; bad input fails at startup, never per request
// func OKLCH(l, c, h float64) palette.Color

func Named(name string) Color            // semantic reference to Theme.Colors[name], resolved at render time

type Font struct{ Family, URL string }
type Brand struct{ Name, LogoURL, DarkLogoURL, FaviconURL string; LogoHeight Length }

// Semantic colours accepted anywhere a component takes a colour (.Color(...)).
var Primary, Success, Warning, Danger, Info, Gray Color   // wire names: "primary", "success", …
```

**Naming.** ADR-007 and `00-vision-and-scope.md` use `theme.Success` and `theme.Gray` as *semantic* component colours, while ADR-009 uses `theme.Amber` and `theme.Zinc` as *palettes*. Both can live in `theme` only if a palette and a semantic colour never share a name. They do clash: `Gray` is a Tailwind palette and also a semantic colour. **Decision:**

- Palettes are in the subpackage `theme/palette` (`palette.Amber`, `palette.Zinc`, `palette.Gray`).
- `theme.Primary`, `theme.Success`, `theme.Warning`, `theme.Danger`, `theme.Info` and `theme.Gray` are semantic `theme.Color` values.
- ADR-009 and `00-vision-and-scope.md` use these names (`palette.Amber`, `palette.Zinc`, `palette.Indigo`).

In the struct above, the field types are `palette.Color` for palette slots (`Primary`, `Gray`, …) and `theme.Color` for component colours.

Enum metadata (optional interfaces on the app's named string types):

```go
type Labeler interface{ Label() string }
type Colorer interface{ Color() theme.Color }
type Iconer  interface{ Icon() icon.Name }

// form.Select("status").Enum(models.PostDraft, models.PostPublished)
// → options use Label(); t.Badge("status") uses Color() and Icon() when the value implements them.
```

i18n:

```go
package lang

type Args map[string]any

func T(ctx context.Context, key string, args ...Args) string
func Choice(ctx context.Context, key string, n int, args ...Args) string  // CLDR plural categories
func Locale(ctx context.Context) string
func Dir(ctx context.Context) string                                     // "ltr" | "rtl"

// Text is what every label-taking builder method accepts.
// It is a string type, so untyped string constants convert implicitly:
//   form.TextInput("title").Label("Title")                  // literal text
//   form.TextInput("title").Label(lang.Key("posts.title"))  // looked up per request
type Text string

func Key(key string, args ...Args) Text   // returns a marked value ("\x00k:" + key + encoded args), resolved at render time
func (t Text) Resolve(ctx context.Context) string

// Panel configuration.
// panel.New[U]("admin").Locales("en", "de", "ar").DefaultLocale("en").Translations(appLang)
// //go:embed lang/*.json
// var appLang embed.FS
```

**Why `Text` is a string type.** ADR-012 requires every label method to accept both a plain string and `lang.Key(...)`. A named string type gives that without `any`:

- Literals work unchanged.
- `lang.Key` returns a marked `Text`, which the renderer resolves for the request locale.
- **Cost:** a non-constant `string` variable needs an explicit `lang.Text(s)` conversion.
- The marker prefix is an implementation detail. `Text` values are never shown unresolved, because every node passes through `Resolve` when it is rendered.

Catalogue format (`lang/de.json`):

```json
{
  "actions.create.label": "Erstellen",
  "tables.pagination.overview": "Zeige :first bis :last von :total Ergebnissen",
  "tables.selection.count": "{1} :count Datensatz ausgewählt|[2,*] :count Datensätze ausgewählt",
  "validation.required": "Das Feld :attribute ist erforderlich."
}
```

## Wire and TypeScript

```ts
interface ThemeShared {               // tungsten.theme (Once, per panel + theme hash)
  vars: { light: Record<string, string>; dark: Record<string, string> };   // "--primary": "oklch(0.55 0.2 264)"
  darkMode: 'off' | 'light' | 'dark' | 'system';
  font?: { family: string; url?: string };
  brand: { name: string; logoUrl?: string; darkLogoUrl?: string; logoHeight?: string };
}

interface LocaleShared {              // tungsten.locale
  code: string;                       // "de"
  dir: 'ltr' | 'rtl';
  available: { code: string; label: string }[];
}

// tungsten.messages: Record<string, string>   (Once, keyed by locale + catalogue hash; ADR-001)

type SemanticColor = 'primary' | 'success' | 'warning' | 'danger' | 'info' | 'gray' | `named:${string}`;
```

**Core APIs:**

- `<PanelTheme>`, `useAppearance()` returning `{ appearance, setAppearance }`, stored in `localStorage['tungsten.appearance']`.
- `useT()` returning `t(key, args?)`.
- `useLocale()`.
- `colorClasses(color: SemanticColor, variant: 'solid' | 'soft' | 'text')`. This is the one place that maps semantic colours to Tailwind classes such as `bg-success text-success-foreground`. Registry components call it, so developers see one mapping to edit.

## shadcn components

| Part | shadcn | Extra library | Gap |
|---|---|---|---|
| Appearance switcher | `dropdown-menu` (inside the user menu), `button` | none | none |
| Locale switcher | `dropdown-menu`, or `select` on auth pages | none | none |
| Tokens | shadcn's `app.css` variables + `@theme inline` (research/shadcn.md §3) | none | `success`, `warning` and `info` are not shadcn tokens; added by `@tungsten/theme` |
| RTL | the CLI `rtl` transform; `direction` provider on Base UI (research/shadcn.md §5) | none | none |
| Date and number formatting | none (server); `Intl` in pickers | `date-fns` locales for `calendar` (comes with `calendar`) | none |

## Server lifecycle

**Startup:**

1. Generate palettes for every configured colour. Compute light and dark token sets. Each `-foreground` token is the shade with at least 4.5:1 contrast against its background.
2. Hash the token set.
3. Load the framework catalogue (embedded) and the app's catalogues, and merge them so that app keys win.
4. Check every locale for missing keys against `en`. Debug mode logs them; `tungsten:doctor --strict` fails on them.

**Per request:**

1. Locale middleware, in the panel group, picks the first match from:
   1. the `?locale=` query parameter on the switcher route, which writes the session;
   2. the session key `tungsten.locale`;
   3. `Accept-Language`;
   4. the panel default.

   It stores the result in the context (https://laravel.com/go/docs/context).
2. The shared props `tungsten.locale`, `tungsten.messages` (`Once`; https://laravel.com/go/docs/inertia#once-props) and `tungsten.theme` (`Once`) are added with `inertia.Share` (https://laravel.com/go/docs/inertia#shared-data). Whether `Once` works for nested shared keys such as `tungsten.theme` is UNVERIFIED. The fallback is top-level keys `adminTheme` and `adminMessages`.
3. Builders resolve `lang.Key` labels during node rendering. Cells and entries format numbers and dates with the locale (`x/text/number`) and the panel's date formats.
4. The `<html lang dir>` attributes are set by core on mount, and on first paint by the inline head script (ADR-009).

## Dependencies

- **Subsystems:** every renderer (colours, labels), `panels.md` (configuration), `console-generators.md` (`tungsten:install` adds the theme item and head script; `tungsten:doctor` checks tokens and keys), `forms.md` (validation messages).
- **ADRs:** ADR-008, ADR-009, ADR-012.
- **Laravel for Go:**
  - `inertia.Share`, `inertia.Once` (https://laravel.com/go/docs/inertia)
  - head metadata for the font stylesheet and favicon (https://laravel.com/go/docs/head)
  - session (https://laravel.com/go/docs/session)
  - `rule.Message` and `validation.Failure` for messages (https://laravel.com/go/docs/validation#custom-messages-and-labels; src: validation/validation.go)
- **Go:** `golang.org/x/text/feature/plural`, `golang.org/x/text/number`, `golang.org/x/text/language` (for `Accept-Language` matching).
- **shadcn:** theming and the CLI transforms (research/shadcn.md §3, §9).

## Testing (tungstentest)

```go
admin.WithLocale("de").List("posts").AssertSee("Erstellen")             // a framework string
admin.WithLocale("de").Create("posts").Submit().
	AssertErrorMessage("title", "Das Feld Titel ist erforderlich.")
admin.AssertTheme(func(th tungstentest.Theme) { th.AssertVar("light", "--primary", "oklch(0.55 0.2 264)") })
```

Unit tests in `theme` compare the generated palettes for Tailwind colours with the published Tailwind v4 OKLCH values, with a tolerance of 0.005. Contrast tests assert that each `-foreground` meets 4.5:1. A `lang` test runs every catalogue through the placeholder parser.

## Open questions

1. **Label parameter type.** Options: the string type `lang.Text` (above), `any`, or two methods (`Label(string)` and `LabelKey(key)`). **Recommended:** `lang.Text`. Literals stay short and it avoids `any`. Revisit if the marker encoding proves awkward in tests.
2. **Palette naming.** **Recommended:** the `theme/palette` subpackage, as decided above. ADR-009 and `00-vision-and-scope.md` need a one-line update each.
3. **Persist appearance per user on the server** (to sync across devices)? **Recommended:** no in v1. Use localStorage, matching shadcn's dark-mode guide.
4. **Ship a `make:tungsten-theme` command** that writes a registry theme item into `app.css` from the Go theme (avoiding the first-visit colour flash)? **Recommended:** fold it into `tungsten:install --theme` (ADR-009), with no separate command.

## As built (M5)

Theming is in ADR-009, "Milestone 5 result", and i18n in ADR-012, "Milestone 5 result". The blog shows both: two themes (`examples/blog/admin/panel.go`, `examples/blog/writer/panel.go`) and a German fixture (`examples/blog/lang/de.json`) that also translates the blog's own `posts.fields.title` label.
