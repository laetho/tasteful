package tasteful

import (
	"math"
	"testing"

	"github.com/gogpu/ui/widget"
)

// compositeOver composites a straight-alpha foreground colour over an opaque
// background, matching how the render path blends an alpha colour onto a
// surface. Backgrounds are opaque, so the result is opaque.
func compositeOver(fg, bg widget.Color) widget.Color {
	a := float64(fg.A)
	return widget.Color{
		R: float32(float64(fg.R)*a + float64(bg.R)*(1-a)),
		G: float32(float64(fg.G)*a + float64(bg.G)*(1-a)),
		B: float32(float64(fg.B)*a + float64(bg.B)*(1-a)),
		A: 1,
	}
}

// relativeLuminance returns the WCAG relative luminance of an opaque colour.
// Components are expected in the range [0, 1].
func relativeLuminance(c widget.Color) float64 {
	lin := func(v float64) float64 {
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(float64(c.R)) + 0.7152*lin(float64(c.G)) + 0.0722*lin(float64(c.B))
}

// contrastRatio returns the WCAG contrast ratio between two opaque colours.
func contrastRatio(a, b widget.Color) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// assertContrast composites fg over bg (if fg is translucent) and asserts the
// contrast of the result against bg meets the WCAG threshold.
func assertContrast(t *testing.T, name string, fg, bg widget.Color, min float64) {
	t.Helper()
	composited := compositeOver(fg, bg)
	got := contrastRatio(composited, bg)
	if got < min {
		t.Errorf("%s: contrast %v (colour %v on %v) < %v", name, got, composited, bg, min)
	}
}

func TestContrastLight(t *testing.T) {
	c := Light()
	assertContrast(t, "Text/Background", c.Text, c.Background, 4.5)
	assertContrast(t, "Text/Surface", c.Text, c.Surface, 4.5)
	assertContrast(t, "TextSecondary/Background", c.TextSecondary, c.Background, 4.5)
	assertContrast(t, "TextSecondary/Surface", c.TextSecondary, c.Surface, 4.5)
	assertContrast(t, "TextSecondary/Chrome", c.TextSecondary, c.Chrome, 4.5)
	assertContrast(t, "AccentText/Accent", c.AccentText, c.Accent, 4.5)
	assertContrast(t, "InputBorder/Surface", c.InputBorder, c.Surface, 3)
	assertContrast(t, "InputBorder/Background", c.InputBorder, c.Background, 3)
}

func TestContrastDark(t *testing.T) {
	c := Dark()
	assertContrast(t, "Text/Background", c.Text, c.Background, 4.5)
	assertContrast(t, "Text/Surface", c.Text, c.Surface, 4.5)
	assertContrast(t, "TextSecondary/Background", c.TextSecondary, c.Background, 4.5)
	assertContrast(t, "TextSecondary/Surface", c.TextSecondary, c.Surface, 4.5)
	assertContrast(t, "TextSecondary/Chrome", c.TextSecondary, c.Chrome, 4.5)
	assertContrast(t, "AccentText/Accent", c.AccentText, c.Accent, 4.5)
	assertContrast(t, "InputBorder/Surface", c.InputBorder, c.Surface, 3)
	assertContrast(t, "InputBorder/Background", c.InputBorder, c.Background, 3)
}
