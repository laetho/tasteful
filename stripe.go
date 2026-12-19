package tasteful

import (
	"github.com/gogpu/ui/core/stripe"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/widget"
)

// StripePainter renders a stripe toolbar using the Tasteful design tokens.
//
// The stripe background uses the surface color; buttons use a subtle hover
// layer and an accent-tinted active state. If Theme is nil, StripePainter
// falls back to the default Tasteful palette.
type StripePainter struct {
	Theme *Theme
}

// PaintBackground renders the stripe background and optional border.
func (p StripePainter) PaintBackground(canvas widget.Canvas, bounds geometry.Rect) {
	if bounds.IsEmpty() {
		return
	}
	c := p.colors()
	canvas.DrawRect(bounds, c.Bg)
}

// PaintButton renders a single button within the stripe.
func (p StripePainter) PaintButton(canvas widget.Canvas, state stripe.ButtonPaintState) {
	if state.Bounds.IsEmpty() {
		return
	}
	c := p.colors()

	bg := widget.ColorTransparent
	switch {
	case state.Pressed:
		bg = c.PressedBg
	case state.Hovered:
		bg = c.HoverBg
	case state.Active:
		bg = c.ActiveBg
	}
	if !bg.IsTransparent() {
		canvas.DrawRoundRect(state.Bounds, bg, radiiOf(p.Theme).L)
	}

	fg := c.Fg
	if state.Active {
		fg = c.ActiveFg
	}

	iconBounds := stripeButtonIconBounds(state.Bounds, state.ShowLabel)
	icon.Draw(canvas, state.Icon, iconBounds, fg)

	if state.ShowLabel && state.Label != "" {
		canvas.PushClip(state.Bounds)
		textBounds := stripeButtonTextBounds(state.Bounds, iconBounds)
		canvas.DrawText(state.Label, textBounds, p.Theme.FontSize(stripeLabelFontSize), fg, false, widget.TextAlignCenter)
		canvas.PopClip()
	}
}

// stripeColors holds the resolved Tasteful stripe colors.
type stripeColors struct {
	Bg        widget.Color
	HoverBg   widget.Color
	PressedBg widget.Color
	ActiveBg  widget.Color
	Fg        widget.Color
	ActiveFg  widget.Color
}

func (p StripePainter) colors() stripeColors {
	if p.Theme == nil {
		return defaultStripeColors
	}
	c := p.Theme.Colors
	return stripeColors{
		Bg:        c.Surface,
		HoverBg:   c.Text.WithAlpha(OpacityHover),
		PressedBg: c.Text.WithAlpha(OpacityPressed),
		ActiveBg:  c.Accent.WithAlpha(OpacitySelected),
		Fg:        c.TextSecondary,
		ActiveFg:  c.Accent,
	}
}

// stripeButtonIconBounds calculates the icon bounds within a button.
func stripeButtonIconBounds(btnBounds geometry.Rect, showLabel bool) geometry.Rect {
	if showLabel {
		centerX := btnBounds.Min.X + btnBounds.Width()/2
		y := btnBounds.Min.Y + stripeIconPaddingLabel
		x := float32(int(centerX - stripeIconSize/2))
		y = float32(int(y))
		return geometry.NewRect(x, y, stripeIconSize, stripeIconSize)
	}
	centerX := btnBounds.Min.X + btnBounds.Width()/2
	centerY := btnBounds.Min.Y + btnBounds.Height()/2
	x := float32(int(centerX - stripeIconSize/2))
	y := float32(int(centerY - stripeIconSize/2))
	return geometry.NewRect(x, y, stripeIconSize, stripeIconSize)
}

// stripeButtonTextBounds calculates text bounds below the icon.
func stripeButtonTextBounds(btnBounds geometry.Rect, iconRect geometry.Rect) geometry.Rect {
	y := iconRect.Max.Y + stripeIconTextGap
	return geometry.NewRect(
		btnBounds.Min.X+stripeTextPaddingH,
		y,
		btnBounds.Width()-stripeTextPaddingH*2,
		btnBounds.Max.Y-y,
	)
}

// Tasteful stripe constants.
const (
	stripeIconSize         float32 = 20
	stripeIconPaddingLabel float32 = SpaceXS
	stripeIconTextGap      float32 = SpaceXS
	stripeLabelFontSize    float32 = SizeHint
	stripeTextPaddingH     float32 = SpaceXSM
)

// defaultStripeColors holds the default Tasteful stripe colors.
var defaultStripeColors = stripeColors{
	Bg:        Light().Surface,
	HoverBg:   Light().Text.WithAlpha(OpacityHover),
	PressedBg: Light().Text.WithAlpha(OpacityPressed),
	ActiveBg:  accentColor().WithAlpha(OpacitySelected),
	Fg:        Light().TextSecondary,
	ActiveFg:  accentColor(),
}

// Compile-time check.
var _ stripe.Painter = StripePainter{}
