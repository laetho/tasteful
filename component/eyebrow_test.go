package component

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

func TestEyebrowGlyphPositionsMonotonic(t *testing.T) {
	positions, total := eyebrowGlyphs("SYNC STATE", tasteful.SizeEyebrow)
	if len(positions) == 0 {
		t.Fatal("no glyph positions returned")
	}
	// Positions must be strictly increasing (monotonic) with no overlaps or
	// backwards drift, which the old kerned-prefix positioning could produce.
	for i := 1; i < len(positions); i++ {
		if positions[i] <= positions[i-1] {
			t.Fatalf("glyph %d not monotonic: x[%d]=%v <= x[%d]=%v",
				i, i, positions[i], i-1, positions[i-1])
		}
	}
	if total <= positions[len(positions)-1] {
		t.Fatalf("total %v <= last glyph x %v", total, positions[len(positions)-1])
	}
}

func TestEyebrowGlyphSpacingConsistent(t *testing.T) {
	// "SYNC STATE" includes a space and pairs that kern (N-C, T-A), which
	// exposed the uneven tracking. After the fix the gap (advance minus glyph
	// width) must equal the tracking constant for every glyph.
	text := "SYNC STATE"
	size := tasteful.SizeEyebrow
	positions, _ := eyebrowGlyphs(text, size)

	var m widget.Canvas
	withEyebrowMetrics(func(c widget.Canvas) { m = c })
	runes := []rune(text)

	measureGlyph := func(r rune) float32 { return m.MeasureText(string(r), size, true) }

	const tol = 0.001
	for i := 0; i < len(runes)-1; i++ {
		w := measureGlyph(runes[i])
		advance := positions[i+1] - positions[i]
		// The inter-glyph gap must equal the tracking, with no kerning drift.
		if got, want := advance-w, tasteful.EyebrowTracking; got < want-tol || got > want+tol {
			t.Errorf("glyph %q: gap %v, want tracking %v", string(runes[i]), got, want)
		}
	}

}

func TestEyebrowTotalWidthMatchesDraw(t *testing.T) {
	text := "SYNC STATE"
	size := tasteful.SizeEyebrow

	// Layout width must match the sum of per-glyph advances + tracking.
	_, total := eyebrowGlyphs(text, size)
	w := Eyebrow(tasteful.New(), text, EyebrowSize(size))
	got := w.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(geometry.Infinity, 100)))

	if got.Width != total {
		t.Errorf("Layout width %v != glyph total %v", got.Width, total)
	}
}

func TestEyebrowNilThemeIsSafe(t *testing.T) {
	// Eyebrow must not panic with a nil theme (falls back to the default
	// palette).
	w := Eyebrow(nil, "Appearance")
	if w == nil {
		t.Fatal("Eyebrow(nil) returned nil")
	}
}
