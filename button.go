package tasteful

import (
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// ButtonPainter renders buttons using the Tasteful design tokens.
//
// It maps button variants (Filled, Outlined, TextOnly, Tonal) to the
// Tasteful color scheme and applies the appropriate interaction feedback.
// Buttons use the accent violet for filled/primary, a subtle selected tint
// for tonal, and a 6px radius to keep the compact desktop-app look.
//
// If Theme is nil, ButtonPainter falls back to the default Tasteful palette.
type ButtonPainter struct {
	Theme *Theme // nil uses the default Tasteful fallback
}

// resolveColors returns the ButtonColorScheme derived from the painter's Theme.
// If Theme is nil, it returns the default Tasteful color scheme.
func (p ButtonPainter) resolveColors() button.ButtonColorScheme {
	if p.Theme == nil {
		return defaultColors
	}
	c := p.Theme.Colors
	return button.ButtonColorScheme{
		FilledBg:       c.Accent,
		FilledFg:       c.AccentText,
		OutlinedBorder: c.InputBorder,
		TextBgHover:    c.Accent.WithAlpha(0.08),
		TonalBg:        c.RowSelected,
		TonalFg:        c.RowSelectedText,
		Primary:        c.Accent,
		DisabledBg:     c.Text.WithAlpha(0.12),
		DisabledFg:     c.Text.WithAlpha(0.38),
		FocusRing:      c.Accent.WithAlpha(0.7),
	}
}

// PaintButton renders a button according to the Tasteful design language.
func (p ButtonPainter) PaintButton(canvas widget.Canvas, state button.PaintState) {
	if state.Bounds.IsEmpty() {
		return
	}

	radius := defaultRadius
	if state.Radius != nil {
		radius = *state.Radius
	}

	colors := state.ColorScheme
	if colors == (button.ButtonColorScheme{}) {
		colors = p.resolveColors()
	}

	disabled := state.Disabled
	bg := resolvedBackground(state, disabled, colors)
	fg := resolvedForeground(state.Variant, disabled, colors)

	// Draw background based on variant.
	switch state.Variant {
	case button.Filled, button.Tonal:
		canvas.DrawRoundRect(state.Bounds, bg, radius)
	case button.Outlined:
		if state.Hovered || state.Pressed {
			canvas.DrawRoundRect(state.Bounds, colors.Primary.WithAlpha(0.08), radius)
		}
		canvas.StrokeRoundRect(state.Bounds, bg, radius, outlineStrokeWidth)
	case button.TextOnly:
		if state.Hovered || state.Pressed {
			canvas.DrawRoundRect(state.Bounds, bg, radius)
		}
	}

	// Draw text centered in bounds.
	fontSize := fontSize(state.Size)
	bold := state.Variant == button.Filled
	canvas.DrawText(state.Text, state.Bounds, fontSize, fg, bold, textAlignCenter)

	// Draw focus ring when focused.
	if state.Focused && !disabled {
		drawFocusIndicator(canvas, state.Bounds, radius, colors)
	}
}

// resolvedBackground returns the background color for the current variant and state.
func resolvedBackground(state button.PaintState, disabled bool, colors button.ButtonColorScheme) widget.Color {
	if disabled {
		return disabledBackground(state.Variant, colors)
	}
	if state.Background != nil {
		return applyState(*state.Background, state.Hovered, state.Pressed)
	}
	return variantBackground(state.Variant, state.Hovered, state.Pressed, colors)
}

// resolvedForeground returns the text color for the current variant.
func resolvedForeground(v button.Variant, disabled bool, colors button.ButtonColorScheme) widget.Color {
	if disabled {
		return colors.DisabledFg
	}
	switch v {
	case button.Filled:
		return colors.FilledFg
	case button.Outlined, button.TextOnly:
		return colors.Primary
	case button.Tonal:
		return colors.TonalFg
	default:
		return colors.FilledFg
	}
}

// variantBackground returns the background color for a variant and state.
func variantBackground(v button.Variant, hovered, pressed bool, colors button.ButtonColorScheme) widget.Color {
	var base widget.Color
	switch v {
	case button.Filled:
		base = colors.FilledBg
	case button.Outlined:
		base = colors.OutlinedBorder
	case button.TextOnly:
		base = colors.TextBgHover
	case button.Tonal:
		base = colors.TonalBg
	default:
		base = colors.FilledBg
	}
	return applyState(base, hovered, pressed)
}

// disabledBackground returns the disabled background color for a variant.
func disabledBackground(v button.Variant, colors button.ButtonColorScheme) widget.Color {
	switch v {
	case button.TextOnly:
		return widget.ColorTransparent
	case button.Outlined:
		return colors.DisabledFg
	default:
		return colors.DisabledBg
	}
}

// applyState adjusts a color based on interaction state.
func applyState(base widget.Color, hovered, pressed bool) widget.Color {
	if pressed {
		return base.Lerp(widget.ColorBlack, pressedDarkenFactor)
	}
	if hovered {
		return base.Lerp(widget.ColorWhite, hoverLightenFactor)
	}
	return base
}

// drawFocusIndicator draws a focus ring around the button bounds.
func drawFocusIndicator(canvas widget.Canvas, bounds geometry.Rect, radius float32, colors button.ButtonColorScheme) {
	ringBounds := bounds.Expand(focusRingOffset)
	ringRadius := radius + focusRingOffset
	canvas.StrokeRoundRect(ringBounds, colors.FocusRing, ringRadius, focusRingStrokeWidth)
}

// fontSize returns the Tasteful font size for a button size.
func fontSize(s button.Size) float32 {
	switch s {
	case button.Small:
		return 12
	case button.Large:
		return 16
	default:
		return 14
	}
}

// defaultColors holds the default Tasteful color scheme for buttons.
// Used as a fallback when no Theme is provided.
var defaultColors = button.ButtonColorScheme{
	FilledBg:       widget.Hex(0x6965DB),       // accent
	FilledFg:       widget.Hex(0xFFFFFF),       // accent-text
	OutlinedBorder: widget.RGBA(0, 0, 0, 0.18), // input-border
	TextBgHover:    widget.RGBA(0.412, 0.396, 0.859, 0.08),
	TonalBg:        widget.Hex(0xD7D5FF), // row-selected
	TonalFg:        widget.Hex(0x030064), // row-selected-text
	Primary:        widget.Hex(0x6965DB), // accent
	DisabledBg:     widget.RGBA(0.106, 0.106, 0.122, 0.12),
	DisabledFg:     widget.RGBA(0.106, 0.106, 0.122, 0.38),
	FocusRing:      widget.Hex(0x6965DB).WithAlpha(0.7),
}

// Tasteful drawing constants.
const (
	defaultRadius        float32 = 6
	outlineStrokeWidth   float32 = 1.5
	focusRingOffset      float32 = 2
	focusRingStrokeWidth float32 = 2
	textAlignCenter              = widget.TextAlignCenter
	hoverLightenFactor   float32 = 0.1
	pressedDarkenFactor  float32 = 0.15
)

// ButtonHeight returns the Tasteful height for the given button size.
func (ButtonPainter) ButtonHeight(size button.Size) float32 {
	switch size {
	case button.Small:
		return 32
	case button.Large:
		return 48
	default:
		return 40
	}
}

// ButtonPadding returns the Tasteful horizontal and vertical padding.
func (ButtonPainter) ButtonPadding(size button.Size) (float32, float32) {
	switch size {
	case button.Small:
		return 12, 6
	case button.Large:
		return 24, 12
	default:
		return 16, 8
	}
}

// ButtonFontSize returns the Tasteful font size for the given button size.
func (ButtonPainter) ButtonFontSize(size button.Size) float32 {
	return fontSize(size)
}

// ButtonRadius returns the Tasteful default corner radius.
func (ButtonPainter) ButtonRadius() float32 { return defaultRadius }

// Compile-time checks.
var (
	_ button.Painter       = ButtonPainter{}
	_ button.LayoutMetrics = ButtonPainter{}
)
