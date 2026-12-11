package tasteful

import (
	"github.com/gogpu/ui/core/titlebar"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/widget"
)

// TitleBarPainter renders a title bar using the Tasteful design tokens.
//
// The bar uses the surface color; the close button uses a danger-tinted
// hover. If Theme is nil, TitleBarPainter falls back to the default Tasteful
// palette.
type TitleBarPainter struct {
	Theme *Theme
}

// PaintBackground draws the title bar background.
func (p TitleBarPainter) PaintBackground(canvas widget.Canvas, bounds geometry.Rect, _ titlebar.BackgroundState) {
	if bounds.IsEmpty() {
		return
	}
	canvas.DrawRect(bounds, p.barBg())
}

// PaintControlButton draws a window control button.
func (p TitleBarPainter) PaintControlButton(canvas widget.Canvas, bounds geometry.Rect, control titlebar.ControlType, state titlebar.ControlState) {
	if bounds.IsEmpty() {
		return
	}

	bg := titleBarControlBackground(control, state, p)
	if !bg.IsTransparent() {
		canvas.DrawRect(bounds, bg)
	}

	fg := p.controlFg()
	if control == titlebar.ControlClose && state.Hovered {
		fg = widget.Hex(0xFFFFFF)
	}

	iconBounds := titleBarControlIconBounds(bounds, titleBarControlIconSize)
	var iconData icon.IconData
	switch control {
	case titlebar.ControlMinimize:
		iconData = icon.WindowMinimize
	case titlebar.ControlMaximize:
		iconData = icon.WindowMaximize
	case titlebar.ControlRestore:
		iconData = icon.WindowRestore
	case titlebar.ControlClose:
		iconData = icon.WindowClose
	}
	icon.Draw(canvas, iconData, iconBounds, fg)
}

func (p TitleBarPainter) barBg() widget.Color {
	if p.Theme == nil {
		return defaultTitleBarBg
	}
	return p.Theme.Colors.Surface
}

func (p TitleBarPainter) controlFg() widget.Color {
	if p.Theme == nil {
		return defaultTitleBarControlFg
	}
	return p.Theme.Colors.Text
}

func (p TitleBarPainter) closeHoverBg() widget.Color {
	if p.Theme == nil {
		return defaultTitleBarCloseHoverBg
	}
	return p.Theme.Colors.Danger
}

func titleBarControlBackground(control titlebar.ControlType, state titlebar.ControlState, p TitleBarPainter) widget.Color {
	if control == titlebar.ControlClose {
		if state.Pressed {
			return p.closeHoverBg().Lerp(widget.ColorBlack, 0.1)
		}
		if state.Hovered {
			return p.closeHoverBg()
		}
		return widget.ColorTransparent
	}
	if state.Pressed {
		return p.controlFg().WithAlpha(OpacitySubtle)
	}
	if state.Hovered {
		return p.controlFg().WithAlpha(titleBarHoverAlpha)
	}
	return widget.ColorTransparent
}

func titleBarControlIconBounds(bounds geometry.Rect, iconSize float32) geometry.Rect {
	cx := bounds.Min.X + bounds.Width()/2
	cy := bounds.Min.Y + bounds.Height()/2
	half := iconSize / 2
	return geometry.NewRect(cx-half, cy-half, iconSize, iconSize)
}

// Tasteful titlebar constants.
const (
	titleBarControlIconSize float32 = 16
	titleBarHoverAlpha      float32 = 0.10 // strong hover tint on window controls
)

// defaultTitleBar colors (fallback when Theme is nil).
var (
	defaultTitleBarBg           = widget.Hex(0xFFFFFF)
	defaultTitleBarControlFg    = widget.Hex(0x1B1B1F)
	defaultTitleBarCloseHoverBg = widget.Hex(0xE5484D)
)

// Compile-time check.
var _ titlebar.Painter = TitleBarPainter{}
