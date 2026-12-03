package palette

import (
	"fmt"
	"math"
	"strings"
)

// Generation tables, one entry per shade in Shades order.
//
// chromaticL and refC are the means over Tailwind v4's 17 chromatic
// palettes (Red to Rose) of each shade's lightness and chroma. grayL is
// the mean lightness of Tailwind's five gray palettes (Slate, Gray, Zinc,
// Neutral, Stone). TestTables recomputes all three from tailwind.go.
var (
	chromaticL = [11]float64{0.977, 0.950, 0.905, 0.840, 0.754, 0.683, 0.598, 0.515, 0.446, 0.395, 0.278}
	refC       = [11]float64{0.018, 0.042, 0.080, 0.135, 0.189, 0.214, 0.213, 0.187, 0.154, 0.124, 0.088}
	grayL      = [11]float64{0.985, 0.968, 0.924, 0.870, 0.707, 0.553, 0.443, 0.372, 0.274, 0.210, 0.138}
)

// achromaticC is the chroma below which an input counts as gray. Pure
// grays parsed from hex have chroma near 1e-8; a one-step channel
// difference in a mid or light gray, such as #808081, gives about 0.0015.
const achromaticC = 0.004

// maxInputC bounds FromOKLCH's chroma. sRGB tops out near 0.32 and
// Display P3 near 0.37, so a larger value is a mistake, such as chroma
// given as a percentage.
const maxInputC = 0.5

// Hex generates a palette from a hex colour in any form ParseHex accepts.
// On bad input the Color carries an error; see Err.
//
// Every shade has a fixed lightness and the input's hue. Chroma follows
// the mean chroma curve of Tailwind's chromatic palettes, scaled so that
// the shade whose lightness is closest to the input's gets the input's
// chroma. Each shade's chroma is then lowered, if needed, until the shade
// fits in sRGB. A gray input yields a pure gray palette with the mean
// lightness of Tailwind's gray palettes.
//
// The input colour itself is not one of the shades unless its lightness
// happens to match the table.
func Hex(s string) Color {
	in, err := ParseHex(s)
	if err != nil {
		return Color{name: s, err: err}
	}
	canon, _ := canonicalHex(s)
	return generate(canon, in)
}

// FromOKLCH generates a palette from an OKLCH colour: l is lightness 0..1,
// c chroma 0..0.5, h hue in degrees. It works like Hex. Out-of-range or
// non-finite input gives a Color that carries an error; see Err.
func FromOKLCH(l, c, h float64) Color {
	in := OKLCH{L: l, C: c, H: h}
	bad := func(why string) Color {
		return Color{
			name: fmt.Sprintf("oklch(%g %g %g)", l, c, h),
			err:  fmt.Errorf("palette: bad OKLCH colour l=%g c=%g h=%g: %s", l, c, h, why),
		}
	}
	switch {
	case !finite(l) || !finite(c) || !finite(h):
		return bad("values must be finite")
	case l < 0 || l > 1:
		return bad("l must be in 0..1 (a fraction, not a percentage)")
	case c < 0 || c > maxInputC:
		return bad(fmt.Sprintf("c must be in 0..%g", maxInputC))
	}
	in.H = normHue(h)
	return generate(in.String(), in)
}

func generate(name string, in OKLCH) Color {
	out := Color{name: name}
	if in.C < achromaticC {
		for i, l := range grayL {
			out.shades[i] = OKLCH{L: l}
		}
		return out
	}
	a := 0
	for i, l := range chromaticL {
		if math.Abs(l-in.L) < math.Abs(chromaticL[a]-in.L) {
			a = i
		}
	}
	scale := in.C / refC[a]
	for i, l := range chromaticL {
		out.shades[i] = OKLCH{L: l, C: refC[i] * scale, H: in.H}.clampChroma()
	}
	return out
}

// canonicalHex returns s as lower-case "#rrggbb", or false if s is not a
// hex colour.
func canonicalHex(s string) (string, bool) {
	h := strings.ToLower(strings.TrimPrefix(s, "#"))
	if len(h) == 3 && len(s) == 4 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return "", false
	}
	for i := range len(h) {
		if !strings.ContainsRune("0123456789abcdef", rune(h[i])) {
			return "", false
		}
	}
	return "#" + h, true
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
