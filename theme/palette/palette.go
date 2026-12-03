// Package palette holds colour palettes for panel themes.
//
// A Color is a palette of 11 shades, 50 to 950, in OKLCH. The Tailwind
// CSS v4 palettes ship as variables (Blue, Zinc, ...). Hex and FromOKLCH
// generate a palette from one colour.
//
// Generation runs once, when the panel is configured. A bad input does not
// panic: the Color carries an error, which the panel's startup check
// reports through Err.
package palette

import "fmt"

// Shades lists the shade numbers of every palette, lightest first.
var Shades = []int{50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950}

// Color is a palette of shades 50, 100, 200, ..., 900, 950.
// The zero Color means "not set".
type Color struct {
	name   string
	shades [11]OKLCH
	err    error
}

func named(name string, shades [11]OKLCH) Color {
	return Color{name: name, shades: shades}
}

// Shade returns shade n. n must be one of Shades; Shade panics on any
// other n. A zero Color, or one with an error, returns the zero OKLCH.
func (c Color) Shade(n int) OKLCH {
	return c.shades[shadeIndex(n)]
}

// IsZero reports whether c is the zero Color, meaning "not set".
func (c Color) IsZero() bool {
	return c.name == "" && c.err == nil
}

// Err returns the error from generating c, or nil. The error names the
// bad input.
func (c Color) Err() error {
	return c.err
}

// Name returns "blue" for a named palette, the input colour such as
// "#4f46e5" or "oklch(55% 0.2 270)" for a generated one, and "" for the
// zero Color.
func (c Color) Name() string {
	return c.name
}

// shades is Shades kept private, so a caller that changes Shades cannot
// break Shade.
var shades = [11]int{50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950}

func shadeIndex(n int) int {
	for i, s := range shades {
		if s == n {
			return i
		}
	}
	panic(fmt.Sprintf("palette: no shade %d (want one of 50, 100, ..., 900, 950)", n))
}
