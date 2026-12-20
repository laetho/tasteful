package tasteful

import (
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/widget"
)

// defaultLeadingIconSize is the edge length, in logical pixels, drawn when a
// leading icon is present but the caller did not request a specific size.
const defaultLeadingIconSize float32 = 16

// leadingIconGap is the gap between a leading icon and the label.
const leadingIconGap float32 = SpaceS

// ButtonPainter renders buttons using the Tasteful design tokens.
//
// It maps button variants (Filled, Outlined, TextOnly, Tonal) to the
// Tasteful color scheme and applies the appropriate interaction feedback.
// Buttons use the accent violet for filled/primary, a subtle selected tint
// for tonal, and a 6px radius to keep the compact desktop-app look.
//
// A [LeadingIcon] draws a vector glyph in the button's leading gutter and
// shifts the label to be left-aligned after it, which is how selectable rows
// (nav/list items) read in Open WebUI-style UIs. [AlignSet]/[Align] override
// the label alignment (default: centered).
//
// When [Danger] is set the button is rendered with the destructive (danger)
// palette: the label (and its hover tint) uses the theme's Danger colour for
// the text variants, and the danger colour is the filled background for
// Filled/Tonal. Use it for destructive actions such as Delete.
//
// If Theme is nil, ButtonPainter falls back to the default Tasteful palette.
type ButtonPainter struct {
	Theme *Theme // nil uses the default Tasteful fallback

	// LeadingIcon, when non-nil, is drawn at the left of the button before the
	// label; the label becomes left-aligned. IconSize sets its edge length
	// (0 means defaultLeadingIconSize).
	LeadingIcon *icon.IconData
	IconSize    float32

	// Content layout: when AlignSet is true the label is drawn with Align;
	// otherwise it stays centered (the historical default).
	AlignSet bool
	Align    widget.TextAlign

	// Danger renders the button with the destructive colour palette (see the
	// type comment). It is the documented way to draw a Delete/destructive
	// action distinctly from a normal button.
	Danger bool

	// IconOnly marks a button that shows only its LeadingIcon. Its padding
	// grows by half the icon on each side, so the button measures to the icon
	// plus the size's padding and its hover highlight frames the icon.
	IconOnly bool
}

// WithIconOnly returns a copy of the painter for an icon-only button (see
// IconOnly). It needs a leading icon (WithLeadingIcon).
func (p ButtonPainter) WithIconOnly() ButtonPainter {
	p.IconOnly = true
	return p
}

// iconSize is the leading icon's edge length.
func (p ButtonPainter) iconSize() float32 {
	if p.IconSize > 0 {
		return p.IconSize
	}
	return defaultLeadingIconSize
}

// WithDanger returns a copy of the painter with the destructive (danger)
// palette enabled, for actions like Delete.
func (p ButtonPainter) WithDanger() ButtonPainter {
	p.Danger = true
	return p
}

// WithLeadingIcon returns a copy of the painter with a leading icon. Setting an
// icon also left-aligns the label (a leading glyph implies a row layout), so
// callers building selectable rows do not need to set the alignment separately.
func (p ButtonPainter) WithLeadingIcon(data icon.IconData, size float32) ButtonPainter {
	p.LeadingIcon = &data
	p.IconSize = size
	p.AlignSet = true
	p.Align = widget.TextAlignLeft
	return p
}

// WithContentAlign returns a copy of the painter with an explicit label
// alignment. It is ignored when a leading icon is present unless it is left.
func (p ButtonPainter) WithContentAlign(align widget.TextAlign) ButtonPainter {
	p.AlignSet = true
	p.Align = align
	return p
}

// resolveColors returns the ButtonColorScheme derived from the painter's Theme.
// If Theme is nil, it returns the default Tasteful color scheme.
func (p ButtonPainter) resolveColors() button.ButtonColorScheme {
	if p.Theme == nil {
		return defaultColors
	}
	c := p.Theme.Colors
	scheme := button.ButtonColorScheme{
		FilledBg:       c.Accent,
		FilledFg:       c.AccentText,
		OutlinedBorder: c.InputBorder,
		TextBgHover:    c.Accent.WithAlpha(OpacityHover),
		TonalBg:        c.RowSelected,
		TonalFg:        c.RowSelectedText,
		Primary:        c.Accent,
		DisabledBg:     c.Text.WithAlpha(OpacityDisabledBg),
		DisabledFg:     c.Text.WithAlpha(OpacityDisabledFg),
		FocusRing:      c.Accent.WithAlpha(OpacityFocusRing),
	}
	if p.Danger {
		scheme.FilledBg = c.Danger
		scheme.FilledFg = c.DangerBg // text on the danger fill uses the tinted bg for a readable contrast
		scheme.TextBgHover = c.DangerBg
		scheme.Primary = c.Danger
		scheme.FocusRing = c.Danger.WithAlpha(OpacityFocusRing)
	}
	return scheme
}

// PaintButton renders a button according to the Tasteful design language.
func (p ButtonPainter) PaintButton(canvas widget.Canvas, state button.PaintState) {
	if state.Bounds.IsEmpty() {
		return
	}

	radius := radiiOf(p.Theme).S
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
			canvas.DrawRoundRect(state.Bounds, colors.Primary.WithAlpha(OpacityHover), radius)
		}
		canvas.StrokeRoundRect(state.Bounds, bg, radius, outlineStrokeWidth)
	case button.TextOnly:
		if state.Hovered || state.Pressed {
			canvas.DrawRoundRect(state.Bounds, bg, radius)
		}
	}

	// Compute the label bounds and alignment. A leading icon occupies the
	// leading gutter and left-aligns the label; otherwise the label spans the
	// full bounds (centered unless an explicit content alignment is set).
	fontSize := p.fontSize(state.Size)
	bold := state.Variant == button.Filled
	labelBounds := state.Bounds
	align := widget.TextAlignCenter
	if p.AlignSet {
		align = p.Align
	}
	if p.LeadingIcon != nil && (p.IconOnly || state.Text == "") {
		// No label: centre the icon, so it sits inside the hover highlight
		// whatever width the button was given.
		size := p.iconSize()
		iconX := state.Bounds.Min.X + (state.Bounds.Width()-size)/2
		iconY := state.Bounds.Min.Y + (state.Bounds.Height()-size)/2
		icon.Draw(canvas, *p.LeadingIcon, geometry.NewRect(iconX, iconY, size, size), fg)
		if state.Focused && !disabled {
			drawFocusIndicator(canvas, state.Bounds, radius, colors)
		}
		return
	}
	if p.LeadingIcon != nil {
		size := p.iconSize()
		padX, _ := basePadding(state.Size)
		iconX := state.Bounds.Min.X + padX
		iconY := state.Bounds.Min.Y + (state.Bounds.Height()-size)/2
		icon.Draw(canvas, *p.LeadingIcon, geometry.NewRect(iconX, iconY, size, size), fg)
		remaining := state.Bounds.Width() - padX*2 - size - leadingIconGap
		if remaining < 0 {
			remaining = 0
		}
		labelBounds = geometry.NewRect(iconX+size+leadingIconGap, state.Bounds.Min.Y, remaining, state.Bounds.Height())
	}
	canvas.DrawText(state.Text, labelBounds, fontSize, fg, bold, align)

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
	ringBounds := bounds.Expand(FocusRingOffset)
	ringRadius := radius + FocusRingOffset
	canvas.StrokeRoundRect(ringBounds, colors.FocusRing, ringRadius, FocusRingWidth)
}

// fontSizeStep returns the Tasteful font-size token for a button size.
func fontSizeStep(s button.Size) float32 {
	switch s {
	case button.Small:
		return SizeSecondary
	case button.Large:
		return SizePanelTitle
	default:
		return SizeTitle
	}
}

// fontSize returns the theme-scaled font size for a button size, so the label
// follows the theme's [Theme.TextScale].
func (p ButtonPainter) fontSize(s button.Size) float32 {
	return p.Theme.FontSize(fontSizeStep(s))
}

// defaultColors holds the default Tasteful color scheme for buttons.
// Used as a fallback when no Theme is provided.
var defaultColors = button.ButtonColorScheme{
	FilledBg:       accentColor(), // accent
	FilledFg:       Light().AccentText,
	OutlinedBorder: Light().InputBorder,
	TextBgHover:    accentColor().WithAlpha(OpacityHover),
	TonalBg:        Light().RowSelected,
	TonalFg:        Light().RowSelectedText,
	Primary:        accentColor(),
	DisabledBg:     Light().Text.WithAlpha(OpacityDisabledBg),
	DisabledFg:     Light().Text.WithAlpha(OpacityDisabledFg),
	FocusRing:      accentColor().WithAlpha(OpacityFocusRing),
}

// Tasteful drawing constants.
const (
	outlineStrokeWidth  float32 = 1.5
	hoverLightenFactor  float32 = 0.1
	pressedDarkenFactor float32 = 0.15
)

// ButtonHeight returns the Tasteful height for the given button size.
//
// Small buttons use the standard [ControlHeight] (32). The medium default (40)
// and large (48) steps are the button's own sizes; the core controls (text
// field, dropdown) hold a fixed 48px height from the core widget, so changing
// them here would make buttons jump relative to the surrounding control.
func (ButtonPainter) ButtonHeight(size button.Size) float32 {
	switch size {
	case button.Small:
		return ControlHeight
	case button.Large:
		return 48
	default:
		return 40
	}
}

// ButtonPadding returns the Tasteful horizontal and vertical padding. An
// icon-only button's horizontal padding also holds half its icon, so the core
// button, which measures the label plus twice the padding, sizes it to fit.
func (p ButtonPainter) ButtonPadding(size button.Size) (float32, float32) {
	padX, padY := basePadding(size)
	if p.IconOnly && p.LeadingIcon != nil {
		padX += p.iconSize() / 2
	}
	return padX, padY
}

// basePadding is the size's padding around a label.
func basePadding(size button.Size) (float32, float32) {
	switch size {
	case button.Small:
		return SpaceSM, SpaceXSM
	case button.Large:
		return SpaceL, SpaceSM
	default:
		return SpaceM, SpaceS
	}
}

// ButtonFontSize returns the Tasteful font size for the given button size.
func (p ButtonPainter) ButtonFontSize(size button.Size) float32 {
	return p.fontSize(size)
}

// ButtonRadius returns the Tasteful default corner radius (S).
func (p ButtonPainter) ButtonRadius() float32 { return radiiOf(p.Theme).S }

// Compile-time checks.
var (
	_ button.Painter       = ButtonPainter{}
	_ button.LayoutMetrics = ButtonPainter{}
)
