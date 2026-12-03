package palette

import (
	"bufio"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var byName = map[string]Color{
	"slate": Slate, "gray": Gray, "zinc": Zinc, "neutral": Neutral, "stone": Stone,
	"red": Red, "orange": Orange, "amber": Amber, "yellow": Yellow, "lime": Lime,
	"green": Green, "emerald": Emerald, "teal": Teal, "cyan": Cyan, "sky": Sky,
	"blue": Blue, "indigo": Indigo, "violet": Violet, "purple": Purple,
	"fuchsia": Fuchsia, "pink": Pink, "rose": Rose,
}

var chromatic = []Color{
	Red, Orange, Amber, Yellow, Lime, Green, Emerald, Teal, Cyan, Sky,
	Blue, Indigo, Violet, Purple, Fuchsia, Pink, Rose,
}

// hueDiff is the angle between two hues in degrees, 0..180.
func hueDiff(a, b float64) float64 {
	d := math.Abs(normHue(a) - normHue(b))
	return math.Min(d, 360-d)
}

func TestNamedPalettesMatchTailwind(t *testing.T) {
	f, err := os.Open("testdata/tailwind-colors.css")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	re := regexp.MustCompile(`^--color-([a-z]+)-(\d+): oklch\(([\d.]+)% ([\d.]+) ([\d.]+|none)\);$`)
	seen := map[string]int{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "--color-") {
			continue
		}
		m := re.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("cannot parse %q", line)
		}
		c, ok := byName[m[1]]
		if !ok {
			t.Errorf("no Go palette for %q", m[1])
			continue
		}
		shade, _ := strconv.Atoi(m[2])
		l, _ := strconv.ParseFloat(m[3], 64)
		ch, _ := strconv.ParseFloat(m[4], 64)
		h := 0.0
		if m[5] != "none" {
			h, _ = strconv.ParseFloat(m[5], 64)
		}
		want := OKLCH{L: l / 100, C: ch, H: h}
		got := c.Shade(shade)
		if math.Abs(got.L-want.L) > 0.005 || math.Abs(got.C-want.C) > 0.005 || hueDiff(got.H, want.H) > 0.005 {
			t.Errorf("%s-%d = %v, want %v", m[1], shade, got, want)
		}
		if c.Name() != m[1] {
			t.Errorf("%s: Name() = %q", m[1], c.Name())
		}
		seen[m[1]]++
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	for name := range byName {
		if seen[name] != len(Shades) {
			t.Errorf("%s: %d shades in testdata, want %d", name, seen[name], len(Shades))
		}
	}
}

// TestTables checks that the generation tables are the documented means
// of the named palettes, rounded to three decimals.
func TestTables(t *testing.T) {
	grays := []Color{Slate, Gray, Zinc, Neutral, Stone}
	for i, n := range Shades {
		var l, c, gl float64
		for _, p := range chromatic {
			l += p.Shade(n).L / float64(len(chromatic))
			c += p.Shade(n).C / float64(len(chromatic))
		}
		for _, p := range grays {
			gl += p.Shade(n).L / float64(len(grays))
		}
		for _, x := range []struct {
			name      string
			got, want float64
		}{
			{"chromaticL", chromaticL[i], l},
			{"refC", refC[i], c},
			{"grayL", grayL[i], gl},
		} {
			if math.Abs(x.got-x.want) > 0.0005 {
				t.Errorf("%s[%d] = %.3f, want %.4f", x.name, n, x.got, x.want)
			}
		}
	}
}

func TestParseHex(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"#3b82f6", "#3b82f6"},
		{"#4F46E5", "#4f46e5"},
		{"0f766e", "#0f766e"},
		{"#abc", "#aabbcc"},
		{"#000000", "#000000"},
		{"#ffffff", "#ffffff"},
		{"#808080", "#808080"},
		{"#ff0000", "#ff0000"},
		{"#00ff00", "#00ff00"},
		{"#0000ff", "#0000ff"},
	} {
		c, err := ParseHex(tc.in)
		if err != nil {
			t.Errorf("ParseHex(%q): %v", tc.in, err)
			continue
		}
		if got := c.Hex(); got != tc.want {
			t.Errorf("ParseHex(%q).Hex() = %q, want %q", tc.in, got, tc.want)
		}
	}

	for _, in := range []string{"", "#", "#12", "#1234", "#gggggg", "blue", "#3b82f6ff", "##3b82f6", "+3b82f", " #3b82f6", "bad", "abc"} {
		if _, err := ParseHex(in); err == nil {
			t.Errorf("ParseHex(%q): want error", in)
		}
	}
}

func TestParseHexValue(t *testing.T) {
	// Tailwind v3 blue-500 is #3b82f6, which v4 lists as roughly
	// oklch(62.3% 0.188 259.8) before widening its chroma to Display P3.
	c, err := ParseHex("#3b82f6")
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(c.L-0.623) > 0.001 || math.Abs(c.C-0.188) > 0.001 || hueDiff(c.H, 259.8) > 0.1 {
		t.Errorf("ParseHex(#3b82f6) = %v", c)
	}
}

func TestHexGeneratesBlue(t *testing.T) {
	in, _ := ParseHex("#3b82f6")
	g := Hex("#3b82f6")
	if err := g.Err(); err != nil {
		t.Fatal(err)
	}
	for i, n := range Shades {
		got := g.Shade(n)
		if got.L != chromaticL[i] {
			t.Errorf("shade %d: L = %v, want %v", n, got.L, chromaticL[i])
		}
		if got.C > 0.01 && hueDiff(got.H, in.H) > 1 {
			t.Errorf("shade %d: H = %v, want %v", n, got.H, in.H)
		}
		if !got.inGamut() {
			t.Errorf("shade %d: %v is outside sRGB", n, got)
		}
	}

	// Looser than 0.03 on purpose. The lightness table is the mean over
	// all chromatic hues, and Tailwind's blue sits up to 0.06 darker than
	// that mean at 400 to 600 (Tailwind's lightness varies with hue:
	// yellow-500 is 0.795, indigo-500 0.585). For chroma, #3b82f6 is
	// Tailwind v3's sRGB blue-500 with C 0.188 where v4 uses a Display P3
	// 0.214, and the mean chroma curve peaks at 500 while blue's peaks at
	// 600 to 700, which leaves 700 0.078 short.
	const tolL, tolC = 0.065, 0.08
	for _, n := range []int{300, 400, 500, 600, 700} {
		got, want := g.Shade(n), Blue.Shade(n)
		if math.Abs(got.L-want.L) > tolL || math.Abs(got.C-want.C) > tolC {
			t.Errorf("shade %d = %v, want near %v", n, got, want)
		}
	}
}

func TestGeneratedShadesInGamut(t *testing.T) {
	inputs := []Color{
		Hex("#ff0000"), Hex("#00ff00"), Hex("#0000ff"), Hex("#ffff00"),
		Hex("#00ffff"), Hex("#ff00ff"), Hex("#4f46e5"), Hex("#0f766e"),
		Hex("#fefefe"), Hex("#010101"), Hex("#f0f8ff"), Hex("#1e1b4b"),
		FromOKLCH(0.7, 0.4, 145), FromOKLCH(0.5, 0.37, 30), FromOKLCH(0, 0.2, 0),
		FromOKLCH(1, 0.2, 90),
	}
	for _, c := range chromatic {
		inputs = append(inputs, Hex(c.Shade(500).Hex()))
	}
	for _, c := range inputs {
		if err := c.Err(); err != nil {
			t.Errorf("%s: %v", c.Name(), err)
			continue
		}
		for _, n := range Shades {
			if s := c.Shade(n); !s.inGamut() {
				t.Errorf("%s shade %d: %v is outside sRGB", c.Name(), n, s)
			}
		}
	}
}

func TestGenerateKeepsInputChromaAtAnchor(t *testing.T) {
	// #0f766e (teal-700 in v3) is in gamut at the anchor shade, so the
	// anchor gets the input's chroma unchanged.
	in, _ := ParseHex("#0f766e")
	g := Hex("#0f766e")
	a := 0
	for i, l := range chromaticL {
		if math.Abs(l-in.L) < math.Abs(chromaticL[a]-in.L) {
			a = i
		}
	}
	if !(OKLCH{chromaticL[a], in.C, in.H}).inGamut() {
		t.Fatal("test input must fit in sRGB at the anchor lightness")
	}
	if got := g.Shade(Shades[a]); math.Abs(got.C-in.C) > 1e-9 {
		t.Errorf("anchor %d: C = %v, want %v", Shades[a], got.C, in.C)
	}
}

func TestAchromatic(t *testing.T) {
	for _, c := range []Color{Hex("#808080"), Hex("#000"), Hex("#fff"), FromOKLCH(0.5, 0, 123), FromOKLCH(0.5, 0.001, 45)} {
		for i, n := range Shades {
			s := c.Shade(n)
			if s != (OKLCH{L: grayL[i]}) {
				t.Errorf("%s shade %d = %+v, want gray L %v", c.Name(), n, s, grayL[i])
			}
		}
	}
}

func TestErr(t *testing.T) {
	for _, tc := range []struct {
		name    string
		c       Color
		wantErr bool
	}{
		{"bad hex", Hex("bad"), true},
		{"empty hex", Hex(""), true},
		{"good hex", Hex("#4f46e5"), false},
		{"short hex", Hex("#4af"), false},
		{"short hex without #", Hex("add"), true},
		{"good oklch", FromOKLCH(0.55, 0.2, 270), false},
		{"hue wraps", FromOKLCH(0.55, 0.2, -90), false},
		{"l as percent", FromOKLCH(55, 0.2, 270), true},
		{"negative c", FromOKLCH(0.5, -0.1, 270), true},
		{"huge c", FromOKLCH(0.5, 20, 270), true},
		{"nan", FromOKLCH(math.NaN(), 0.1, 0), true},
		{"inf hue", FromOKLCH(0.5, 0.1, math.Inf(1)), true},
		{"named", Blue, false},
	} {
		err := tc.c.Err()
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: Err() = %v, want error %v", tc.name, err, tc.wantErr)
		}
		if tc.c.IsZero() {
			t.Errorf("%s: IsZero() = true", tc.name)
		}
	}
	if err := Hex("bad").Err(); !strings.Contains(err.Error(), `"bad"`) {
		t.Errorf("Hex(bad).Err() = %v, want it to name the input", err)
	}
}

func TestZeroAndName(t *testing.T) {
	var zero Color
	if !zero.IsZero() || zero.Err() != nil || zero.Name() != "" {
		t.Errorf("zero Color: IsZero %v, Err %v, Name %q", zero.IsZero(), zero.Err(), zero.Name())
	}
	for _, tc := range []struct {
		c    Color
		want string
	}{
		{Blue, "blue"},
		{Hex("#4F46E5"), "#4f46e5"},
		{Hex("#4af"), "#44aaff"},
		{FromOKLCH(0.55, 0.2, -90), "oklch(55% 0.2 270)"},
	} {
		if got := tc.c.Name(); got != tc.want {
			t.Errorf("Name() = %q, want %q", got, tc.want)
		}
	}
}

func TestShadePanics(t *testing.T) {
	for _, n := range []int{0, 25, 150, 1000} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Shade(%d): want panic", n)
				}
			}()
			Blue.Shade(n)
		}()
	}
}

func TestContrast(t *testing.T) {
	white, black := OKLCH{L: 1}, OKLCH{}
	blue := Blue.Shade(600)
	for _, tc := range []struct {
		name string
		a, b OKLCH
		want float64
	}{
		{"white on black", white, black, 21},
		{"black on white", black, white, 21},
		{"white on white", white, white, 1},
		{"self", blue, blue, 1},
	} {
		if got := Contrast(tc.a, tc.b); math.Abs(got-tc.want) > 0.01 {
			t.Errorf("%s: Contrast = %v, want %v", tc.name, got, tc.want)
		}
	}
	// #767676 is the classic gray at 4.54:1 on white.
	gray, _ := ParseHex("#767676")
	if got := Contrast(gray, white); math.Abs(got-4.54) > 0.01 {
		t.Errorf("#767676 on white: Contrast = %v, want 4.54", got)
	}
}

func TestString(t *testing.T) {
	for _, tc := range []struct {
		c    OKLCH
		want string
	}{
		{Blue.Shade(500), "oklch(62.3% 0.214 259.815)"},
		{Blue.Shade(50), "oklch(97% 0.014 254.604)"},
		{Red.Shade(50), "oklch(97.1% 0.013 17.38)"},
		{Neutral.Shade(50), "oklch(98.5% 0 none)"},
		{OKLCH{L: 1}, "oklch(100% 0 none)"},
		{OKLCH{L: 0.12345, C: 0.10004, H: 359.9999}, "oklch(12.3% 0.1 0)"},
	} {
		if got := tc.c.String(); got != tc.want {
			t.Errorf("String() = %q, want %q", got, tc.want)
		}
	}
}
