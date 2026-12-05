package tasteful

import (
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// TextFieldPainter renders text fields using the Tasteful design tokens.
//
// The field uses a surface background with an input border; the focus state
// uses the accent violet border. If Theme is nil, TextFieldPainter falls back
// to the default Tasteful palette.
type TextFieldPainter struct {
	Theme *Theme
}

// resolveColors returns the TextFieldColorScheme derived from the painter's Theme.
func (p TextFieldPainter) resolveColors() textfield.TextFieldColorScheme {
	if p.Theme == nil {
		return defaultTextFieldColors
	}
	c := p.Theme.Colors
	return textfield.TextFieldColorScheme{
		Background:  c.Surface,
		Border:      c.InputBorder,
		FocusBorder: c.Accent,
		ErrorBorder: c.Danger,
		TextColor:   c.Text,
		Placeholder: c.TextSecondary,
		CursorColor: c.Accent,
		DisabledBg:  c.Text.WithAlpha(0.06),
		DisabledFg:  c.Text.WithAlpha(0.38),
		SelectionBg: c.Accent.WithAlpha(0.2),
		ErrorText:   c.Danger,
	}
}

// PaintTextField renders the text field.
func (p TextFieldPainter) PaintTextField(canvas widget.Canvas, st *textfield.PaintState) {
	if st.Bounds.IsEmpty() {
		return
	}

	colors := st.ColorScheme
	if colors == (textfield.TextFieldColorScheme{}) {
		colors = p.resolveColors()
	}
	fontSize := st.FontSize
	if fontSize <= 0 {
		fontSize = textFieldFontSize
	}

	paintTextFieldBackground(canvas, st, colors)
	paintTextFieldBorder(canvas, st, colors)
	paintTextFieldContent(canvas, st, colors, fontSize)
	paintTextFieldCursor(canvas, st, colors)
}

func paintTextFieldBackground(canvas widget.Canvas, st *textfield.PaintState, colors textfield.TextFieldColorScheme) {
	bg := colors.Background
	if st.Disabled {
		bg = colors.DisabledBg
	}
	canvas.DrawRoundRect(st.Bounds, bg, textFieldCornerRadius)
}

func paintTextFieldBorder(canvas widget.Canvas, st *textfield.PaintState, colors textfield.TextFieldColorScheme) {
	borderColor := colors.Border
	strokeWidth := textFieldBorderWidth

	switch {
	case st.Disabled:
		borderColor = colors.DisabledFg
	case st.HasError:
		borderColor = colors.ErrorBorder
	case st.Focused:
		borderColor = colors.FocusBorder
	case st.Hovered:
		borderColor = colors.TextColor
	}

	canvas.StrokeRoundRect(st.Bounds, borderColor, textFieldCornerRadius, strokeWidth)

	// Focus is shown as a soft halo around the field rather than a thicker
	// border, matching a :focus-within focus treatment
	// (0 0 0 3px color-mix(in srgb, accent 18%, transparent)).
	if st.Focused && !st.Disabled {
		canvas.StrokeRoundRect(
			st.Bounds.Expand(textFieldFocusHaloOffset),
			colors.FocusBorder.WithAlpha(textFieldFocusHaloAlpha),
			textFieldCornerRadius+textFieldFocusHaloOffset,
			textFieldFocusHaloWidth,
		)
	}
}

func paintTextFieldContent(canvas widget.Canvas, st *textfield.PaintState, colors textfield.TextFieldColorScheme, fontSize float32) {
	canvas.PushClip(st.ContentRect)
	defer canvas.PopClip()

	if st.DisplayText == "" && !st.Focused {
		color := colors.Placeholder
		if st.Disabled {
			color = colors.DisabledFg
		}
		canvas.DrawText(st.Placeholder, st.ContentRect, fontSize, color, false, widget.TextAlignLeft)
		return
	}

	textColor := colors.TextColor
	if st.Disabled {
		textColor = colors.DisabledFg
	}

	if st.ShowSelection {
		canvas.DrawRect(st.SelectionRect, colors.SelectionBg)
	}

	canvas.DrawText(st.DisplayText, st.TextRect, fontSize, textColor, false, widget.TextAlignLeft)
}

func paintTextFieldCursor(canvas widget.Canvas, st *textfield.PaintState, colors textfield.TextFieldColorScheme) {
	if !st.ShowCursor {
		return
	}
	top := geometry.Pt(st.CursorRect.Min.X, st.CursorRect.Min.Y)
	bottom := geometry.Pt(st.CursorRect.Min.X, st.CursorRect.Max.Y)
	canvas.DrawLine(top, bottom, colors.CursorColor, st.CursorRect.Width())
}

// Tasteful textfield constants.
const (
	textFieldFontSize         float32 = 14
	textFieldCornerRadius     float32 = 8
	textFieldBorderWidth      float32 = 1
	textFieldFocusBorderWidth float32 = 2

	// Focus halo, mirroring a :focus-within ring.
	textFieldFocusHaloOffset float32 = 1.5
	textFieldFocusHaloWidth  float32 = 3
	textFieldFocusHaloAlpha  float32 = 0.18
	textFieldPaddingH        float32 = 12
	textFieldPaddingV        float32 = 8
	textFieldCursorWidth     float32 = 1.5
)

// defaultTextFieldColors holds the default Tasteful color scheme for text fields.
var defaultTextFieldColors = textfield.TextFieldColorScheme{
	Background:  widget.Hex(0xFFFFFF),
	Border:      widget.RGBA(0, 0, 0, 0.18),
	FocusBorder: widget.Hex(0x6965DB),
	ErrorBorder: widget.Hex(0xE5484D),
	TextColor:   widget.Hex(0x1B1B1F),
	Placeholder: widget.Hex(0x5C5C5C),
	CursorColor: widget.Hex(0x6965DB),
	DisabledBg:  widget.RGBA(0.106, 0.106, 0.122, 0.06),
	DisabledFg:  widget.RGBA(0.106, 0.106, 0.122, 0.38),
	SelectionBg: widget.Hex(0x6965DB).WithAlpha(0.2),
	ErrorText:   widget.Hex(0xE5484D),
}

// ContentPadding returns the horizontal and vertical padding.
func (TextFieldPainter) ContentPadding() (float32, float32) {
	return textFieldPaddingH, textFieldPaddingV
}

// TextFieldFontSize returns the font size for the text content.
func (TextFieldPainter) TextFieldFontSize() float32 { return textFieldFontSize }

// TextFieldCursorWidth returns the cursor line width.
func (TextFieldPainter) TextFieldCursorWidth() float32 { return textFieldCursorWidth }

// TextFieldCornerRadius returns the corner radius for the text field border.
func (TextFieldPainter) TextFieldCornerRadius() float32 { return textFieldCornerRadius }

// Compile-time checks.
var (
	_ textfield.Painter       = TextFieldPainter{}
	_ textfield.LayoutMetrics = TextFieldPainter{}
)
