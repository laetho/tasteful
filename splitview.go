package tasteful

import (
	"github.com/gogpu/ui/core/splitview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// SplitViewPainter renders the split view divider using the Tasteful design
// tokens. At rest the divider is a 1px hairline in the divider color centred in
// its hit area, so panels read as one surface; on hover the whole hit area
// tints and a grip appears, and while dragging it turns accent. If Theme is
// nil, SplitViewPainter falls back to the default Tasteful palette.
type SplitViewPainter struct {
	Theme *Theme
}

// resolveColors returns the DividerColorScheme derived from the painter's Theme.
func (p SplitViewPainter) resolveColors() splitview.DividerColorScheme {
	if p.Theme == nil {
		return defaultSplitViewColors
	}
	c := p.Theme.Colors
	return splitview.DividerColorScheme{
		Divider:      c.Divider,
		DividerHover: c.Text.WithAlpha(OpacitySelected),
		DividerDrag:  c.Accent.WithAlpha(splitViewDragAlpha),
		Handle:       c.Accent,
	}
}

// PaintDivider renders the hairline, and the tinted band and grip while the
// divider is hovered or dragged.
func (p SplitViewPainter) PaintDivider(canvas widget.Canvas, ps splitview.PaintState) {
	if ps.DividerRect.IsEmpty() {
		return
	}

	colors := ps.ColorScheme
	if colors == (splitview.DividerColorScheme{}) {
		colors = p.resolveColors()
	}

	if ps.Dragging || ps.Hovered {
		band := colors.DividerHover
		if ps.Dragging {
			band = colors.DividerDrag
		}
		canvas.DrawRect(ps.DividerRect, band)
		splitViewPaintHandle(canvas, ps.DividerRect, ps.Orientation, colors.Handle)
		return
	}
	canvas.DrawRect(splitViewHairline(ps.DividerRect, ps.Orientation), colors.Divider)
}

// splitViewHairline returns the 1px rule centred in the divider's hit area.
func splitViewHairline(divider geometry.Rect, orient splitview.Orientation) geometry.Rect {
	if orient == splitview.Horizontal {
		cx := (divider.Min.X + divider.Max.X) / 2
		return geometry.NewRect(cx-0.5, divider.Min.Y, 1, divider.Height())
	}
	cy := (divider.Min.Y + divider.Max.Y) / 2
	return geometry.NewRect(divider.Min.X, cy-0.5, divider.Width(), 1)
}

func splitViewPaintHandle(canvas widget.Canvas, divider geometry.Rect, orient splitview.Orientation, color widget.Color) {
	cx := (divider.Min.X + divider.Max.X) / 2
	cy := (divider.Min.Y + divider.Max.Y) / 2

	if orient == splitview.Horizontal {
		for i := -1; i <= 1; i++ {
			y := cy + float32(i)*splitViewHandleSpacing
			canvas.DrawCircle(geometry.Pt(cx, y), splitViewHandleR, color)
		}
	} else {
		for i := -1; i <= 1; i++ {
			x := cx + float32(i)*splitViewHandleSpacing
			canvas.DrawCircle(geometry.Pt(x, cy), splitViewHandleR, color)
		}
	}
}

// Tasteful splitview constants.
const (
	splitViewHandleR       float32 = 2 // grip dot radius (geometry, not a corner radius)
	splitViewHandleSpacing float32 = SpaceXSM
	splitViewDragAlpha     float32 = 0.35 // accent tint on the divider while dragging
)

// defaultSplitView colors (fallback when Theme is nil).
var defaultSplitViewColors = splitview.DividerColorScheme{
	Divider:      widget.RGBA(0, 0, 0, 0.12),
	DividerHover: widget.RGBA(0.106, 0.106, 0.122, 0.12),
	DividerDrag:  widget.Hex(0x6965DB).WithAlpha(splitViewDragAlpha),
	Handle:       widget.Hex(0x6965DB),
}

// Compile-time check.
var _ splitview.Painter = SplitViewPainter{}
