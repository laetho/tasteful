package tasteful

import (
	"github.com/gogpu/ui/core/menu"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// MenuPainter renders menus and menu bars using the Tasteful design tokens.
//
// The menu bar uses the surface color with an accent-tinted active item; the
// popup menu uses a surface background with a subtle border and accent-tinted
// hover. If Theme is nil, MenuPainter falls back to the default Tasteful
// palette.
type MenuPainter struct {
	Theme *Theme
}

// resolveColors returns the MenuColorScheme derived from the painter's Theme.
func (p MenuPainter) resolveColors() menu.MenuColorScheme {
	if p.Theme == nil {
		return defaultMenuColors
	}
	c := p.Theme.Colors
	return menu.MenuColorScheme{
		BarBackground:    c.Surface,
		BarText:          c.Text,
		BarHover:         c.Text.WithAlpha(OpacityRowHover),
		BarActiveText:    c.Accent,
		MenuBackground:   c.Surface,
		MenuBorder:       c.Divider,
		ItemText:         c.Text,
		ItemHover:        c.Accent.WithAlpha(OpacityHover),
		ItemDisabledText: c.Text.WithAlpha(OpacityDisabledFg),
		ShortcutText:     c.TextSecondary,
		SeparatorColor:   c.Divider,
		SubMenuArrow:     c.TextSecondary,
	}
}

// PaintMenuBar renders the horizontal menu bar.
func (p MenuPainter) PaintMenuBar(canvas widget.Canvas, st *menu.MenuBarPaintState) {
	if st.Bounds.IsEmpty() {
		return
	}
	colors := st.ColorScheme
	if colors == (menu.MenuColorScheme{}) {
		colors = p.resolveColors()
	}

	canvas.DrawRect(st.Bounds, colors.BarBackground)

	borderRect := geometry.Rect{
		Min: geometry.Pt(st.Bounds.Min.X, st.Bounds.Max.Y-1),
		Max: st.Bounds.Max,
	}
	canvas.DrawRect(borderRect, colors.SeparatorColor)

	for i, m := range st.Menus {
		if i >= len(st.MenuRects) {
			break
		}
		r := st.MenuRects[i]

		switch i {
		case st.OpenIndex:
			canvas.DrawRect(r, colors.ItemHover)
		case st.HoveredIndex:
			canvas.DrawRect(r, colors.BarHover)
		}

		textColor := colors.BarText
		if i == st.OpenIndex {
			textColor = colors.BarActiveText
		}
		textBounds := geometry.Rect{
			Min: geometry.Pt(r.Min.X+menuBarPaddingH, r.Min.Y),
			Max: geometry.Pt(r.Max.X-menuBarPaddingH, r.Max.Y),
		}
		canvas.DrawText(m.Label, textBounds, p.Theme.FontSize(menuFontSize), textColor, false, widget.TextAlignCenter)
	}
}

// PaintMenu renders a popup menu panel.
func (p MenuPainter) PaintMenu(canvas widget.Canvas, st *menu.MenuPaintState) {
	if st.Bounds.IsEmpty() {
		return
	}
	colors := st.ColorScheme
	if colors == (menu.MenuColorScheme{}) {
		colors = p.resolveColors()
	}

	shadowRect := geometry.Rect{
		Min: geometry.Pt(st.Bounds.Min.X+ElevationOverlay.OffsetX, st.Bounds.Min.Y+ElevationOverlay.OffsetY),
		Max: geometry.Pt(st.Bounds.Max.X+ElevationOverlay.OffsetX, st.Bounds.Max.Y+ElevationOverlay.OffsetY),
	}
	canvas.DrawRoundRect(shadowRect, colors.ItemDisabledText.WithAlpha(OpacityDivider), radiiOf(p.Theme).M)
	canvas.DrawRoundRect(st.Bounds, colors.MenuBackground, radiiOf(p.Theme).M)
	canvas.StrokeRoundRect(st.Bounds, colors.MenuBorder, radiiOf(p.Theme).M, menuBorderWidth)

	canvas.PushClip(st.Bounds)
	defer canvas.PopClip()

	y := st.Bounds.Min.Y + menuMenuPaddingV
	for i, item := range st.Items {
		if item.IsSeparator() {
			menuPaintSeparator(canvas, st.Bounds.Min.X, y, st.Bounds.Width(), st.SeparatorHeight, colors.SeparatorColor)
			y += st.SeparatorHeight
			continue
		}

		itemRect := geometry.Rect{
			Min: geometry.Pt(st.Bounds.Min.X, y),
			Max: geometry.Pt(st.Bounds.Max.X, y+st.ItemHeight),
		}

		if i == st.HighlightedIndex && !item.Disabled {
			canvas.DrawRect(itemRect, colors.ItemHover)
		}

		textColor := colors.ItemText
		if item.Disabled {
			textColor = colors.ItemDisabledText
		}
		labelRect := geometry.Rect{
			Min: geometry.Pt(itemRect.Min.X+menuItemPaddingH, itemRect.Min.Y),
			Max: geometry.Pt(itemRect.Max.X-menuShortcutAreaWidth-menuItemPaddingH, itemRect.Max.Y),
		}
		canvas.DrawText(item.Label, labelRect, p.Theme.FontSize(menuFontSize), textColor, false, widget.TextAlignLeft)

		rightRect := geometry.Rect{
			Min: geometry.Pt(itemRect.Max.X-menuShortcutAreaWidth, itemRect.Min.Y),
			Max: geometry.Pt(itemRect.Max.X-menuItemPaddingH, itemRect.Max.Y),
		}
		if item.HasChildren() {
			arrowColor := colors.SubMenuArrow
			if item.Disabled {
				arrowColor = colors.ItemDisabledText
			}
			canvas.DrawText(">", rightRect, p.Theme.FontSize(menuFontSize), arrowColor, false, widget.TextAlignRight)
		} else if item.Shortcut != "" {
			shortcutColor := colors.ShortcutText
			if item.Disabled {
				shortcutColor = colors.ItemDisabledText
			}
			canvas.DrawText(item.Shortcut, rightRect, menuShortcutFontSize, shortcutColor, false, widget.TextAlignRight)
		}

		y += st.ItemHeight
	}
}

func menuPaintSeparator(canvas widget.Canvas, x, y, width, height float32, color widget.Color) {
	lineY := y + height/2
	canvas.DrawLine(geometry.Pt(x+menuSepPaddingH, lineY), geometry.Pt(x+width-menuSepPaddingH, lineY), color, menuSepWidth)
}

// Tasteful menu constants.
const (
	menuBarHeight         float32 = 32
	menuBarPaddingH       float32 = SpaceSM
	menuBorderWidth       float32 = 1
	menuFontSize          float32 = SizeTitle
	menuShortcutFontSize  float32 = SizeSecondary
	menuItemPaddingH      float32 = SpaceM
	menuMenuPaddingV      float32 = SpaceXS
	menuShortcutAreaWidth float32 = 80
	menuSepPaddingH       float32 = SpaceSM
	menuSepWidth          float32 = 1
)

// defaultMenuColors holds the default Tasteful color scheme for menus.
var defaultMenuColors = menu.MenuColorScheme{
	BarBackground:    widget.Hex(0xFFFFFF),
	BarText:          widget.Hex(0x1B1B1F),
	BarHover:         widget.RGBA(0, 0, 0, 0.04),
	BarActiveText:    widget.Hex(0x6965DB),
	MenuBackground:   widget.Hex(0xFFFFFF),
	MenuBorder:       widget.RGBA(0, 0, 0, 0.12),
	ItemText:         widget.Hex(0x1B1B1F),
	ItemHover:        widget.Hex(0x6965DB).WithAlpha(OpacityHover),
	ItemDisabledText: widget.RGBA(0.106, 0.106, 0.122, 0.38),
	ShortcutText:     widget.Hex(0x5C5C5C),
	SeparatorColor:   widget.RGBA(0, 0, 0, 0.12),
	SubMenuArrow:     widget.Hex(0x5C5C5C),
}

// Compile-time check.
var _ menu.Painter = MenuPainter{}
