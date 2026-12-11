package tasteful

import (
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// DropdownPainter renders dropdowns using the Tasteful design tokens.
//
// The trigger uses a surface background with an input border and an accent
// focus border; the menu uses a surface background with an accent-tinted
// hover/selected state. If Theme is nil, DropdownPainter falls back to the
// default Tasteful palette.
type DropdownPainter struct {
	Theme *Theme
}

// resolveColors returns the DropdownColorScheme derived from the painter's Theme.
func (p DropdownPainter) resolveColors() dropdown.DropdownColorScheme {
	if p.Theme == nil {
		return defaultDropdownColors
	}
	c := p.Theme.Colors
	return dropdown.DropdownColorScheme{
		Background:      c.Surface,
		Border:          c.InputBorder,
		FocusBorder:     c.Accent,
		TextColor:       c.Text,
		PlaceholderText: c.TextSecondary,
		DisabledBg:      c.Text.WithAlpha(OpacitySubtle),
		DisabledFg:      c.Text.WithAlpha(OpacityDisabledFg),
		MenuBg:          c.Surface,
		MenuBorder:      c.Divider,
		ItemHover:       c.Accent.WithAlpha(OpacityHover),
		ItemSelected:    c.Accent.WithAlpha(OpacitySelected),
		ItemDisabled:    c.Text.WithAlpha(OpacityDisabledFg),
		ChevronColor:    c.TextSecondary,
		FocusRing:       c.Accent.WithAlpha(OpacityFocusRing),
	}
}

// PaintTrigger renders the closed dropdown trigger.
func (p DropdownPainter) PaintTrigger(canvas widget.Canvas, st *dropdown.TriggerPaintState) {
	if st.Bounds.IsEmpty() {
		return
	}
	colors := st.ColorScheme
	if colors == (dropdown.DropdownColorScheme{}) {
		colors = p.resolveColors()
	}

	bg := colors.Background
	if st.Disabled {
		bg = colors.DisabledBg
	}
	canvas.DrawRoundRect(st.Bounds, bg, radiiOf(p.Theme).M)

	borderColor := colors.Border
	borderWidth := dropdownBorderWidth
	if st.Focused {
		borderColor = colors.FocusBorder
		borderWidth = dropdownFocusBorderWidth
	}
	if st.Disabled {
		// Keep the trigger outline legible when disabled (DisabledFg fades to
		// near-invisible on dark surfaces): use the normal input border.
		borderColor = colors.Border
	}
	canvas.StrokeRoundRect(st.Bounds, borderColor, radiiOf(p.Theme).M, borderWidth)

	textColor := colors.TextColor
	if st.IsPlaceholder {
		textColor = colors.PlaceholderText
	}
	if st.Disabled {
		textColor = colors.DisabledFg
	}
	textBounds := geometry.Rect{
		Min: geometry.Pt(st.Bounds.Min.X+dropdownPaddingH, st.Bounds.Min.Y),
		Max: geometry.Pt(st.Bounds.Max.X-dropdownChevronWidth-dropdownPaddingH, st.Bounds.Max.Y),
	}
	canvas.DrawText(st.SelectedText, textBounds, p.Theme.FontSize(dropdownFontSize), textColor, false, widget.TextAlignLeft)

	chevronColor := colors.ChevronColor
	if st.Disabled {
		chevronColor = colors.DisabledFg
	}
	chevronX := st.Bounds.Max.X - dropdownChevronWidth - dropdownPaddingH/2
	chevronY := st.Bounds.Center().Y
	drawDropdownChevron(canvas, geometry.Pt(chevronX, chevronY), st.Open, chevronColor)
}

// PaintMenu renders the open dropdown menu.
func (p DropdownPainter) PaintMenu(canvas widget.Canvas, st *dropdown.MenuPaintState) {
	if st.Bounds.IsEmpty() {
		return
	}
	colors := st.ColorScheme
	if colors == (dropdown.DropdownColorScheme{}) {
		colors = p.resolveColors()
	}

	canvas.DrawRoundRect(st.Bounds, colors.MenuBg, radiiOf(p.Theme).M)
	canvas.StrokeRoundRect(st.Bounds, colors.MenuBorder, radiiOf(p.Theme).M, dropdownBorderWidth)

	canvas.PushClip(st.Bounds)
	defer canvas.PopClip()

	endIndex := st.ScrollOffset + st.VisibleCount
	if endIndex > len(st.Items) {
		endIndex = len(st.Items)
	}

	for i := st.ScrollOffset; i < endIndex; i++ {
		item := st.Items[i]
		row := i - st.ScrollOffset
		itemRect := geometry.Rect{
			Min: geometry.Pt(st.Bounds.Min.X, st.Bounds.Min.Y+float32(row)*st.ItemHeight),
			Max: geometry.Pt(st.Bounds.Max.X, st.Bounds.Min.Y+float32(row+1)*st.ItemHeight),
		}

		switch i {
		case st.HighlightedIndex:
			canvas.DrawRect(itemRect, colors.ItemHover)
		case st.SelectedIndex:
			canvas.DrawRect(itemRect, colors.ItemSelected)
		}

		textColor := colors.TextColor
		if item.Disabled {
			textColor = colors.ItemDisabled
		}
		textRect := geometry.Rect{
			Min: geometry.Pt(itemRect.Min.X+dropdownPaddingH, itemRect.Min.Y),
			Max: geometry.Pt(itemRect.Max.X-dropdownPaddingH, itemRect.Max.Y),
		}
		canvas.DrawText(item.DisplayText(), textRect, p.Theme.FontSize(dropdownFontSize), textColor, false, widget.TextAlignLeft)
	}
}

func drawDropdownChevron(canvas widget.Canvas, center geometry.Point, open bool, color widget.Color) {
	size := dropdownChevronSize
	if open {
		canvas.DrawLine(geometry.Pt(center.X-size, center.Y+size/2), geometry.Pt(center.X, center.Y-size/2), color, 1.5)
		canvas.DrawLine(geometry.Pt(center.X, center.Y-size/2), geometry.Pt(center.X+size, center.Y+size/2), color, 1.5)
	} else {
		canvas.DrawLine(geometry.Pt(center.X-size, center.Y-size/2), geometry.Pt(center.X, center.Y+size/2), color, 1.5)
		canvas.DrawLine(geometry.Pt(center.X, center.Y+size/2), geometry.Pt(center.X+size, center.Y-size/2), color, 1.5)
	}
}

// Tasteful dropdown constants.
const (
	dropdownBorderWidth      float32 = 1
	dropdownFocusBorderWidth float32 = 2
	dropdownPaddingH         float32 = SpaceM
	dropdownFontSize         float32 = SizeTitle
	dropdownChevronWidth     float32 = 24
	dropdownChevronSize      float32 = 5
)

// defaultDropdownColors holds the default Tasteful color scheme for dropdowns.
var defaultDropdownColors = dropdown.DropdownColorScheme{
	Background:      widget.Hex(0xFFFFFF),
	Border:          widget.RGBA(0, 0, 0, 0.18),
	FocusBorder:     widget.Hex(0x6965DB),
	TextColor:       widget.Hex(0x1B1B1F),
	PlaceholderText: widget.Hex(0x5C5C5C),
	DisabledBg:      widget.RGBA(0.106, 0.106, 0.122, 0.06),
	DisabledFg:      widget.RGBA(0.106, 0.106, 0.122, 0.38),
	MenuBg:          widget.Hex(0xFFFFFF),
	MenuBorder:      widget.RGBA(0, 0, 0, 0.12),
	ItemHover:       widget.Hex(0x6965DB).WithAlpha(OpacityHover),
	ItemSelected:    widget.Hex(0x6965DB).WithAlpha(OpacitySelected),
	ItemDisabled:    widget.RGBA(0.106, 0.106, 0.122, 0.38),
	ChevronColor:    widget.Hex(0x5C5C5C),
	FocusRing:       widget.Hex(0x6965DB).WithAlpha(OpacityFocusRing),
}

// Compile-time check.
var _ dropdown.Painter = DropdownPainter{}
