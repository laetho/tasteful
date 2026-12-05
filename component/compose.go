// Composition widgets.
//
// The components in these files are built from primitives and simple custom
// widgets rather than from a gogpu/ui core widget. gogpu/ui has no core
// widget for a divider, card, alert, tag, skeleton, link, or breadcrumbs, so
// there is nothing to paint; this package composes them from the Tasteful tokens
// instead.

package component

import "github.com/laetho/tasteful/theme"

// colorsOf returns the theme's color scheme, falling back to the light
// palette when theme is nil (matching the painter constructors).
func colorsOf(theme *tasteful.Theme) tasteful.ColorScheme {
	if theme == nil {
		return tasteful.Light()
	}
	return theme.Colors
}

// cardRadius is the Tasteful corner radius for cards.
func cardRadius() float32 { return tasteful.Radii().M }

// pillRadius is the Tasteful "fully rounded" radius used for pills and tags.
func pillRadius() float32 { return tasteful.Radii().Full }
