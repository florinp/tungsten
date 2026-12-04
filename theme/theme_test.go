package theme_test

import (
	"testing"

	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/theme/palette"
)

// Charts take the primary colour, in shades far enough apart to tell two
// slices of a doughnut apart, so they match the rest of the panel.
func TestChartsTakeShadesOfThePrimaryColour(t *testing.T) {
	w := theme.Theme{Primary: palette.Indigo}.Wire()
	for _, vars := range []map[string]string{w.Light, w.Dark} {
		seen := map[string]bool{}
		for _, name := range []string{"--chart-1", "--chart-2", "--chart-3", "--chart-4", "--chart-5"} {
			if vars[name] == "" || seen[vars[name]] {
				t.Errorf("%s is %q, want a shade of its own", name, vars[name])
			}
			seen[vars[name]] = true
		}
	}
	if w.Light["--chart-1"] != w.Light["--primary"] {
		t.Errorf("--chart-1 is %q, want the primary %q", w.Light["--chart-1"], w.Light["--primary"])
	}
	if w := (theme.Theme{}).Wire(); len(w.Light) != 0 {
		t.Errorf("a theme without colours sets %v", w.Light)
	}
}
