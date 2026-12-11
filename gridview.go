package tasteful

import (
	"github.com/gogpu/ui/core/gridview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// GridViewPainter renders grid-specific visuals using the Tasteful design
// tokens. Selection uses an accent-tinted highlight and hover uses a subtle
// text tint. If Theme is nil, GridViewPainter falls back to the default
// Tasteful palette.
type GridViewPainter struct {
	Theme *Theme
}

// resolveColors returns the GridColorScheme derived from the painter's Theme.
func (p GridViewPainter) resolveColors() gridview.GridColorScheme {
	if p.Theme == nil {
		return defaultGridViewColors
	}
	c := p.Theme.Colors
	return gridview.GridColorScheme{
		SelectionColor: c.Accent.WithAlpha(OpacitySelected),
		HoverColor:     c.Text.WithAlpha(OpacityRowHover),
		FocusColor:     c.Accent.WithAlpha(OpacityFocusRing),
		EmptyTextColor: c.TextSecondary,
		CellBackground: c.Surface,
	}
}

// PaintCellBackground draws the background for a grid cell.
func (p GridViewPainter) PaintCellBackground(canvas widget.Canvas, cps gridview.CellPaintState) {
	if cps.Bounds.IsEmpty() {
		return
	}
	colors := cps.ColorScheme
	if colors == (gridview.GridColorScheme{}) {
		colors = p.resolveColors()
	}
	if cps.Hovered && !cps.Disabled {
		canvas.DrawRect(cps.Bounds, colors.HoverColor)
	}
}

// PaintSelection draws the selection highlight for a selected cell.
func (p GridViewPainter) PaintSelection(canvas widget.Canvas, cps gridview.CellPaintState) {
	if cps.Bounds.IsEmpty() || !cps.Selected {
		return
	}
	colors := cps.ColorScheme
	if colors == (gridview.GridColorScheme{}) {
		colors = p.resolveColors()
	}
	canvas.DrawRect(cps.Bounds, colors.SelectionColor)
	if cps.Focused && !cps.Disabled {
		canvas.StrokeRect(cps.Bounds, colors.FocusColor, FocusRingWidth)
	}
}

// PaintEmptyState draws a centered "No items" message.
func (p GridViewPainter) PaintEmptyState(canvas widget.Canvas, bounds geometry.Rect) {
	if bounds.IsEmpty() {
		return
	}
	canvas.DrawText(gridViewEmptyStateText, bounds, gridViewEmptyStateFontSize, p.emptyTextColor(), false, widget.TextAlignCenter)
}

func (p GridViewPainter) emptyTextColor() widget.Color {
	if p.Theme == nil {
		return defaultGridViewEmptyTextColor
	}
	return p.Theme.Colors.TextSecondary
}

// Tasteful gridview constants.
const (
	gridViewEmptyStateFontSize float32 = SizeTitle
	gridViewEmptyStateText             = "No items"
)

// defaultGridView colors (fallback when Theme is nil).
var (
	defaultGridViewColors = gridview.GridColorScheme{
		SelectionColor: widget.Hex(0x6965DB).WithAlpha(OpacitySelected),
		HoverColor:     widget.RGBA(0, 0, 0, 0.04),
		FocusColor:     widget.Hex(0x6965DB).WithAlpha(OpacityFocusRing),
		EmptyTextColor: widget.Hex(0x5C5C5C),
		CellBackground: widget.Hex(0xFFFFFF),
	}
	defaultGridViewEmptyTextColor = widget.Hex(0x5C5C5C)
)

// Compile-time check.
var _ gridview.Painter = GridViewPainter{}
