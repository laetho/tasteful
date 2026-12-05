package tasteful

import (
	"github.com/gogpu/ui/core/chip"
	"github.com/gogpu/ui/widget"
)

// ChipPainter renders chips using the Tasteful design tokens.
//
// An unselected chip is an outlined pill with a subtle input border; a
// selected chip is a filled accent pill with accent-text label. If Theme is
// nil, ChipPainter falls back to the default Tasteful palette.
type ChipPainter struct {
	Theme *Theme
}

// resolveColors returns the ChipColorScheme derived from the painter's Theme.
func (p ChipPainter) resolveColors() chip.ChipColorScheme {
	if p.Theme == nil {
		return defaultChipColors
	}
	c := p.Theme.Colors
	return chip.ChipColorScheme{
		Background:         c.Surface,
		Border:             c.InputBorder,
		Label:              c.Text,
		SelectedBackground: c.Accent,
		SelectedLabel:      c.AccentText,
		DisabledBackground: c.Text.WithAlpha(0.12),
		DisabledLabel:      c.Text.WithAlpha(0.38),
	}
}

// PaintChip renders the chip.
func (p ChipPainter) PaintChip(canvas widget.Canvas, ps chip.PaintState) {
	if ps.Bounds.IsEmpty() {
		return
	}

	hasScheme := ps.ColorScheme != (chip.ChipColorScheme{})
	colors := ps.ColorScheme
	if !hasScheme {
		colors = p.resolveColors()
	}

	bounds := ps.Bounds
	radius := ps.Radius

	labelColor := chipLabelColor(ps, colors)

	switch {
	case ps.Disabled:
		canvas.DrawRoundRect(bounds, colors.DisabledBackground, radius)
	case ps.Selected:
		canvas.DrawRoundRect(bounds, colors.SelectedBackground, radius)
	default:
		if colors.Background.A > 0 {
			canvas.DrawRoundRect(bounds, colors.Background, radius)
		}
		canvas.StrokeRoundRect(bounds, colors.Border, radius, chipBorderWidth)
	}

	// State layer for hover/press (skipped when disabled).
	if !ps.Disabled {
		if alpha := chipStateLayerAlpha(ps); alpha > 0 {
			canvas.DrawRoundRect(bounds, labelColor.WithAlpha(alpha), radius)
		}
	}

	if ps.Label != "" {
		fontSize := ps.FontSize
		if fontSize <= 0 {
			fontSize = chipFontSize
		}
		canvas.DrawText(ps.Label, bounds, fontSize, labelColor, false, widget.TextAlignCenter)
	}

	if ps.Focused && !ps.Disabled {
		ringBounds := bounds.Expand(chipFocusRingOffset)
		canvas.StrokeRoundRect(ringBounds, colors.Label.WithAlpha(chipFocusRingAlpha), radius+chipFocusRingOffset, chipFocusRingStrokeWidth)
	}
}

func chipLabelColor(ps chip.PaintState, colors chip.ChipColorScheme) widget.Color {
	if ps.Disabled {
		return colors.DisabledLabel
	}
	if ps.Selected {
		return colors.SelectedLabel
	}
	return colors.Label
}

func chipStateLayerAlpha(ps chip.PaintState) float32 {
	switch {
	case ps.Pressed:
		return chipPressStateAlpha
	case ps.Hovered:
		return chipHoverStateAlpha
	default:
		return 0
	}
}

// Tasteful chip constants.
const (
	chipBorderWidth          float32 = 1
	chipFocusRingOffset      float32 = 2
	chipFocusRingStrokeWidth float32 = 2
	chipFocusRingAlpha       float32 = 0.7
	chipHoverStateAlpha      float32 = 0.08
	chipPressStateAlpha      float32 = 0.12
	chipFontSize             float32 = 14
	chipMinWidth             float32 = 48
	chipPaddingX             float32 = 12
	chipRadius               float32 = 16
)

// defaultChipColors holds the default Tasteful color scheme for chips.
var defaultChipColors = chip.ChipColorScheme{
	Background:         widget.Hex(0xFFFFFF),
	Border:             widget.RGBA(0, 0, 0, 0.18),
	Label:              widget.Hex(0x1B1B1F),
	SelectedBackground: widget.Hex(0x6965DB),
	SelectedLabel:      widget.Hex(0xFFFFFF),
	DisabledBackground: widget.RGBA(0.106, 0.106, 0.122, 0.12),
	DisabledLabel:      widget.RGBA(0.106, 0.106, 0.122, 0.38),
}

// ChipFontSize returns the chip label font size.
func (ChipPainter) ChipFontSize() float32 { return chipFontSize }

// ChipMinWidth returns the minimum chip width.
func (ChipPainter) ChipMinWidth() float32 { return chipMinWidth }

// ChipPadding returns the horizontal padding inside the chip.
func (ChipPainter) ChipPadding() float32 { return chipPaddingX }

// ChipRadius returns the chip corner radius.
func (ChipPainter) ChipRadius() float32 { return chipRadius }

// Compile-time checks.
var (
	_ chip.Painter       = ChipPainter{}
	_ chip.LayoutMetrics = ChipPainter{}
)
