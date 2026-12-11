package component_test

import (
	"fmt"
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/component"
)

// wideRow builds a horizontally overflowing row of labelled boxes.
func wideRow(theme *tasteful.Theme) widget.Widget {
	c := theme.Colors
	items := make([]widget.Widget, 0, 8)
	for i := 1; i <= 8; i++ {
		items = append(items, primitives.Box(
			primitives.Text(fmt.Sprintf("Card %d", i)).FontSize(13).Color(c.Text),
		).Width(120).Height(60).Padding(8).Background(c.Surface).Rounded(6))
	}
	return primitives.HBox(items...).Gap(8)
}

// TestHorizontalScrollAreaRespectsNarrowWidth verifies a horizontal ScrollArea
// laid out under a narrow max-width constraint reports bounds that fit the
// constraint (it does not blow past its allotted width on the cross axis).
func TestHorizontalScrollAreaRespectsNarrowWidth(t *testing.T) {
	theme := tasteful.New()
	sa := component.ScrollArea(theme, wideRow(theme), component.ScrollAreaHorizontal())

	const maxW float32 = 200
	size := sa.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(maxW, 120)))
	if size.Width > maxW+0.5 {
		t.Fatalf("horizontal ScrollArea width = %v, want <= %v", size.Width, maxW)
	}
	if got := sa.ScrollView().ViewportSize().Width; got > maxW+0.5 {
		t.Errorf("viewport width = %v, want <= %v", got, maxW)
	}
}

// TestHorizontalScrollAreaClipsContent verifies the horizontal ScrollArea clips
// its overflowing content: no box *shape* (the surface fill) may appear to the
// right of its viewport, even though the content is wider than the viewport by
// design. Blame a gg CPU text bug (drawStringBitmap ignores the clip) the
// labels' ink may leak past the viewport on the CPU path; the test tolerates
// that text but must still catch a clipped shape leaking (a regression in the
// clip itself).
func TestHorizontalScrollAreaClipsContent(t *testing.T) {
	theme := tasteful.New()
	sa := component.ScrollArea(theme, wideRow(theme), component.ScrollAreaHorizontal())

	const viewW, viewH, leakW = 200, 120, 80
	// A fixed-width container constrains the viewport; the extra canvas width
	// on the right lets the test detect leaked shapes.
	container := primitives.Box(sa).Width(viewW).Height(viewH)
	r := offscreen.NewRenderer(viewW+leakW, viewH, offscreen.WithTheme(theme.AsTheme()))
	r.Render(container)
	img := r.Image()
	if img == nil {
		t.Fatal("nil image")
	}
	// The box surface fill is a light, opaque colour; the worry is a leaked
	// shape (a filled box), not the dark ink of a clipped label.
	for y := 0; y < viewH; y++ {
		for x := viewW; x < viewW+leakW; x++ {
			rr, gg_, bb, aa := img.At(x, y).RGBA()
			if aa != 0 && rr >= 0x8000 && gg_ >= 0x8000 && bb >= 0x8000 {
				t.Fatalf("leaked box shape at (%d,%d) past the viewport width %d", x, y, viewW)
			}
		}
	}
}

// TestScrollAreaTextIsGlyphLike guards against a regression where scroll-area
// text is rasterised as a solid block rather than glyph shapes. gg's CPU
// TextModeVector paints a filled block for each text run, so it cannot be used
// to work around the CPU clip-leak. This renders a line of text inside an
// offscreen ScrollArea and requires the ink to cover well under half of the
// text's bounding box, as glyph strokes do; a solid block would approach 1.0.
// The gutter is disabled so the scrollbar thumb does not stretch the box.
func TestScrollAreaTextIsGlyphLike(t *testing.T) {
	theme := tasteful.New()
	const w, h = 360, 30
	label := primitives.Text("the quick brown fox jumps over the lazy dog").
		FontSize(14).Color(theme.Colors.Text)
	sa := component.ScrollArea(theme, primitives.Box(label).Padding(8),
		component.ScrollAreaGutter(false))
	// A fixed-size container lays the area out so it gets non-zero bounds (and
	// therefore a non-empty clip) before it draws.
	container := primitives.Box(sa).Width(w).Height(h)
	r := offscreen.NewRenderer(w, h, offscreen.WithTheme(theme.AsTheme()))
	r.Render(container)
	img := r.Image()
	if img == nil {
		t.Fatal("nil image")
	}

	// Find the tight bounding box of the non-transparent ink.
	minX, minY, maxX, maxY, ink := 1<<30, 1<<30, -1, -1, 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				ink++
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < minX || maxY < minY {
		t.Fatal("no ink found in rendered label")
	}
	area := (maxX - minX + 1) * (maxY - minY + 1)
	fraction := float64(ink) / float64(area)
	t.Logf("label ink fraction of bounding box = %.3f (%d/%d)", fraction, ink, area)
	// Glyph strokes leave large gaps (well under half the box); a solid block
	// regression would approach 1.0.
	if fraction >= 0.5 {
		t.Fatalf("label ink fraction = %.3f, want glyph-like (< 0.5); text may be rendered as a solid block", fraction)
	}

	// Sanity-check the metric itself: a filled rectangle (what a solid-block
	// rasterisation produces) must be flagged by the same threshold.
	ref := primitives.Box().Width(300).Height(22).Background(theme.Colors.Text)
	r2 := offscreen.NewRenderer(w, h, offscreen.WithTheme(theme.AsTheme()))
	r2.Render(ref)
	if refImg := r2.Image(); refImg != nil {
		minX, minY, maxX, maxY, refInk := 1<<30, 1<<30, -1, -1, 0
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if _, _, _, a := refImg.At(x, y).RGBA(); a != 0 {
					refInk++
					if x < minX {
						minX = x
					}
					if y < minY {
						minY = y
					}
					if x > maxX {
						maxX = x
					}
					if y > maxY {
						maxY = y
					}
				}
			}
		}
		refFrac := float64(refInk) / float64((maxX-minX+1)*(maxY-minY+1))
		t.Logf("solid rect ink fraction = %.3f (discriminator sanity)", refFrac)
		if refFrac < 0.5 {
			t.Fatalf("solid rect ink fraction = %.3f, but the metric must flag a block (>= 0.5)", refFrac)
		}
	}
}
