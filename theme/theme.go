// Package theme holds a panel's colours, radius, font and dark-mode policy
// (ADR-009), and the semantic colour names components accept.
//
// A Theme sets shadcn's CSS custom properties at run time, so one CSS build
// serves every panel. Only what a Theme sets is sent; the app's own
// resources/css/app.css supplies the rest.
//
//	panel.New[models.User]("admin").Theme(theme.Theme{
//		Primary:  palette.Indigo,
//		Gray:     palette.Zinc,
//		Radius:   theme.Rem(0.5),
//		DarkMode: theme.DarkModeSystem,
//	})
package theme

import (
	"errors"
	"fmt"
	"maps"
	"strconv"

	"github.com/florinp/tungsten/theme/palette"
	"github.com/florinp/tungsten/wire"
)

// Color is a semantic colour name. The installed UI maps each name to the
// app's CSS tokens.
type Color string

const (
	Primary Color = "primary"
	Gray    Color = "gray"
	Success Color = "success"
	Warning Color = "warning"
	Danger  Color = "danger"
	Info    Color = "info"
)

// DarkMode is whether a panel shows in dark colours.
type DarkMode = wire.DarkMode

const (
	// DarkModeSystem follows the system's setting, and lets the user pick
	// light or dark instead. It is the default.
	DarkModeSystem = wire.DarkModeSystem
	// DarkModeOff always shows the light colours, with no switch.
	DarkModeOff = wire.DarkModeOff
	// DarkModeLight starts light and lets the user switch.
	DarkModeLight = wire.DarkModeLight
	// DarkModeDark starts dark and lets the user switch.
	DarkModeDark = wire.DarkModeDark
)

// Theme is a panel's look. Every field is optional.
type Theme struct {
	// Primary colours buttons, links and the active navigation item.
	Primary palette.Color
	// Gray colours backgrounds, borders and muted text.
	Gray    palette.Color
	Danger  palette.Color
	Success palette.Color
	Warning palette.Color
	Info    palette.Color
	// Radius is the base corner radius, such as Rem(0.5).
	Radius Length
	Font   Font
	// DarkMode is the dark-mode policy; DarkModeSystem when empty.
	DarkMode DarkMode
}

// Font is a font family, and the URL of a stylesheet that loads it, such
// as one from fonts.bunny.net.
type Font struct {
	Family string
	URL    string
}

// Length is a CSS length.
type Length string

// Rem returns a length in rem.
func Rem(n float64) Length { return Length(strconv.FormatFloat(n, 'f', -1, 64) + "rem") }

// Check reports colours that failed to generate, such as palette.Hex with
// a malformed value.
func (t Theme) Check() error {
	var errs []error
	for name, c := range t.palettes() {
		if err := c.Err(); err != nil {
			errs = append(errs, fmt.Errorf("theme: %s: %w", name, err))
		}
	}
	switch t.DarkMode {
	case "", DarkModeSystem, DarkModeOff, DarkModeLight, DarkModeDark:
	default:
		errs = append(errs, fmt.Errorf("theme: %q is not a dark mode", t.DarkMode))
	}

	return errors.Join(errs...)
}

func (t Theme) palettes() map[string]palette.Color {
	return map[string]palette.Color{
		"Primary": t.Primary, "Gray": t.Gray, "Danger": t.Danger,
		"Success": t.Success, "Warning": t.Warning, "Info": t.Info,
	}
}

// Wire returns the theme as the browser applies it: custom properties for
// the light and the dark colours.
func (t Theme) Wire() wire.Theme {
	light, dark := map[string]string{}, map[string]string{}
	accent := func(name string, c palette.Color, lightShade, darkShade int) {
		if c.IsZero() || c.Err() != nil {
			return
		}
		set(light, name, c, lightShade)
		set(dark, name, c, darkShade)
	}
	accent("--primary", t.Primary, 600, 500)
	accent("--sidebar-primary", t.Primary, 600, 500)
	accent("--destructive", t.Danger, 600, 500)
	accent("--success", t.Success, 600, 500)
	accent("--warning", t.Warning, 500, 400)
	accent("--info", t.Info, 600, 400)
	if !t.Primary.IsZero() && t.Primary.Err() == nil {
		light["--ring"], dark["--ring"] = t.Primary.Shade(400).String(), t.Primary.Shade(500).String()
		light["--sidebar-ring"], dark["--sidebar-ring"] = light["--ring"], dark["--ring"]
		// Charts take the primary colour, so they match the rest of the
		// panel. Neighbouring series are shades far apart, so the two
		// slices of a doughnut are easy to tell apart.
		maps.Copy(light, shades(t.Primary, map[string]int{"--chart-1": 600, "--chart-2": 300, "--chart-3": 800, "--chart-4": 400, "--chart-5": 900}))
		maps.Copy(dark, shades(t.Primary, map[string]int{"--chart-1": 500, "--chart-2": 700, "--chart-3": 300, "--chart-4": 600, "--chart-5": 200}))
	}

	if g := t.Gray; !g.IsZero() && g.Err() == nil {
		maps.Copy(light, shades(g, map[string]int{
			"--foreground": 950, "--card-foreground": 950, "--popover-foreground": 950,
			"--muted": 100, "--muted-foreground": 500,
			"--secondary": 100, "--secondary-foreground": 900,
			"--accent": 100, "--accent-foreground": 900,
			"--border": 200, "--input": 200,
			"--sidebar": 50, "--sidebar-foreground": 950,
			"--sidebar-accent": 100, "--sidebar-accent-foreground": 900, "--sidebar-border": 200,
		}))
		maps.Copy(dark, shades(g, map[string]int{
			"--background": 950, "--foreground": 50,
			"--card": 900, "--card-foreground": 50,
			"--popover": 900, "--popover-foreground": 50,
			"--muted": 800, "--muted-foreground": 400,
			"--secondary": 800, "--secondary-foreground": 50,
			"--accent": 800, "--accent-foreground": 50,
			"--border": 800, "--input": 800,
			"--sidebar": 900, "--sidebar-foreground": 50,
			"--sidebar-accent": 800, "--sidebar-accent-foreground": 50, "--sidebar-border": 800,
		}))
	}
	if t.Radius != "" {
		light["--radius"], dark["--radius"] = string(t.Radius), string(t.Radius)
	}

	mode := t.DarkMode
	if mode == "" {
		mode = DarkModeSystem
	}

	return wire.Theme{Light: light, Dark: dark, DarkMode: mode, Font: t.Font.Family}
}

// set sets name to c's shade and name-foreground to the text colour that
// reads on it.
func set(vars map[string]string, name string, c palette.Color, shade int) {
	bg := c.Shade(shade)
	vars[name] = bg.String()
	vars[name+"-foreground"] = Foreground(c, shade).String()
}

func shades(c palette.Color, names map[string]int) map[string]string {
	out := make(map[string]string, len(names))
	for name, shade := range names {
		out[name] = c.Shade(shade).String()
	}

	return out
}

var white = palette.OKLCH{L: 1}

// Foreground returns the colour of text on c's shade: white when it has a
// contrast of at least 4.5:1, which WCAG asks of body text, else c's
// darkest shade, else whichever of the two contrasts more.
func Foreground(c palette.Color, shade int) palette.OKLCH {
	bg := c.Shade(shade)
	dark := c.Shade(950)
	whiteContrast, darkContrast := palette.Contrast(white, bg), palette.Contrast(dark, bg)
	switch {
	case whiteContrast >= 4.5:
		return white
	case darkContrast >= 4.5 || darkContrast > whiteContrast:
		return dark
	}

	return white
}
