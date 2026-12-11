package component

import (
	"image"
	"testing"

	"github.com/gogpu/ui/core/linechart"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

func TestLineChartBackgroundFromTheme(t *testing.T) {
	dark := tasteful.NewDark()
	img := renderChart(t, LineChart(dark))
	got := pixelColor(img, 110, 100)
	if !colorNear(got, dark.Colors.Surface, 0.02) {
		t.Errorf("chart background = %v, want dark surface %v", got, dark.Colors.Surface)
	}
}

func TestLineChartBackgroundOverride(t *testing.T) {
	dark := tasteful.NewDark()
	want := widget.RGBA(0.10, 0.60, 0.30, 1)
	img := renderChart(t, LineChart(dark, linechart.BackgroundColor(want)))
	got := pixelColor(img, 110, 100)
	if !colorNear(got, want, 0.02) {
		t.Errorf("chart background = %v, want override %v", got, want)
	}
}

// renderChart lays out the chart at 220x158 and renders it offscreen.
func renderChart(t *testing.T, chart *linechart.Widget) *image.RGBA {
	t.Helper()
	dark := tasteful.NewDark()
	r := offscreen.NewRenderer(220, 200, offscreen.WithTheme(dark.AsTheme()))
	ctx := widget.NewContext()
	size := chart.Layout(ctx, geometry.Loose(geometry.Sz(220, 200)))
	chart.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	r.Render(chart)
	return r.Image()
}

// pixelColor returns the color of the pixel at (x, y) as a widget.Color.
func pixelColor(img *image.RGBA, x, y int) widget.Color {
	r, g, b, a := img.At(x, y).RGBA()
	return widget.RGBA(float32(r)/65535, float32(g)/65535, float32(b)/65535, float32(a)/65535)
}

// colorNear reports whether two colors are within tol of each other on each
// RGB channel.
func colorNear(got, want widget.Color, tol float32) bool {
	dt := func(a, b float32) float32 {
		if a > b {
			return a - b
		}
		return b - a
	}
	return dt(got.R, want.R) <= tol && dt(got.G, want.G) <= tol && dt(got.B, want.B) <= tol
}
