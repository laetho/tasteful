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
		Min: geometry.Pt(st.Bounds.Min.X+ElevationOverlay.OffsetX, st.Bounds.Min.Y+ElevationOverlay.OffsetY),
		Max: geometry.Pt(st.Bounds.Max.X+ElevationOverlay.OffsetX, st.Bounds.Max.Y+ElevationOverlay.OffsetY),
	}
	canvas.DrawRoundRect(shadowBounds, colors.Shadow, radiiOf(p.Theme).M)
	canvas.DrawRoundRect(st.Bounds, colors.Background, radiiOf(p.Theme).M)
	canvas.StrokeRoundRect(st.Bounds, colors.Border, radiiOf(p.Theme).M, popoverBorderWidth)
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

	canvas.DrawRoundRect(st.Bounds, colors.Background, radiiOf(p.Theme).XS)

	textBounds := geometry.Rect{
		Min: geometry.Pt(st.Bounds.Min.X+tooltipPadH, st.Bounds.Min.Y),
		Max: geometry.Pt(st.Bounds.Max.X-tooltipPadH, st.Bounds.Max.Y),
	}
	canvas.DrawText(st.Text, textBounds, p.Theme.FontSize(tooltipFontSize), colors.TextColor, false, widget.TextAlignLeft)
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
		ShadowBlur: ElevationOverlay.Blur,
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
	popoverBorderWidth float32 = 1
	tooltipPadH        float32 = SpaceS
	tooltipPadV        float32 = SpaceXSM
	tooltipFontSize    float32 = SizeSecondary
)

// defaultPopover colors (fallback when Theme is nil).
var (
	defaultPopoverColors = popover.PopoverColorScheme{
		Background: widget.Hex(0xFFFFFF),
		Border:     widget.RGBA(0, 0, 0, 0.12),
		Shadow:     widget.RGBA(0, 0, 0, 0.15),
		ShadowBlur: ElevationOverlay.Blur,
	}
	defaultTooltipColors = popover.TooltipColorScheme{
		Background: widget.Hex(0x1B1B1F),
		TextColor:  widget.Hex(0xFFFFFF),
		Border:     widget.Hex(0x1B1B1F),
	}
)

// Compile-time check.
var _ popover.Painter = PopoverPainter{}
