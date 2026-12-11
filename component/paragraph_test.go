package component

import (
	"image"
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

func TestParagraphWrapsAtNarrowWidth(t *testing.T) {
	theme := tasteful.New()
	p := Paragraph(theme, "This is a long sentence that needs to wrap at a narrow width instead of clipping.")

	narrow := p.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(120, 600)))
	wide := p.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(800, 600)))

	if narrow.Width > 120 {
		t.Errorf("narrow width = %v, want <= 120", narrow.Width)
	}
	if narrow.Height <= wide.Height {
		t.Errorf("narrow height = %v, want > wide height %v", narrow.Height, wide.Height)
	}
	if wide.Width > 800 {
		t.Errorf("wide width = %v, want <= 800", wide.Width)
	}
}

func TestParagraphColor(t *testing.T) {
	theme := tasteful.New()
	red := widget.RGBA(1, 0, 0, 1)
	img := renderImage(t, Paragraph(theme, "The quick brown fox.", ParagraphColor(red)), theme, 300, 60)
	if !hasColorNear(img, red, 0.05) {
		t.Error("ParagraphColor was not honoured: render lacks the requested colour")
	}
}

func TestParagraphSecondaryColor(t *testing.T) {
	theme := tasteful.New()
	img := renderImage(t, Paragraph(theme, "Muted helper text.", ParagraphSecondary()), theme, 300, 60)
	if !hasColorNear(img, theme.Colors.TextSecondary, 0.05) {
		t.Error("ParagraphSecondary was not honoured: render lacks TextSecondary")
	}
}

func TestParagraphBoldControlsWeight(t *testing.T) {
	theme := tasteful.New()
	text := "Weight matters to the reader"
	regular := renderImage(t, Paragraph(theme, text), theme, 300, 60)
	bold := renderImage(t, Paragraph(theme, text, ParagraphBold()), theme, 300, 60)
	if countInk(bold) <= countInk(regular) {
		t.Errorf("bold ink = %d, want more than regular %d (bold=false drew bold)", countInk(bold), countInk(regular))
	}
}

func TestParagraphNilTheme(t *testing.T) {
	var p widget.Widget = Paragraph(nil, "nil theme paragraph")
	if size := p.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(200, 200))); size.Height <= 0 {
		t.Errorf("nil-theme paragraph layout height = %v, want > 0", size.Height)
	}
	img := renderImage(t, p, tasteful.New(), 200, 80)
	if countInk(img) == 0 {
		t.Error("nil-theme paragraph rendered blank")
	}
}

// renderImage lays out and draws w offscreen at wdxhwd.
func renderImage(t *testing.T, w widget.Widget, theme *tasteful.Theme, width, height int) *image.RGBA {
	t.Helper()
	r := offscreen.NewRenderer(width, height, offscreen.WithTheme(theme.AsTheme()))
	r.Render(w)
	return r.Image()
}

// countInk returns the number of non-transparent pixels in img.
func countInk(img *image.RGBA) int {
	if img == nil {
		return 0
	}
	b := img.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				n++
			}
		}
	}
	return n
}

// hasColorNear reports whether img contains a pixel within tolerance of c.
func hasColorNear(img *image.RGBA, c widget.Color, tol float32) bool {
	if img == nil {
		return false
	}
	tr, tg, tb := c.R*255, c.G*255, c.B*255
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			sr, sg, sb := float32(r)/257, float32(g)/257, float32(bl)/257
			if absf(sr-tr) <= tol*255 && absf(sg-tg) <= tol*255 && absf(sb-tb) <= tol*255 {
				return true
			}
		}
	}
	return false
}

func absf(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
