package tasteful

import (
	"github.com/gogpu/ui/core/splitview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// SplitViewPainter renders the split view divider using the Tasteful design
// tokens. The divider uses the divider color and deepens on hover/drag, with
// an accent handle indicator. If Theme is nil, SplitViewPainter falls back to
// the default Tasteful palette.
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
		DividerHover: c.Text.WithAlpha(0.30),
		DividerDrag:  c.Accent,
		Handle:       c.Accent,
	}
}

// PaintDivider renders the divider with a center handle.
func (p SplitViewPainter) PaintDivider(canvas widget.Canvas, ps splitview.PaintState) {
	if ps.DividerRect.IsEmpty() {
		return
	}

	colors := ps.ColorScheme
	if colors == (splitview.DividerColorScheme{}) {
		colors = p.resolveColors()
	}

	bgColor := colors.Divider
	if ps.Dragging {
		bgColor = colors.DividerDrag
	} else if ps.Hovered {
		bgColor = colors.DividerHover
	}
	canvas.DrawRect(ps.DividerRect, bgColor)

	splitViewPaintHandle(canvas, ps.DividerRect, ps.Orientation, colors.Handle)
}

func splitViewPaintHandle(canvas widget.Canvas, divider geometry.Rect, orient splitview.Orientation, color widget.Color) {
	cx := (divider.Min.X + divider.Max.X) / 2
	cy := (divider.Min.Y + divider.Max.Y) / 2

	if orient == splitview.Horizontal {
		for i := -1; i <= 1; i++ {
			y := cy + float32(i)*splitViewHandleSpacing
			canvas.DrawCircle(geometry.Pt(cx, y), splitViewHandleRadius, color)
		}
	} else {
		for i := -1; i <= 1; i++ {
			x := cx + float32(i)*splitViewHandleSpacing
			canvas.DrawCircle(geometry.Pt(x, cy), splitViewHandleRadius, color)
		}
	}
}

// Tasteful splitview constants.
const (
	splitViewHandleRadius  float32 = 2
	splitViewHandleSpacing float32 = 6
)

// defaultSplitView colors (fallback when Theme is nil).
var defaultSplitViewColors = splitview.DividerColorScheme{
	Divider:      widget.RGBA(0, 0, 0, 0.12),
	DividerHover: widget.RGBA(0.106, 0.106, 0.122, 0.30),
	DividerDrag:  widget.Hex(0x6965DB),
	Handle:       widget.Hex(0x6965DB),
}

// Compile-time check.
var _ splitview.Painter = SplitViewPainter{}
