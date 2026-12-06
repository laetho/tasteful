package component_test

import (
	"image"
	"testing"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/component"
)

// regionPaints reports whether any pixel within the region (x0,y0)-(x1,y1) is
// non-transparent.
func regionPaints(img *image.RGBA, x0, y0, x1, y1 int) bool {
	if img == nil {
		return false
	}
	b := img.Bounds()
	for y := y0; y < y1 && y < b.Max.Y; y++ {
		for x := x0; x < x1 && x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				return true
			}
		}
	}
	return false
}

// TestRenderButtonIcon verifies a leading-icon button paints its glyph in the
// leading gutter (not just the label).
func TestRenderButtonIcon(t *testing.T) {
	theme := tasteful.New()
	data, ok := icon.DefaultRegistry().Get("check")
	if !ok {
		t.Skip("check icon not available in the default registry")
	}
	btn := component.ButtonIcon(theme, data, 16,
		button.TextOpt("Row label"),
		button.VariantOpt(button.TextOnly),
	)
	r := offscreen.NewRenderer(240, 60, offscreen.WithTheme(theme.AsTheme()))
	r.Render(primitives.HBox(primitives.Expanded(btn)))
	if isBlank(r.Image()) {
		t.Error("rendered icon button is blank")
	}
	// The leading gutter (left ~10..40px) must carry the icon's pixels.
	if !regionPaints(r.Image(), 10, 10, 40, 50) {
		t.Error("leading icon gutter appears empty")
	}
}

// TestRenderButtonIconDrawsGlyphWithNoLabel isolates the glyph: with an empty
// label and no fill, the only thing that can paint is the leading icon.
func TestRenderButtonIconDrawsGlyphWithNoLabel(t *testing.T) {
	theme := tasteful.New()
	data, ok := icon.DefaultRegistry().Get("check")
	if !ok {
		t.Skip("check icon not available in the default registry")
	}
	btn := component.ButtonIcon(theme, data, 16,
		button.TextOpt(""),
		button.VariantOpt(button.TextOnly),
	)
	r := offscreen.NewRenderer(240, 60, offscreen.WithTheme(theme.AsTheme()))
	r.Render(primitives.HBox(primitives.Expanded(btn)))
	if isBlank(r.Image()) {
		t.Error("icon-only button is blank — the glyph did not draw")
	}
}

// TestRenderButtonAlignedLeft verifies an explicitly left-aligned button paints
// content (regression guard for the content-align option).
func TestRenderButtonAlignedLeft(t *testing.T) {
	theme := tasteful.New()
	btn := component.ButtonAligned(theme, widget.TextAlignLeft,
		button.TextOpt("Aligned"),
		button.VariantOpt(button.TextOnly),
	)
	r := offscreen.NewRenderer(240, 60, offscreen.WithTheme(theme.AsTheme()))
	r.Render(primitives.HBox(primitives.Expanded(btn)))
	if isBlank(r.Image()) {
		t.Error("left-aligned button is blank")
	}
}
