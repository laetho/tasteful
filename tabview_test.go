package tasteful

import (
	"testing"

	"github.com/gogpu/gg"
	"github.com/gogpu/ui/render"
)

// tabMeasure measures text with the same canvas the TabView painter uses, by
// invoking elideTabLabel with a fixed measure-backed canvas.
func TestElideTabLabelFitsAndEllipsizes(t *testing.T) {
	canvas := render.NewCanvas(gg.NewContext(1, 1), 1, 1)
	m := func(s string) float32 { return canvas.MeasureText(s, tabViewFontSize, false) }

	cases := []struct {
		name  string
		label string
		width float32
		want  string // exact expected label
	}{
		{"fits", "New chat", 200, "New chat"},
		{"empty", "", 100, ""},
		{"too wide", "A very long pipeline chat title that must fit", 90, ""}, // ellipsized, exact length checked below
		{"zero width", "New chat", 0, "New chat"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := elideTabLabel(canvas, c.label, c.width, tabViewFontSize, false)
			if c.name == "too wide" {
				if m(got) > c.width {
					t.Fatalf("elideTabLabel(%q,%v) = %q, width %v > %v", c.label, c.width, got, m(got), c.width)
				}
				if got == c.label {
					t.Fatalf("expected an ellipsis for a label wider than %v", c.width)
				}
				return
			}
			if got != c.want {
				t.Fatalf("elideTabLabel(%q,%v) = %q, want %q", c.label, c.width, got, c.want)
			}
		})
	}
}
