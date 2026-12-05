package tasteful

import (
	"github.com/gogpu/ui/core/collapsible"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/widget"
)

// CollapsiblePainter renders collapsible section headers using the Tasteful
// design tokens.
//
// The header uses a subtle surface-variant background with the title in the
// text color and an accent arrow. If Theme is nil, CollapsiblePainter falls
// back to the default Tasteful palette.
type CollapsiblePainter struct {
	Theme *Theme
}

// PaintHeader renders the collapsible header.
func (p CollapsiblePainter) PaintHeader(canvas widget.Canvas, s collapsible.HeaderState) {
	if s.Bounds.IsEmpty() {
		return
	}

	bg := s.HeaderColor
	if bg == (widget.Color{}) {
		bg = p.headerBg()
	}
	bg = collapsibleApplyState(bg, s.Hovered, s.Pressed)
	canvas.DrawRect(s.Bounds, bg)

	arrowColor := s.ArrowColor
	if arrowColor == (widget.Color{}) {
		arrowColor = p.arrowColor()
	}
	collapsibleDrawArrow(canvas, s.Bounds, arrowColor, s.ArrowProgress)

	if s.Title != "" {
		titleBounds := collapsibleTitleTextBounds(s.Bounds)
		canvas.DrawText(s.Title, titleBounds, collapsibleFontSize, p.titleColor(), true, widget.TextAlignLeft)
	}

	if s.Focused {
		canvas.StrokeRect(s.Bounds, p.arrowColor().WithAlpha(0.7), collapsibleFocusRingStrokeWidth)
	}
}

func (p CollapsiblePainter) headerBg() widget.Color {
	if p.Theme == nil {
		return defaultCollapsibleHeaderBg
	}
	return p.Theme.Colors.SurfaceVariant
}

func (p CollapsiblePainter) arrowColor() widget.Color {
	if p.Theme == nil {
		return defaultCollapsibleArrowColor
	}
	return p.Theme.Colors.Accent
}

func (p CollapsiblePainter) titleColor() widget.Color {
	if p.Theme == nil {
		return defaultCollapsibleTitleColor
	}
	return p.Theme.Colors.Text
}

func collapsibleApplyState(base widget.Color, hovered, pressed bool) widget.Color {
	if pressed {
		return base.Lerp(widget.ColorBlack, collapsiblePressedDarkenFactor)
	}
	if hovered {
		return base.Lerp(widget.ColorWhite, collapsibleHoverLightenFactor)
	}
	return base
}

func collapsibleDrawArrow(canvas widget.Canvas, headerBounds geometry.Rect, color widget.Color, progress float32) {
	h := headerBounds.Height()
	iconSize := h * collapsibleArrowSizeRatio * 2
	x := headerBounds.Min.X + collapsibleArrowPadding
	y := headerBounds.Min.Y + (h-iconSize)/2
	bounds := geometry.NewRect(x, y, iconSize, iconSize)

	data := icon.ChevronRight
	if progress > 0.5 {
		data = icon.ChevronDown
	}
	icon.Draw(canvas, data, bounds, color)
}

func collapsibleTitleTextBounds(headerBounds geometry.Rect) geometry.Rect {
	return geometry.NewRect(
		headerBounds.Min.X+collapsibleTitleLeftOffset,
		headerBounds.Min.Y,
		headerBounds.Width()-collapsibleTitleLeftOffset-collapsibleTitleRightPadding,
		headerBounds.Height(),
	)
}

// Tasteful collapsible constants.
const (
	collapsibleFontSize             float32 = 14
	collapsibleArrowPadding         float32 = 8
	collapsibleArrowSizeRatio       float32 = 0.35
	collapsibleTitleLeftOffset      float32 = 32
	collapsibleTitleRightPadding    float32 = 8
	collapsibleFocusRingStrokeWidth float32 = 2
	collapsibleHoverLightenFactor   float32 = 0.1
	collapsiblePressedDarkenFactor  float32 = 0.15
)

// defaultCollapsible colors (fallback when Theme is nil).
var (
	defaultCollapsibleHeaderBg   = widget.RGBA(0.93, 0.93, 0.93, 1.0)
	defaultCollapsibleArrowColor = widget.Hex(0x6965DB)
	defaultCollapsibleTitleColor = widget.Hex(0x1B1B1F)
)

// Compile-time check.
var _ collapsible.Painter = CollapsiblePainter{}
