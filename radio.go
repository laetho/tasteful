package tasteful

import (
	"github.com/gogpu/ui/core/radio"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// RadioPainter renders radio buttons using the Tasteful design tokens.
//
// The selected state uses the accent violet with an accent-text inner dot;
// the unselected state uses a subtle input border. If Theme is nil,
// RadioPainter falls back to the default Tasteful palette.
type RadioPainter struct {
	Theme *Theme
}

// resolveColors returns the RadioColorScheme derived from the painter's Theme.
func (p RadioPainter) resolveColors() radio.RadioColorScheme {
	if p.Theme == nil {
		return defaultRadioColors
	}
	c := p.Theme.Colors
	return radio.RadioColorScheme{
		SelectedBg:       c.Accent,
		SelectedFg:       c.AccentText,
		UnselectedBorder: c.InputBorder,
		LabelColor:       c.Text,
		DisabledBg:       c.Text.WithAlpha(0.12),
		DisabledFg:       c.Text.WithAlpha(0.38),
		FocusRing:        c.Accent.WithAlpha(0.7),
	}
}

// PaintRadio renders the radio button.
func (p RadioPainter) PaintRadio(canvas widget.Canvas, state radio.PaintState) {
	if state.Bounds.IsEmpty() {
		return
	}

	hasScheme := state.ColorScheme != (radio.RadioColorScheme{})
	colors := state.ColorScheme
	if !hasScheme {
		colors = p.resolveColors()
	}

	center, radius := radioCircleGeometry(state.Bounds)

	if state.Selected {
		paintTastefulSelectedRadio(canvas, center, radius, state, colors)
	} else {
		paintTastefulUnselectedRadio(canvas, center, radius, state, colors)
	}

	if state.Label != "" {
		labelColor := radioLabelColor(state, colors)
		labelBounds := radioLabelBounds(state.Bounds)
		canvas.DrawText(state.Label, labelBounds, radioFontSize, labelColor, false, widget.TextAlignLeft)
	}

	if state.Focused && !state.Disabled {
		canvas.StrokeCircle(center, radius+radioFocusRingOffset, colors.FocusRing, radioFocusRingStrokeWidth)
	}
}

func paintTastefulSelectedRadio(canvas widget.Canvas, center geometry.Point, radius float32, state radio.PaintState, colors radio.RadioColorScheme) {
	bg := colors.SelectedBg
	if state.Disabled {
		bg = colors.DisabledBg
	} else {
		bg = applyRadioState(bg, state.Hovered, state.Pressed)
	}
	canvas.DrawCircle(center, radius, bg)

	fg := colors.SelectedFg
	if state.Disabled {
		fg = colors.DisabledFg
	}
	canvas.DrawCircle(center, radioInnerRadius, fg)
}

func paintTastefulUnselectedRadio(canvas widget.Canvas, center geometry.Point, radius float32, state radio.PaintState, colors radio.RadioColorScheme) {
	borderColor := colors.UnselectedBorder
	if state.Disabled {
		borderColor = colors.DisabledFg
	} else {
		borderColor = applyRadioState(borderColor, state.Hovered, state.Pressed)
	}
	canvas.StrokeCircle(center, radius, borderColor, radioBorderStrokeWidth)
}

func radioLabelColor(state radio.PaintState, colors radio.RadioColorScheme) widget.Color {
	if state.Disabled {
		return colors.DisabledFg
	}
	return colors.LabelColor
}

func applyRadioState(base widget.Color, hovered, pressed bool) widget.Color {
	if pressed {
		return base.Lerp(widget.ColorBlack, radioPressedDarkenFactor)
	}
	if hovered {
		return base.Lerp(widget.ColorWhite, radioHoverLightenFactor)
	}
	return base
}

func radioCircleGeometry(bounds geometry.Rect) (geometry.Point, float32) {
	h := bounds.Height()
	cx := bounds.Min.X + radioOuterRadius
	cy := bounds.Min.Y + h/2
	return geometry.Pt(cx, cy), radioOuterRadius
}

func radioLabelBounds(bounds geometry.Rect) geometry.Rect {
	labelX := bounds.Min.X + radioOuterRadius*2 + radioLabelGap
	labelW := bounds.Width() - radioOuterRadius*2 - radioLabelGap
	if labelW < 0 {
		labelW = 0
	}
	return geometry.NewRect(labelX, bounds.Min.Y, labelW, bounds.Height())
}

// Tasteful radio constants.
const (
	radioOuterRadius          float32 = 9
	radioInnerRadius          float32 = 4.5
	radioLabelGap             float32 = 8
	radioBorderStrokeWidth    float32 = 2
	radioFontSize             float32 = 14
	radioFocusRingOffset      float32 = 2
	radioFocusRingStrokeWidth float32 = 2
	radioHoverLightenFactor   float32 = 0.1
	radioPressedDarkenFactor  float32 = 0.15
)

// defaultRadioColors holds the default Tasteful color scheme for radio buttons.
var defaultRadioColors = radio.RadioColorScheme{
	SelectedBg:       widget.Hex(0x6965DB),
	SelectedFg:       widget.Hex(0xFFFFFF),
	UnselectedBorder: widget.RGBA(0, 0, 0, 0.18),
	LabelColor:       widget.Hex(0x1B1B1F),
	DisabledBg:       widget.RGBA(0.106, 0.106, 0.122, 0.12),
	DisabledFg:       widget.RGBA(0.106, 0.106, 0.122, 0.38),
	FocusRing:        widget.Hex(0x6965DB).WithAlpha(0.7),
}

// RadioCircleRadius returns the outer radio circle radius.
func (RadioPainter) RadioCircleRadius() float32 { return radioOuterRadius }

// RadioLabelGap returns the gap between the radio circle and label text.
func (RadioPainter) RadioLabelGap() float32 { return radioLabelGap }

// RadioFontSize returns the font size for the label text.
func (RadioPainter) RadioFontSize() float32 { return radioFontSize }

// RadioItemPadding returns the vertical padding around a radio item.
func (RadioPainter) RadioItemPadding() float32 { return radioLabelGap }

// Compile-time checks.
var (
	_ radio.Painter       = RadioPainter{}
	_ radio.LayoutMetrics = RadioPainter{}
)
