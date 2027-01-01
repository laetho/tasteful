package tasteful_test

import (
	"testing"

	"github.com/gogpu/gg"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/render"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/component"
	"github.com/laetho/tasteful/icons/phosphor"
)

// The middle bar of the 18px menu icon used to cover two adjacent rows
// at half opacity, while its neighbours each occupied one solid row.
func TestSmallIconStrokeCoverage(t *testing.T) {
	for _, size := range []int{14, 16, 18, 20, 22, 24} {
		w := component.IconFrom(nil, phosphor.Set, "list", icon.Size(float32(size)), icon.Label("Menu"), icon.Color(widget.ColorWhite))
		r := offscreen.NewRenderer(size, size)
		r.Render(w)
		got := w.(interface {
			Bounds() geometry.Rect
			AccessibilityLabel() string
		})
		if got.Bounds().Width() != float32(size) || got.AccessibilityLabel() != "Menu" {
			t.Fatal("icon layout or label changed")
		}
		for _, y := range []int{size / 4, size / 2, 3 * size / 4} {
			var peak uint8
			for i := y - 1; i <= y+1; i++ {
				peak = max(peak, r.Image().RGBAAt(size/2, i).A)
			}
			if peak < 210 {
				t.Errorf("%dpx menu bar near y=%d: peak alpha %d", size, y, peak)
			}
		}
	}
}

func TestIconButtonPlusCoverage(t *testing.T) {
	d, _ := phosphor.Set.Get("plus")
	dc := gg.NewContext(36, 36)
	c := render.NewCanvas(dc, 36, 36)
	p := tasteful.ButtonPainter{Theme: tasteful.New()}.WithLeadingIcon(d, 18).WithIconOnly()
	p.PaintButton(c, button.PaintState{Bounds: geometry.NewRect(0, 0, 36, 36), Variant: button.TextOnly})
	img := dc.Image()
	for _, pt := range [][2]int{{18, 14}, {14, 18}} {
		_, _, _, a := img.At(pt[0], pt[1]).RGBA()
		if a < 0xe000 {
			t.Errorf("plus stem at %v: alpha %d", pt, a)
		}
	}
}

type iconCanvas struct {
	widget.Canvas
	scale  float32
	path   string
	bounds geometry.Rect
}

func (c *iconCanvas) DeviceScale() float32 { return c.scale }
func (c *iconCanvas) FillSVGPath(path string, _ float32, b geometry.Rect, _ widget.Color) {
	c.path, c.bounds = path, b
}

func TestIconHintUsesPhysicalRaster(t *testing.T) {
	c := &iconCanvas{Canvas: render.NewCanvas(gg.NewContext(40, 40), 40, 40)}
	d, _ := phosphor.Set.Get("list")
	draw := func(size, scale float32) string {
		c.scale = scale
		b := geometry.NewRect(1, 1, size, size)
		tasteful.DrawIcon(c, d, b, widget.ColorWhite)
		if c.bounds != b {
			t.Fatal("icon bounds changed")
		}
		return c.path
	}
	if draw(16, 1) == d.SVGData || draw(16, 1.25) != draw(20, 1) || draw(16, 2) != d.SVGData {
		t.Fatal("wrong path for display scale")
	}
	c.PushTransform(geometry.Pt(.4, .4))
	if draw(17.4, 1) != draw(18, 1) {
		t.Fatal("fractional origin not included in snapped size")
	}
	c.PopTransform()
	for _, other := range []icon.IconData{icon.FromSVG("list", 256, "M0 0H256V16H0Z"), icon.FromSVG("list", 24, d.SVGData)} {
		tasteful.DrawIcon(c, other, geometry.NewRect(0, 0, 18, 18), widget.ColorWhite)
		if c.path != other.SVGData {
			t.Fatal("modified custom icon")
		}
	}
}
