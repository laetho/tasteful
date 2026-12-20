// Composition widgets.
//
// The components in these files are built from primitives and simple custom
// widgets rather than from a gogpu/ui core widget. gogpu/ui has no core
// widget for a divider, card, alert, tag, skeleton, link, or breadcrumbs, so
// there is nothing to paint; this package composes them from the Tasteful tokens
// instead.

package component

import (
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// colorsOf returns the theme's color scheme, falling back to the light
// palette when theme is nil (matching the painter constructors).
func colorsOf(theme *tasteful.Theme) tasteful.ColorScheme {
	if theme == nil {
		return tasteful.Light()
	}
	return theme.Colors
}

// reducedMotion reports whether the theme disables animation. A nil theme
// is treated the same as a default theme (motion enabled).
func reducedMotion(theme *tasteful.Theme) bool {
	return motionOf(theme).Reduced
}

// motionOf returns the theme's motion, falling back to the Tasteful defaults
// for any field the theme left unset (a nil theme, or a zero/empty Motion).
func motionOf(theme *tasteful.Theme) tasteful.Motion {
	def := tasteful.DefaultMotion()
	if theme == nil {
		return def
	}
	m := theme.Motion
	if m.Fast <= 0 {
		m.Fast = def.Fast
	}
	if m.Medium <= 0 {
		m.Medium = def.Medium
	}
	if m.Loop <= 0 {
		m.Loop = def.Loop
	}
	if m.Standard == nil {
		m.Standard = def.Standard
	}
	if m.Enter == nil {
		m.Enter = def.Enter
	}
	if m.Exit == nil {
		m.Exit = def.Exit
	}
	return m
}

// cardRadius is the Tasteful corner radius for cards, from the theme.
func cardRadius(theme *tasteful.Theme) float32 { return theme.Radii().M }

// fieldMarkerGap is the horizontal gap between a field label and its required
// marker. It follows the theme's TextScale so the asterisk keeps a clear,
// proportional gap from the label's last glyph (via [tasteful.Theme.FontSize],
// which scales its argument by the theme's text size rather than treating it as
// a font size).
func fieldMarkerGap(theme *tasteful.Theme) float32 { return theme.FontSize(tasteful.SpaceXSM) }

// modalScrimDarkAlpha is the scrim alpha behind modal surfaces in dark themes.
// Dark content sits close to the dark window background, so the Backdrop
// token's alpha leaves covered content readable and it reads as live. It stays
// below 1 so the covered layout is faintly visible as a modal cue.
const modalScrimDarkAlpha = 0.65

// modalScrim is the colour drawn over content behind a modal surface (a Drawer
// panel or a Dialog): the theme's Backdrop in light themes and a stronger black
// in dark ones. The Backdrop token itself is left alone because popovers also
// use it for their shadow. A nil theme uses the light palette.
func modalScrim(theme *tasteful.Theme) widget.Color {
	if theme == nil {
		return tasteful.Light().Backdrop
	}
	if theme.IsDark() {
		return widget.RGBA(0, 0, 0, modalScrimDarkAlpha)
	}
	return theme.Colors.Backdrop
}

// pillRadius is the Tasteful "fully rounded" radius used for pills and tags,
// from the theme.
func pillRadius(theme *tasteful.Theme) float32 { return theme.Radii().Full }
