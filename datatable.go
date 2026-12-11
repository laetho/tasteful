package tasteful

import (
	"github.com/gogpu/ui/core/datatable"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// DataTablePainter renders table-specific visuals using the Tasteful design
// tokens. The header uses a surface-variant background, rows use zebra
// striping, and selection uses an accent-tinted highlight. If Theme is nil,
// DataTablePainter falls back to the default Tasteful palette.
type DataTablePainter struct {
	Theme *Theme
}

// resolveColors returns the TableColorScheme derived from the painter's Theme.
func (p DataTablePainter) resolveColors() datatable.TableColorScheme {
	if p.Theme == nil {
		return defaultDataTableColors
	}
	c := p.Theme.Colors
	return datatable.TableColorScheme{
		HeaderBackground: c.SurfaceVariant,
		HeaderText:       c.Text,
		RowBackground:    c.Surface,
		RowAlternate:     c.SurfaceVariant.WithAlpha(dataTableRowAlternateAlpha),
		SelectionColor:   c.Accent.WithAlpha(OpacitySelected),
		HoverColor:       c.Text.WithAlpha(OpacityRowHover),
		FocusColor:       c.Accent.WithAlpha(OpacityFocusRing),
		CellText:         c.Text,
		Divider:          c.Divider,
		EmptyText:        c.TextSecondary,
	}
}

// PaintHeader draws the header background.
func (p DataTablePainter) PaintHeader(canvas widget.Canvas, bounds geometry.Rect, hps datatable.HeaderPaintState) {
	if bounds.IsEmpty() {
		return
	}
	colors := hps.ColorScheme
	if colors == (datatable.TableColorScheme{}) {
		colors = p.resolveColors()
	}
	canvas.DrawRect(bounds, colors.HeaderBackground)
}

// PaintHeaderCell draws a column header with title and sort indicator.
func (p DataTablePainter) PaintHeaderCell(canvas widget.Canvas, bounds geometry.Rect, hcs datatable.HeaderCellPaintState) {
	if bounds.IsEmpty() {
		return
	}
	colors := hcs.ColorScheme
	if colors == (datatable.TableColorScheme{}) {
		colors = p.resolveColors()
	}

	textColor := colors.HeaderText
	if hcs.Hovered && hcs.Sortable && !hcs.Disabled {
		canvas.DrawRect(bounds, colors.HoverColor)
	}

	displayText := hcs.Title
	if indicator := hcs.SortDir.Indicator(); indicator != "" {
		displayText = hcs.Title + " " + indicator
	}

	textBounds := geometry.NewRect(bounds.Min.X+dataTableCellPaddingH, bounds.Min.Y, bounds.Width()-dataTableCellPaddingH*2, bounds.Height())
	canvas.DrawText(displayText, textBounds, dataTableHeaderFontSize, textColor, true, hcs.Align)
}

// PaintRow draws the row background with zebra striping and selection/hover highlights.
func (p DataTablePainter) PaintRow(canvas widget.Canvas, rps datatable.RowPaintState) {
	if rps.Bounds.IsEmpty() {
		return
	}
	colors := rps.ColorScheme
	if colors == (datatable.TableColorScheme{}) {
		colors = p.resolveColors()
	}

	if rps.RowIndex%2 == 1 {
		canvas.DrawRect(rps.Bounds, colors.RowAlternate)
	}
	if rps.Selected {
		canvas.DrawRect(rps.Bounds, colors.SelectionColor)
	}
	if rps.Hovered && !rps.Selected && !rps.Disabled {
		canvas.DrawRect(rps.Bounds, colors.HoverColor)
	}
	if rps.Focused && !rps.Disabled {
		canvas.StrokeRect(rps.Bounds, colors.FocusColor, FocusRingWidth)
	}
}

// PaintCell draws a single data cell with text.
func (p DataTablePainter) PaintCell(canvas widget.Canvas, cps datatable.CellPaintState) {
	if cps.Bounds.IsEmpty() {
		return
	}
	colors := cps.ColorScheme
	if colors == (datatable.TableColorScheme{}) {
		colors = p.resolveColors()
	}

	textBounds := geometry.NewRect(cps.Bounds.Min.X+dataTableCellPaddingH, cps.Bounds.Min.Y, cps.Bounds.Width()-dataTableCellPaddingH*2, cps.Bounds.Height())
	canvas.DrawText(cps.Value, textBounds, dataTableCellFontSize, colors.CellText, false, cps.Align)
}

// PaintEmptyState draws a centered "No data" message.
func (p DataTablePainter) PaintEmptyState(canvas widget.Canvas, bounds geometry.Rect) {
	if bounds.IsEmpty() {
		return
	}
	colors := p.resolveColors()
	canvas.DrawText(dataTableEmptyStateText, bounds, dataTableEmptyStateFontSize, colors.EmptyText, false, widget.TextAlignCenter)
}

// Tasteful datatable constants.
const (
	dataTableCellPaddingH       float32 = SpaceS
	dataTableRowAlternateAlpha  float32 = 0.50 // zebra row-stripe tint
	dataTableHeaderFontSize     float32 = SizeBody
	dataTableCellFontSize       float32 = SizeBody
	dataTableEmptyStateFontSize float32 = SizeTitle
	dataTableEmptyStateText             = "No data"
)

// defaultDataTable colors (fallback when Theme is nil).
var defaultDataTableColors = datatable.TableColorScheme{
	HeaderBackground: widget.Hex(0xF5F5F7),
	HeaderText:       widget.Hex(0x1B1B1F),
	RowBackground:    widget.Hex(0xFFFFFF),
	RowAlternate:     widget.RGBA(0.106, 0.106, 0.122, 0.02),
	SelectionColor:   widget.Hex(0x6965DB).WithAlpha(OpacitySelected),
	HoverColor:       widget.RGBA(0, 0, 0, 0.04),
	FocusColor:       widget.Hex(0x6965DB).WithAlpha(OpacityFocusRing),
	CellText:         widget.Hex(0x1B1B1F),
	Divider:          widget.RGBA(0, 0, 0, 0.12),
	EmptyText:        widget.Hex(0x5C5C5C),
}

// Compile-time check.
var _ datatable.Painter = DataTablePainter{}
