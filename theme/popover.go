package tasteful

import (
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// PopoverPainter renders popovers and tooltips using the Tasteful design
// tokens.
//
// The popover uses a surface background with a subtle border and shadow; the
// tooltip uses an inverted surface with light text. If Theme is nil,
// PopoverPainter falls back to the default Tasteful palette.
type PopoverPainter struct {
	Theme *Theme
}

// PaintPopover renders the popover background.
func (p PopoverPainter) PaintPopover(canvas widget.Canvas, st *popover.PopoverPaintState) {
	if st.Bounds.IsEmpty() {
		return
	}
	colors := st.ColorScheme
	if colors == (popover.PopoverColorScheme{}) {
		colors = p.popoverColors()
	}

	shadowBounds := geometry.Rect{
		Min: geometry.Pt(st.Bounds.Min.X+popoverShadowOffX, st.Bounds.Min.Y+popoverShadowOffY),
		Max: geometry.Pt(st.Bounds.Max.X+popoverShadowOffX, st.Bounds.Max.Y+popoverShadowOffY),
	}
	canvas.DrawRoundRect(shadowBounds, colors.Shadow, popoverRadius)
	canvas.DrawRoundRect(st.Bounds, colors.Background, popoverRadius)
	canvas.StrokeRoundRect(st.Bounds, colors.Border, popoverRadius, popoverBorderWidth)
}

// PaintTooltip renders the tooltip background and text.
func (p PopoverPainter) PaintTooltip(canvas widget.Canvas, st *popover.TooltipPaintState) {
	if st.Bounds.IsEmpty() {
		return
	}
	colors := st.ColorScheme
	if colors == (popover.TooltipColorScheme{}) {
		colors = p.tooltipColors()
	}

	canvas.DrawRoundRect(st.Bounds, colors.Background, tooltipRadius)

	textBounds := geometry.Rect{
		Min: geometry.Pt(st.Bounds.Min.X+tooltipPadH, st.Bounds.Min.Y),
		Max: geometry.Pt(st.Bounds.Max.X-tooltipPadH, st.Bounds.Max.Y),
	}
	canvas.DrawText(st.Text, textBounds, tooltipFontSize, colors.TextColor, false, widget.TextAlignLeft)
}

func (p PopoverPainter) popoverColors() popover.PopoverColorScheme {
	if p.Theme == nil {
		return defaultPopoverColors
	}
	c := p.Theme.Colors
	return popover.PopoverColorScheme{
		Background: c.Surface,
		Border:     c.Divider,
		Shadow:     c.Backdrop,
		ShadowBlur: 4,
	}
}

func (p PopoverPainter) tooltipColors() popover.TooltipColorScheme {
	if p.Theme == nil {
		return defaultTooltipColors
	}
	c := p.Theme.Colors
	return popover.TooltipColorScheme{
		Background: c.Text,
		TextColor:  c.Surface,
		Border:     c.Text,
	}
}

// Tasteful popover constants.
const (
	popoverRadius      float32 = 8
	popoverBorderWidth float32 = 1
	popoverShadowOffX  float32 = 1
	popoverShadowOffY  float32 = 2
	tooltipRadius      float32 = 4
	tooltipPadH        float32 = 8
	tooltipPadV        float32 = 6
	tooltipFontSize    float32 = 12
)

// defaultPopover colors (fallback when Theme is nil).
var (
	defaultPopoverColors = popover.PopoverColorScheme{
		Background: widget.Hex(0xFFFFFF),
		Border:     widget.RGBA(0, 0, 0, 0.12),
		Shadow:     widget.RGBA(0, 0, 0, 0.15),
		ShadowBlur: 4,
	}
	defaultTooltipColors = popover.TooltipColorScheme{
		Background: widget.Hex(0x1B1B1F),
		TextColor:  widget.Hex(0xFFFFFF),
		Border:     widget.Hex(0x1B1B1F),
	}
)

// Compile-time check.
var _ popover.Painter = PopoverPainter{}
