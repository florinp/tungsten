package palette

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// OKLCH is one colour. L is lightness 0..1, C chroma, H hue in degrees.
type OKLCH struct{ L, C, H float64 }

// String returns the colour as CSS in Tailwind's style, for example
// "oklch(62.3% 0.214 259.815)". L is a percentage with up to one decimal
// place. C and H have up to three decimals. Trailing zeros are trimmed.
// When C rounds to 0 the hue is "none", as in Tailwind's gray palettes.
func (c OKLCH) String() string {
	ch, h := format(c.C, 3), format(normHue(c.H), 3)
	if h == "360" {
		h = "0"
	}
	if ch == "0" {
		h = "none"
	}
	return "oklch(" + format(c.L*100, 1) + "% " + ch + " " + h + ")"
}

// Hex returns the colour as "#rrggbb". Colours outside sRGB are clipped
// per channel.
func (c OKLCH) Hex() string {
	r, g, b := c.linearRGB()
	return fmt.Sprintf("#%02x%02x%02x", toByte(r), toByte(g), toByte(b))
}

// Contrast returns the WCAG 2 contrast ratio of a and b, from 1 to 21.
// It uses the sRGB relative luminance of the clipped colours.
func Contrast(a, b OKLCH) float64 {
	la, lb := a.luminance(), b.luminance()
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// ParseHex parses "#rgb" or "#rrggbb". Case does not matter. The leading
// "#" is optional for "#rrggbb" only: a bare "bad" or "add" is more likely
// a mistake than a colour.
func ParseHex(s string) (OKLCH, error) {
	h, ok := canonicalHex(s)
	if !ok {
		return OKLCH{}, fmt.Errorf("palette: bad hex colour %q: want #rgb or #rrggbb", s)
	}
	v, err := strconv.ParseUint(h[1:], 16, 32)
	if err != nil {
		return OKLCH{}, fmt.Errorf("palette: bad hex colour %q: want #rgb or #rrggbb", s)
	}
	r := decode(float64(v>>16&0xff) / 255)
	g := decode(float64(v>>8&0xff) / 255)
	b := decode(float64(v&0xff) / 255)
	return fromLinearRGB(r, g, b), nil
}

// fromLinearRGB converts linear sRGB to OKLCH with Björn Ottosson's
// matrices (https://bottosson.github.io/posts/oklab/).
func fromLinearRGB(r, g, b float64) OKLCH {
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)

	L := 0.2104542553*l + 0.7936177850*m - 0.0040720468*s
	A := 1.9779984951*l - 2.4285922050*m + 0.4505937099*s
	B := 0.0259040371*l + 0.7827717662*m - 0.8086757660*s

	return OKLCH{L: L, C: math.Hypot(A, B), H: normHue(math.Atan2(B, A) * 180 / math.Pi)}
}

// linearRGB converts to linear sRGB without clipping.
func (c OKLCH) linearRGB() (r, g, b float64) {
	hr := c.H * math.Pi / 180
	A, B := c.C*math.Cos(hr), c.C*math.Sin(hr)

	l := c.L + 0.3963377774*A + 0.2158037573*B
	m := c.L - 0.1055613458*A - 0.0638541728*B
	s := c.L - 0.0894841775*A - 1.2914855480*B
	l, m, s = l*l*l, m*m*m, s*s*s

	r = 4.0767416621*l - 3.3077115913*m + 0.2309699292*s
	g = -1.2684380046*l + 2.6097574011*m - 0.3413193965*s
	b = -0.0041960863*l - 0.7034186147*m + 1.7076147010*s
	return r, g, b
}

// gamutEps absorbs floating-point and matrix rounding error, so that
// colours parsed from hex count as in gamut.
const gamutEps = 1e-5

// inGamut reports whether the colour converts to sRGB without clipping.
func (c OKLCH) inGamut() bool {
	r, g, b := c.linearRGB()
	for _, v := range [3]float64{r, g, b} {
		if v < -gamutEps || v > 1+gamutEps {
			return false
		}
	}
	return true
}

// clampChroma lowers C, keeping L and H, until the colour is in sRGB.
func (c OKLCH) clampChroma() OKLCH {
	if c.inGamut() {
		return c
	}
	lo, hi := 0.0, c.C
	for range 40 {
		mid := (lo + hi) / 2
		if (OKLCH{c.L, mid, c.H}).inGamut() {
			lo = mid
		} else {
			hi = mid
		}
	}
	c.C = lo
	return c
}

func (c OKLCH) luminance() float64 {
	r, g, b := c.linearRGB()
	return 0.2126*clamp01(r) + 0.7152*clamp01(g) + 0.0722*clamp01(b)
}

// decode is the sRGB transfer function: gamma-encoded to linear.
func decode(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

// encode is the inverse of decode.
func encode(v float64) float64 {
	if v <= 0.0031308 {
		return v * 12.92
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}

func toByte(linear float64) int {
	return int(math.Round(encode(clamp01(linear)) * 255))
}

func clamp01(v float64) float64 {
	return math.Min(1, math.Max(0, v))
}

func normHue(h float64) float64 {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	if h >= 360 {
		h = 0
	}
	return h
}

// format prints v with at most prec decimals and no trailing zeros.
func format(v float64, prec int) string {
	s := strconv.FormatFloat(v, 'f', prec, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	if s == "-0" {
		s = "0"
	}
	return s
}
