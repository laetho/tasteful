// Package tasteful provides the Tasteful design language as a gogpu/ui
// theme and component painters.
//
// Tasteful is a compact desktop-app design language. Its look
// is defined by a fixed token palette — an Oxide-neutral base with the
// Dramasearch green accent (#1F5F4A light / #8FD3B8 dark), near-neutral
// surfaces, subtle dividers, and a compact 13px Assistant type scale —
// rather than a seed-derived scheme.
//
// # Usage
//
// Create a theme and pass it to the app:
//
//	import "github.com/laetho/tasteful"
//
//	uiApp := app.New(app.WithTheme(tasteful.New().AsTheme()))
//
// Or use the theme's painter directly on a button:
//
//	btn := button.New(
//	    button.TextOpt("Submit"),
//	    button.VariantOpt(button.Filled),
//	    button.PainterOpt(tasteful.ButtonPainter{Theme: tasteful.New()}),
//	)
//
// # Tokens
//
// [ColorScheme] exposes every Tasteful token as a semantic role. Use
// [Light] and [Dark] for the pre-configured schemes, or [New] / [NewDark]
// for a ready-to-use [Theme]. [Theme.AsTheme] maps the tokens onto the
// generic [theme.Theme] for use with the shared theme system.
package tasteful
