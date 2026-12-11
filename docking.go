package tasteful

import (
	"github.com/gogpu/ui/core/docking"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// DockingPainter renders the docking system using the Tasteful design tokens.
//
// Zone tab bars use a surface background with an accent-tinted active tab and
// indicator; zone borders use the divider color. If Theme is nil,
// DockingPainter falls back to the default Tasteful palette.
type DockingPainter struct {
	Theme *Theme
}

// resolveColors returns the ZoneColorScheme derived from the painter's Theme.
func (p DockingPainter) resolveColors() docking.ZoneColorScheme {
	if p.Theme == nil {
		return defaultDockingColors
	}
	c := p.Theme.Colors
	return docking.ZoneColorScheme{
		TabBarBackground:    c.Surface,
		ActiveTabText:       c.Accent,
		InactiveTabText:     c.TextSecondary,
		ActiveTabBackground: c.Accent,
		HoverBackground:     c.Text.WithAlpha(OpacityRowHover),
		Border:              c.Divider,
		CloseButton:         c.TextSecondary,
	}
}

// PaintZoneTabs renders the tab header bar for a zone group.
func (p DockingPainter) PaintZoneTabs(canvas widget.Canvas, ps docking.ZoneTabsPaintState) {
	if ps.TabBarBounds.IsEmpty() {
		return
	}
	colors := ps.ColorScheme
	if colors == (docking.ZoneColorScheme{}) {
		colors = p.resolveColors()
	}

	canvas.DrawRect(ps.TabBarBounds, colors.TabBarBackground)

	for i := range ps.Tabs {
		ts := &ps.Tabs[i]
		paintDockingZoneTab(canvas, ts, colors)
	}

	if ps.ActiveIdx >= 0 && ps.ActiveIdx < len(ps.Tabs) {
		active := &ps.Tabs[ps.ActiveIdx]
		indicatorBounds := geometry.NewRect(active.Bounds.Min.X, active.Bounds.Max.Y-dockingIndicatorHeight, active.Bounds.Width(), dockingIndicatorHeight)
		canvas.DrawRect(indicatorBounds, colors.ActiveTabBackground)
	}
}

// PaintZoneBorder renders a 1px border between a zone and the center.
func (p DockingPainter) PaintZoneBorder(canvas widget.Canvas, borderRect geometry.Rect, _ docking.Zone) {
	if borderRect.IsEmpty() {
		return
	}
	colors := p.resolveColors()
	canvas.DrawRect(borderRect, colors.Border)
}

func paintDockingZoneTab(canvas widget.Canvas, ts *docking.ZoneTabState, colors docking.ZoneColorScheme) {
	if ts.Bounds.IsEmpty() {
		return
	}

	if ts.Hovered {
		canvas.DrawRect(ts.Bounds, colors.HoverBackground)
	}

	fg := colors.InactiveTabText
	if ts.Active {
		fg = colors.ActiveTabText
	}

	textBounds := ts.Bounds
	if ts.Closeable {
		textBounds = geometry.NewRect(ts.Bounds.Min.X, ts.Bounds.Min.Y, ts.Bounds.Width()-dockingCloseButtonSize-dockingCloseButtonPadding, ts.Bounds.Height())
	}

	canvas.DrawText(ts.Title, textBounds, dockingTabFontSize, fg, ts.Active, widget.TextAlignCenter)

	if ts.Closeable {
		cb := ts.CloseButtonBounds
		if !cb.IsEmpty() {
			centerX := (cb.Min.X + cb.Max.X) / 2
			centerY := (cb.Min.Y + cb.Max.Y) / 2
			halfSize := dockingCloseButtonSize / 4
			canvas.DrawLine(geometry.Pt(centerX-halfSize, centerY-halfSize), geometry.Pt(centerX+halfSize, centerY+halfSize), colors.CloseButton, 1.5)
			canvas.DrawLine(geometry.Pt(centerX+halfSize, centerY-halfSize), geometry.Pt(centerX-halfSize, centerY+halfSize), colors.CloseButton, 1.5)
		}
	}
}

// Tasteful docking constants.
const (
	dockingTabBarHeight       float32 = 32
	dockingTabFontSize        float32 = SizeSecondary
	dockingTabMinWidth        float32 = 80
	dockingTabMaxWidth        float32 = 200
	dockingTabPaddingX        float32 = SpaceSM
	dockingCloseButtonSize    float32 = 14
	dockingCloseButtonPadding float32 = SpaceXSM
	dockingIndicatorHeight    float32 = 2
	dockingBorderWidth        float32 = 1
)

// defaultDocking colors (fallback when Theme is nil).
var defaultDockingColors = docking.ZoneColorScheme{
	TabBarBackground:    widget.Hex(0xFFFFFF),
	ActiveTabText:       widget.Hex(0x6965DB),
	InactiveTabText:     widget.Hex(0x5C5C5C),
	ActiveTabBackground: widget.Hex(0x6965DB),
	HoverBackground:     widget.RGBA(0, 0, 0, 0.04),
	Border:              widget.RGBA(0, 0, 0, 0.12),
	CloseButton:         widget.Hex(0x5C5C5C),
}

// Compile-time check.
var _ docking.Painter = DockingPainter{}
