package tasteful

import (
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// CheckboxPainter renders checkboxes using the Tasteful design tokens.
//
// It maps the checked/unchecked/indeterminate states to the Tasteful
// color scheme: a violet accent fill when checked, a subtle input border
// when unchecked, and the primary text color for the label.
//
// If Theme is nil, CheckboxPainter falls back to the default Tasteful palette.
type CheckboxPainter struct {
	Theme *Theme // nil uses the default Tasteful fallback
}

// resolveColors returns the CheckboxColorScheme derived from the painter's Theme.
// If Theme is nil, it returns the default Tasteful color scheme.
func (p CheckboxPainter) resolveColors() checkbox.CheckboxColorScheme {
	if p.Theme == nil {
		return defaultCheckboxColors
	}
	c := p.Theme.Colors
	return checkbox.CheckboxColorScheme{
		CheckedBg:       c.Accent,
		CheckedFg:       c.AccentText,
		UncheckedBorder: c.InputBorder,
		LabelColor:      c.Text,
		DisabledBg:      c.Text.WithAlpha(OpacityDisabledBg),
		DisabledFg:      c.Text.WithAlpha(OpacityDisabledFg),
		FocusRing:       c.Accent.WithAlpha(OpacityFocusRing),
	}
}

// PaintCheckbox renders a checkbox according to the Tasteful design language.
func (p CheckboxPainter) PaintCheckbox(canvas widget.Canvas, state checkbox.PaintState) {
	if state.Bounds.IsEmpty() {
		return
	}

	hasScheme := state.ColorScheme != (checkbox.CheckboxColorScheme{})
	colors := state.ColorScheme
	if !hasScheme {
		colors = p.resolveColors()
	}

	boxRect := checkboxBoxRect(state.Bounds)
	xsRadius := radiiOf(p.Theme).XS

	if state.Checked || state.Indeterminate {
		paintCheckedBox(canvas, boxRect, state, colors, xsRadius)
	} else {
		paintUncheckedBox(canvas, boxRect, state, colors, xsRadius)
	}

	// Draw label if present.
	if state.Label != "" {
		labelColor := labelColor(state, colors)
		labelBounds := checkboxLabelBounds(state.Bounds)
		canvas.DrawText(state.Label, labelBounds, p.Theme.FontSize(checkboxFontSize), labelColor, false, widget.TextAlignLeft)
	}

	// Focus ring.
	if state.Focused && !state.Disabled {
		drawCheckboxFocus(canvas, boxRect, colors.FocusRing, xsRadius)
	}
}

// paintCheckedBox draws the checkbox in checked or indeterminate state.
func paintCheckedBox(canvas widget.Canvas, boxRect geometry.Rect, state checkbox.PaintState, colors checkbox.CheckboxColorScheme, xsRadius float32) {
	bg := colors.CheckedBg
	if state.Background != nil {
		bg = *state.Background
	}
	if state.Disabled {
		bg = colors.DisabledBg
	} else {
		bg = applyState(bg, state.Hovered, state.Pressed)
	}
	canvas.DrawRoundRect(boxRect, bg, xsRadius)

	fg := colors.CheckedFg
	if state.Disabled {
		fg = colors.DisabledFg
	}
	if state.Indeterminate {
		drawCheckboxDash(canvas, boxRect, fg)
	} else {
		drawCheckboxCheck(canvas, boxRect, fg)
	}
}

// paintUncheckedBox draws the checkbox in unchecked state.
func paintUncheckedBox(canvas widget.Canvas, boxRect geometry.Rect, state checkbox.PaintState, colors checkbox.CheckboxColorScheme, xsRadius float32) {
	borderColor := colors.UncheckedBorder
	if state.Disabled {
		borderColor = colors.DisabledFg
	} else {
		borderColor = applyState(borderColor, state.Hovered, state.Pressed)
	}
	canvas.StrokeRoundRect(boxRect, borderColor, xsRadius, checkboxBorderStrokeWidth)
}

// labelColor returns the checkbox label text color.
func labelColor(state checkbox.PaintState, colors checkbox.CheckboxColorScheme) widget.Color {
	if state.Disabled {
		return colors.DisabledFg
	}
	return colors.LabelColor
}

// drawCheckboxFocus draws a focus ring around the checkbox box.
func drawCheckboxFocus(canvas widget.Canvas, boxRect geometry.Rect, ring widget.Color, xsRadius float32) {
	ringBounds := boxRect.Expand(FocusRingOffset)
	ringRadius := xsRadius + FocusRingOffset
	canvas.StrokeRoundRect(ringBounds, ring, ringRadius, FocusRingWidth)
}

// checkboxBoxRect returns the square box area on the left side of the bounds.
func checkboxBoxRect(bounds geometry.Rect) geometry.Rect {
	h := bounds.Height()
	boxY := bounds.Min.Y + (h-checkboxBoxSize)/2
	return geometry.NewRect(bounds.Min.X+checkboxBorderStrokeWidth/2, boxY, checkboxBoxSize, checkboxBoxSize)
}

// checkboxLabelBounds returns the label area to the right of the checkbox box.
func checkboxLabelBounds(bounds geometry.Rect) geometry.Rect {
	offset := checkboxBorderStrokeWidth / 2
	return geometry.NewRect(
		bounds.Min.X+offset+checkboxBoxSize+checkboxLabelGap,
		bounds.Min.Y,
		bounds.Width()-offset-checkboxBoxSize-checkboxLabelGap,
		bounds.Height(),
	)
}

// drawCheckboxCheck draws a checkmark (two lines forming a V shape) inside the box.
func drawCheckboxCheck(canvas widget.Canvas, box geometry.Rect, color widget.Color) {
	cx := box.Min.X
	cy := box.Min.Y
	s := box.Width()

	p1 := geometry.Pt(cx+s*checkboxCheckP1X, cy+s*checkboxCheckP1Y)
	p2 := geometry.Pt(cx+s*checkboxCheckP2X, cy+s*checkboxCheckP2Y)
	p3 := geometry.Pt(cx+s*checkboxCheckP3X, cy+s*checkboxCheckP3Y)

	canvas.DrawLine(p1, p2, color, checkboxCheckStrokeWidth)
	canvas.DrawLine(p2, p3, color, checkboxCheckStrokeWidth)
}

// drawCheckboxDash draws a horizontal dash inside the box for indeterminate state.
func drawCheckboxDash(canvas widget.Canvas, box geometry.Rect, color widget.Color) {
	cx := box.Min.X
	cy := box.Min.Y
	s := box.Width()
	midY := cy + s*checkboxDashMidY

	from := geometry.Pt(cx+s*checkboxDashStartX, midY)
	to := geometry.Pt(cx+s*checkboxDashEndX, midY)

	canvas.DrawLine(from, to, color, checkboxDashStrokeWidth)
}

// Tasteful checkbox constants.
const (
	checkboxBoxSize           float32 = 18
	checkboxLabelGap          float32 = SpaceS
	checkboxBorderStrokeWidth float32 = 2
	checkboxFontSize          float32 = SizeTitle

	// Checkmark geometry (relative to box size 0..1).
	checkboxCheckP1X         float32 = 0.2
	checkboxCheckP1Y         float32 = 0.5
	checkboxCheckP2X         float32 = 0.4
	checkboxCheckP2Y         float32 = 0.7
	checkboxCheckP3X         float32 = 0.8
	checkboxCheckP3Y         float32 = 0.3
	checkboxCheckStrokeWidth float32 = 2

	// Dash geometry (relative to box size 0..1).
	checkboxDashStartX      float32 = 0.25
	checkboxDashEndX        float32 = 0.75
	checkboxDashMidY        float32 = 0.5
	checkboxDashStrokeWidth float32 = 2
)

// defaultCheckboxColors holds the default Tasteful color scheme for checkboxes.
var defaultCheckboxColors = checkbox.CheckboxColorScheme{
	CheckedBg:       widget.Hex(0x6965DB),       // accent
	CheckedFg:       widget.Hex(0xFFFFFF),       // accent-text
	UncheckedBorder: widget.RGBA(0, 0, 0, 0.18), // input-border
	LabelColor:      widget.Hex(0x1B1B1F),       // text
	DisabledBg:      widget.RGBA(0.106, 0.106, 0.122, 0.12),
	DisabledFg:      widget.RGBA(0.106, 0.106, 0.122, 0.38),
	FocusRing:       widget.Hex(0x6965DB).WithAlpha(OpacityFocusRing),
}

// CheckboxBoxSize returns the Tasteful checkbox square size.
func (CheckboxPainter) CheckboxBoxSize() float32 { return checkboxBoxSize }

// CheckboxLabelGap returns the gap between the checkbox box and label text.
func (CheckboxPainter) CheckboxLabelGap() float32 { return checkboxLabelGap }

// CheckboxFontSize returns the font size for the label text.
func (p CheckboxPainter) CheckboxFontSize() float32 { return p.Theme.FontSize(checkboxFontSize) }

// Compile-time checks.
var (
	_ checkbox.Painter       = CheckboxPainter{}
	_ checkbox.LayoutMetrics = CheckboxPainter{}
)
