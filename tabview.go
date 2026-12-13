package tasteful

import (
	"github.com/gogpu/ui/core/tabview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// TabViewPainter renders a tab bar using the Tasteful design tokens.
//
// The selected tab uses an accent indicator and accent text; unselected tabs
// use the secondary text color. If Theme is nil, TabViewPainter falls back to
// the default Tasteful palette.
type TabViewPainter struct {
	Theme *Theme
}

// resolveColors returns the TabColorScheme derived from the painter's Theme.
func (p TabViewPainter) resolveColors() tabview.TabColorScheme {
	if p.Theme == nil {
		return defaultTabViewColors
	}
	c := p.Theme.Colors
	return tabview.TabColorScheme{
		Background:      c.Surface,
		SelectedText:    c.Accent,
		UnselectedText:  c.TextSecondary,
		Indicator:       c.Accent,
		HoverBackground: c.Text.WithAlpha(OpacityRowHover),
		CloseButton:     c.TextSecondary,
		FocusRing:       c.Accent.WithAlpha(OpacityFocusRing),
	}
}

// PaintTabBar renders the tab bar.
//
// The selected tab is signalled by the accent underline and accent text only —
// it keeps the same (transparent) background as an unselected tab, so the tab
// bar reads with a single accent emphasis instead of a filled pill plus an
// underline.
func (p TabViewPainter) PaintTabBar(canvas widget.Canvas, ps tabview.PaintState) {
	if ps.Bounds.IsEmpty() {
		return
	}

	hasScheme := ps.ColorScheme != (tabview.TabColorScheme{})
	colors := ps.ColorScheme
	if !hasScheme {
		colors = p.resolveColors()
	}

	canvas.DrawRect(ps.Bounds, colors.Background)

	for i := range ps.Tabs {
		ts := &ps.Tabs[i]
		paintTastefulTab(canvas, ts, colors)
	}

	if ps.SelectedIdx >= 0 && ps.SelectedIdx < len(ps.Tabs) {
		selected := &ps.Tabs[ps.SelectedIdx]
		tabW := selected.Bounds.Width()
		indicatorBounds := geometry.NewRect(selected.Bounds.Min.X, selected.Bounds.Max.Y-tabViewIndicatorHeight, tabW, tabViewIndicatorHeight)
		if ps.Position == tabview.Bottom {
			indicatorBounds = geometry.NewRect(selected.Bounds.Min.X, selected.Bounds.Min.Y, tabW, tabViewIndicatorHeight)
		}
		canvas.DrawRect(indicatorBounds, colors.Indicator)
	}

	if ps.Focused {
		canvas.StrokeRect(ps.Bounds, colors.FocusRing, FocusRingWidth)
	}
}

func paintTastefulTab(canvas widget.Canvas, ts *tabview.TabState, colors tabview.TabColorScheme) {
	if ts.Bounds.IsEmpty() {
		return
	}

	if ts.Hovered && !ts.Disabled {
		canvas.DrawRect(ts.Bounds, colors.HoverBackground)
	}

	fg := colors.UnselectedText
	if ts.Selected {
		fg = colors.SelectedText
	}
	if ts.Disabled {
		fg = colors.UnselectedText.WithAlpha(OpacityDisabledFg)
	}

	textBounds := ts.Bounds
	if ts.Closeable {
		textBounds = geometry.NewRect(ts.Bounds.Min.X, ts.Bounds.Min.Y, ts.Bounds.Width()-tabViewCloseButtonSize-tabViewCloseButtonPadding, ts.Bounds.Height())
	}

	// The canvas DrawText does not clip horizontally, so a label too wide for the
	// (close-button-reserved) text bounds would run under the "×". Ellipsize it in
	// place so a narrow tab still reads cleanly and never collides with the close.
	label := elideTabLabel(canvas, ts.Label, textBounds.Width(), tabViewFontSize, ts.Selected)
	canvas.DrawText(label, textBounds, tabViewFontSize, fg, ts.Selected, widget.TextAlignCenter)

	if ts.Closeable && !ts.Disabled {
		cb := ts.CloseButtonBounds
		if !cb.IsEmpty() {
			centerX := (cb.Min.X + cb.Max.X) / 2
			centerY := (cb.Min.Y + cb.Max.Y) / 2
			halfSize := tabViewCloseButtonSize / 4
			canvas.DrawLine(geometry.Pt(centerX-halfSize, centerY-halfSize), geometry.Pt(centerX+halfSize, centerY+halfSize), colors.CloseButton, 1.5)
			canvas.DrawLine(geometry.Pt(centerX+halfSize, centerY-halfSize), geometry.Pt(centerX-halfSize, centerY+halfSize), colors.CloseButton, 1.5)
		}
	}
}

// elideTabLabel returns text, truncated with a trailing ellipsis if needed so it
// fits width at the given font size. The TabView painter calls it so a long tab
// label is narrowed to the tab's text bounds (the area left beside the close
// button) instead of overflowing under the "×".
func elideTabLabel(canvas widget.Canvas, text string, width float32, fontSize float32, bold bool) string {
	if text == "" || width <= 0 || canvas == nil {
		return text
	}
	if canvas.MeasureText(text, fontSize, bold) <= width {
		return text
	}
	const ellipsis = "…"
	runes := []rune(text)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if canvas.MeasureText(string(runes[:mid])+ellipsis, fontSize, bold) <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:lo]) + ellipsis
}

// Tasteful tabview constants.
const (
	tabViewFontSize           float32 = SizeTitle
	tabViewIndicatorHeight    float32 = 2
	tabViewCloseButtonSize    float32 = 16
	tabViewCloseButtonPadding float32 = SpaceXS
)

// defaultTabView colors (fallback when Theme is nil).
var defaultTabViewColors = tabview.TabColorScheme{
	Background:      widget.Hex(0xFFFFFF),
	SelectedText:    widget.Hex(0x6965DB),
	UnselectedText:  widget.Hex(0x5C5C5C),
	Indicator:       widget.Hex(0x6965DB),
	HoverBackground: widget.RGBA(0, 0, 0, 0.04),
	CloseButton:     widget.Hex(0x5C5C5C),
	FocusRing:       widget.Hex(0x6965DB).WithAlpha(OpacityFocusRing),
}

// Compile-time check.
var _ tabview.Painter = TabViewPainter{}
