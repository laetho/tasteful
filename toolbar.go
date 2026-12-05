package tasteful

import (
	"github.com/gogpu/ui/core/toolbar"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/widget"
)

// ToolbarPainter renders toolbars using the Tasteful design tokens.
//
// The toolbar background uses the surface color; button items use a subtle
// hover layer and an accent icon color. If Theme is nil, ToolbarPainter
// falls back to the default Tasteful palette.
type ToolbarPainter struct {
	Theme *Theme
}

// PaintToolbar renders the toolbar background.
func (p ToolbarPainter) PaintToolbar(canvas widget.Canvas, state toolbar.PaintToolbarState) {
	if state.Bounds.IsEmpty() {
		return
	}
	canvas.DrawRect(state.Bounds, p.toolbarBg())
}

// PaintButtonItem renders a button item within the toolbar.
func (p ToolbarPainter) PaintButtonItem(canvas widget.Canvas, state toolbar.PaintButtonState) {
	if state.Bounds.IsEmpty() {
		return
	}

	if !state.Disabled {
		bg := widget.ColorTransparent
		if state.Pressed {
			bg = p.iconColor().WithAlpha(0.16)
		} else if state.Hovered {
			bg = p.iconColor().WithAlpha(0.08)
		}
		if !bg.IsTransparent() {
			canvas.DrawRoundRect(state.Bounds, bg, toolbarItemRadius)
		}
	}

	fg := p.iconColor()
	if state.Disabled {
		fg = p.iconColor().WithAlpha(0.38)
	}

	iBounds := state.IconBounds
	if iBounds.IsEmpty() {
		iBounds = toolbarIconBoundsForItem(state.Bounds, state.ShowLabel)
	}
	icon.Draw(canvas, state.Icon, iBounds, fg)

	if state.ShowLabel && state.Label != "" {
		tBounds := state.TextBounds
		if tBounds.IsEmpty() {
			tBounds = toolbarTextBoundsForItem(state.Bounds, iBounds)
		}
		canvas.DrawText(state.Label, tBounds, toolbarFontSize, fg, false, widget.TextAlignLeft)
	}

	if state.Focused && !state.Disabled {
		ringBounds := state.Bounds.Expand(toolbarFocusRingOffset)
		canvas.StrokeRoundRect(ringBounds, fg.WithAlpha(0.7), toolbarItemRadius+toolbarFocusRingOffset, toolbarFocusRingStrokeWidth)
	}
}

// PaintSeparator renders a vertical separator.
func (p ToolbarPainter) PaintSeparator(canvas widget.Canvas, bounds geometry.Rect) {
	if bounds.IsEmpty() {
		return
	}
	centerX := bounds.Min.X + bounds.Width()/2
	canvas.DrawLine(
		geometry.Pt(centerX, bounds.Min.Y+toolbarSeparatorInset),
		geometry.Pt(centerX, bounds.Max.Y-toolbarSeparatorInset),
		p.iconColor().WithAlpha(0.12), toolbarSeparatorStrokeWidth,
	)
}

func (p ToolbarPainter) toolbarBg() widget.Color {
	if p.Theme == nil {
		return defaultToolbarBg
	}
	return p.Theme.Colors.Surface
}

func (p ToolbarPainter) iconColor() widget.Color {
	if p.Theme == nil {
		return defaultToolbarIconColor
	}
	return p.Theme.Colors.Text
}

func toolbarIconBoundsForItem(itemBounds geometry.Rect, showLabel bool) geometry.Rect {
	h := itemBounds.Height() - toolbarIconPadding*2
	if h < 0 {
		h = 0
	}
	iconSize := h
	if iconSize > toolbarMaxIconSize {
		iconSize = toolbarMaxIconSize
	}
	if showLabel {
		x := itemBounds.Min.X + toolbarIconPadding
		y := itemBounds.Min.Y + (itemBounds.Height()-iconSize)/2
		return geometry.NewRect(x, y, iconSize, iconSize)
	}
	centerX := itemBounds.Min.X + itemBounds.Width()/2
	centerY := itemBounds.Min.Y + itemBounds.Height()/2
	return geometry.NewRect(centerX-iconSize/2, centerY-iconSize/2, iconSize, iconSize)
}

func toolbarTextBoundsForItem(itemBounds geometry.Rect, iconRect geometry.Rect) geometry.Rect {
	x := iconRect.Max.X + toolbarTextIconGap
	return geometry.NewRect(x, itemBounds.Min.Y, itemBounds.Max.X-toolbarIconPadding-x, itemBounds.Height())
}

// Tasteful toolbar constants.
const (
	toolbarItemRadius           float32 = 6
	toolbarIconPadding          float32 = 6
	toolbarMaxIconSize          float32 = 16
	toolbarTextIconGap          float32 = 4
	toolbarFontSize             float32 = 12
	toolbarSeparatorInset       float32 = 6
	toolbarSeparatorStrokeWidth float32 = 1
	toolbarFocusRingOffset      float32 = 2
	toolbarFocusRingStrokeWidth float32 = 2
)

// defaultToolbar colors (fallback when Theme is nil).
var (
	defaultToolbarBg        = widget.Hex(0xFFFFFF)
	defaultToolbarIconColor = widget.Hex(0x1B1B1F)
)

// Compile-time check.
var _ toolbar.Painter = ToolbarPainter{}
