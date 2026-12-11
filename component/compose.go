// Composition widgets.
//
// The components in these files are built from primitives and simple custom
// widgets rather than from a gogpu/ui core widget. gogpu/ui has no core
// widget for a divider, card, alert, tag, skeleton, link, or breadcrumbs, so
// there is nothing to paint; this package composes them from the Tasteful tokens
// instead.

package component

import "github.com/laetho/tasteful"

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

// pillRadius is the Tasteful "fully rounded" radius used for pills and tags,
// from the theme.
func pillRadius(theme *tasteful.Theme) float32 { return theme.Radii().Full }
