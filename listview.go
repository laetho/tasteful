package tasteful

import (
	"github.com/gogpu/ui/core/listview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// ListViewPainter renders list-specific visuals using the Tasteful design
// tokens. Selection uses an accent-tinted highlight, hover uses a subtle text
// tint, and dividers use the divider color. If Theme is nil, ListViewPainter
// falls back to the default Tasteful palette.
type ListViewPainter struct {
	Theme *Theme
}

// resolveColors returns the ListColorScheme derived from the painter's Theme.
func (p ListViewPainter) resolveColors() listview.ListColorScheme {
	if p.Theme == nil {
		return defaultListViewColors
	}
	c := p.Theme.Colors
	return listview.ListColorScheme{
		DividerColor:      c.Divider,
		SelectionColor:    c.Accent.WithAlpha(OpacitySelected),
		HoverColor:        c.Text.WithAlpha(OpacityRowHover),
		FocusColor:        c.Accent.WithAlpha(OpacityFocusRing),
		EmptyTextColor:    c.TextSecondary,
		ItemBackground:    c.Surface,
		ItemBackgroundAlt: c.SurfaceVariant,
	}
}

// PaintDivider draws a divider line between items.
func (p ListViewPainter) PaintDivider(canvas widget.Canvas, ds listview.DividerState) {
	if ds.Bounds.IsEmpty() {
		return
	}
	colors := ds.ColorScheme
	if colors == (listview.ListColorScheme{}) {
		colors = p.resolveColors()
	}
	canvas.DrawRect(ds.Bounds, colors.DividerColor)
}

// PaintEmptyState draws a centered "No items" message.
func (p ListViewPainter) PaintEmptyState(canvas widget.Canvas, bounds geometry.Rect) {
	if bounds.IsEmpty() {
		return
	}
	canvas.DrawText(listViewEmptyStateText, bounds, listViewEmptyStateFontSize, p.emptyTextColor(), false, widget.TextAlignCenter)
}

// PaintItemBackground draws the background for a list item.
func (p ListViewPainter) PaintItemBackground(canvas widget.Canvas, ips listview.ItemPaintState) {
	if ips.Bounds.IsEmpty() {
		return
	}
	colors := ips.ColorScheme
	if colors == (listview.ListColorScheme{}) {
		colors = p.resolveColors()
	}
	if ips.Hovered && !ips.Disabled {
		canvas.DrawRect(ips.Bounds, colors.HoverColor)
	}
}

// PaintSelection draws the selection highlight for a selected item.
func (p ListViewPainter) PaintSelection(canvas widget.Canvas, ips listview.ItemPaintState) {
	if ips.Bounds.IsEmpty() || !ips.Selected {
		return
	}
	colors := ips.ColorScheme
	if colors == (listview.ListColorScheme{}) {
		colors = p.resolveColors()
	}
	canvas.DrawRect(ips.Bounds, colors.SelectionColor)
	if ips.Focused && !ips.Disabled {
		canvas.StrokeRect(ips.Bounds, colors.FocusColor, FocusRingWidth)
	}
}

func (p ListViewPainter) emptyTextColor() widget.Color {
	if p.Theme == nil {
		return defaultListViewEmptyTextColor
	}
	return p.Theme.Colors.TextSecondary
}

// Tasteful listview constants.
const (
	listViewDividerHeight      float32 = 1
	listViewEmptyStateFontSize float32 = SizeTitle
	listViewEmptyStateText             = "No items"
)

// defaultListView colors (fallback when Theme is nil).
var (
	defaultListViewColors = listview.ListColorScheme{
		DividerColor:      widget.RGBA(0, 0, 0, 0.12),
		SelectionColor:    widget.Hex(0x6965DB).WithAlpha(OpacitySelected),
		HoverColor:        widget.RGBA(0, 0, 0, 0.04),
		FocusColor:        widget.Hex(0x6965DB).WithAlpha(OpacityFocusRing),
		EmptyTextColor:    widget.Hex(0x5C5C5C),
		ItemBackground:    widget.Hex(0xFFFFFF),
		ItemBackgroundAlt: widget.Hex(0xF5F5F7),
	}
	defaultListViewEmptyTextColor = widget.Hex(0x5C5C5C)
)

// Compile-time check.
var _ listview.Painter = ListViewPainter{}
