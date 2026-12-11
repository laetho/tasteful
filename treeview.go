package tasteful

import (
	"github.com/gogpu/ui/core/treeview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// TreeViewPainter renders tree-specific visuals using the Tasteful design
// tokens. Selection uses an accent-tinted highlight, connector lines use the
// divider color, and expand icons use the accent color. If Theme is nil,
// TreeViewPainter falls back to the default Tasteful palette.
type TreeViewPainter struct {
	Theme *Theme
}

// resolveColors returns the TreeColorScheme derived from the painter's Theme.
func (p TreeViewPainter) resolveColors() treeview.TreeColorScheme {
	if p.Theme == nil {
		return defaultTreeViewColors
	}
	c := p.Theme.Colors
	return treeview.TreeColorScheme{
		SelectionColor: c.Accent.WithAlpha(OpacitySelected),
		HoverColor:     c.Text.WithAlpha(OpacityRowHover),
		FocusColor:     c.Accent.WithAlpha(OpacityFocusRing),
		LabelColor:     c.Text,
		LineColor:      c.Divider,
		IconColor:      c.Accent,
		EmptyTextColor: c.TextSecondary,
	}
}

// PaintRowBackground draws the hover highlight for a tree row.
func (p TreeViewPainter) PaintRowBackground(canvas widget.Canvas, s treeview.RowPaintState) {
	if s.Bounds.IsEmpty() {
		return
	}
	if s.Hovered && !s.Disabled {
		color := p.resolveColors().HoverColor
		if s.ColorScheme != (treeview.TreeColorScheme{}) {
			color = s.ColorScheme.HoverColor
		}
		canvas.DrawRect(s.Bounds, color)
	}
}

// PaintSelection draws the selection highlight for a selected row.
func (p TreeViewPainter) PaintSelection(canvas widget.Canvas, s treeview.RowPaintState) {
	if s.Bounds.IsEmpty() || !s.Selected {
		return
	}
	color := p.resolveColors().SelectionColor
	if s.ColorScheme != (treeview.TreeColorScheme{}) {
		color = s.ColorScheme.SelectionColor
	}
	canvas.DrawRect(s.Bounds, color)

	if s.Focused && !s.Disabled {
		focusColor := p.resolveColors().FocusColor
		if s.ColorScheme != (treeview.TreeColorScheme{}) {
			focusColor = s.ColorScheme.FocusColor
		}
		canvas.StrokeRect(s.Bounds, focusColor, FocusRingWidth)
	}
}

// PaintExpandIcon draws the expand/collapse indicator.
func (p TreeViewPainter) PaintExpandIcon(canvas widget.Canvas, s treeview.ExpandIconState) {
	if s.Bounds.IsEmpty() {
		return
	}
	color := p.resolveColors().IconColor
	if s.ColorScheme != (treeview.TreeColorScheme{}) {
		color = s.ColorScheme.IconColor
	}

	cx := s.Bounds.Min.X + s.Bounds.Width()/2
	cy := s.Bounds.Min.Y + s.Bounds.Height()/2

	if s.Expanded {
		canvas.DrawLine(geometry.Pt(cx-treeViewIconHalfSize, cy-treeViewIconQuarterSize), geometry.Pt(cx, cy+treeViewIconQuarterSize), color, treeViewIconStrokeWidth)
		canvas.DrawLine(geometry.Pt(cx, cy+treeViewIconQuarterSize), geometry.Pt(cx+treeViewIconHalfSize, cy-treeViewIconQuarterSize), color, treeViewIconStrokeWidth)
	} else {
		canvas.DrawLine(geometry.Pt(cx-treeViewIconQuarterSize, cy-treeViewIconHalfSize), geometry.Pt(cx+treeViewIconQuarterSize, cy), color, treeViewIconStrokeWidth)
		canvas.DrawLine(geometry.Pt(cx+treeViewIconQuarterSize, cy), geometry.Pt(cx-treeViewIconQuarterSize, cy+treeViewIconHalfSize), color, treeViewIconStrokeWidth)
	}
}

// PaintConnectorLines draws the tree connector lines.
func (p TreeViewPainter) PaintConnectorLines(canvas widget.Canvas, s treeview.ConnectorState) {
	if s.RowBounds.IsEmpty() || s.Depth == 0 {
		return
	}
	color := p.resolveColors().LineColor
	if s.ColorScheme != (treeview.TreeColorScheme{}) {
		color = s.ColorScheme.LineColor
	}

	midY := s.RowBounds.Min.Y + s.RowBounds.Height()/2

	for i := 0; i < len(s.ParentHasMore); i++ {
		if !s.ParentHasMore[i] {
			continue
		}
		depth := i + 1
		x := s.RowBounds.Min.X + float32(depth)*s.IndentWidth + s.IndentWidth/2
		canvas.DrawLine(geometry.Pt(x, s.RowBounds.Min.Y), geometry.Pt(x, s.RowBounds.Min.Y+s.RowBounds.Height()), color, treeViewConnectorLineWidth)
	}

	x := s.RowBounds.Min.X + float32(s.Depth)*s.IndentWidth + s.IndentWidth/2
	hEnd := s.RowBounds.Min.X + float32(s.Depth+1)*s.IndentWidth

	vEnd := midY
	if !s.IsLastChild {
		vEnd = s.RowBounds.Min.Y + s.RowBounds.Height()
	}
	canvas.DrawLine(geometry.Pt(x, s.RowBounds.Min.Y), geometry.Pt(x, vEnd), color, treeViewConnectorLineWidth)
	canvas.DrawLine(geometry.Pt(x, midY), geometry.Pt(hEnd, midY), color, treeViewConnectorLineWidth)
}

// PaintLabel draws the node label text.
func (p TreeViewPainter) PaintLabel(canvas widget.Canvas, s treeview.LabelState) {
	if s.Bounds.IsEmpty() || s.Text == "" {
		return
	}
	color := p.resolveColors().LabelColor
	if s.ColorScheme != (treeview.TreeColorScheme{}) {
		color = s.ColorScheme.LabelColor
	}
	if s.Disabled {
		color = p.resolveColors().LabelColor.WithAlpha(OpacityDisabledFg)
	}
	canvas.DrawText(s.Text, s.Bounds, treeViewLabelFontSize, color, false, widget.TextAlignLeft)
}

// PaintEmptyState draws a centered "No items" message.
func (p TreeViewPainter) PaintEmptyState(canvas widget.Canvas, bounds geometry.Rect) {
	if bounds.IsEmpty() {
		return
	}
	color := p.resolveColors().EmptyTextColor
	canvas.DrawText(treeViewEmptyStateText, bounds, treeViewEmptyStateFontSize, color, false, widget.TextAlignCenter)
}

// Tasteful treeview constants.
const (
	treeViewIconHalfSize       float32 = 4
	treeViewIconQuarterSize    float32 = 3
	treeViewIconStrokeWidth    float32 = 1.5
	treeViewConnectorLineWidth float32 = 1
	treeViewLabelFontSize      float32 = SizeTitle
	treeViewEmptyStateFontSize float32 = SizeTitle
	treeViewEmptyStateText             = "No items"
)

// defaultTreeView colors (fallback when Theme is nil).
var defaultTreeViewColors = treeview.TreeColorScheme{
	SelectionColor: widget.Hex(0x6965DB).WithAlpha(OpacitySelected),
	HoverColor:     widget.RGBA(0, 0, 0, 0.04),
	FocusColor:     widget.Hex(0x6965DB).WithAlpha(OpacityFocusRing),
	LabelColor:     widget.Hex(0x1B1B1F),
	LineColor:      widget.RGBA(0, 0, 0, 0.12),
	IconColor:      widget.Hex(0x6965DB),
	EmptyTextColor: widget.Hex(0x5C5C5C),
}

// Compile-time check.
var _ treeview.Painter = TreeViewPainter{}
