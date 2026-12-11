package component

import (
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// ParagraphOption configures a [Paragraph].
type ParagraphOption func(*paragraphConfig)

// paragraphConfig holds the resolved paragraph settings.
type paragraphConfig struct {
	size      float32
	color     widget.Color
	hasColor  bool
	secondary bool
	bold      bool
}

// ParagraphSize sets the font size (default [tasteful.BodySize], 13sp).
func ParagraphSize(v float32) ParagraphOption {
	return func(c *paragraphConfig) { c.size = v }
}

// ParagraphColor sets the text color explicitly. It overrides the theme
// default ([ColorScheme.Text]) and [ParagraphSecondary].
func ParagraphColor(c widget.Color) ParagraphOption {
	return func(p *paragraphConfig) { p.color = c; p.hasColor = true }
}

// ParagraphSecondary renders the text in the muted secondary colour
// ([ColorScheme.TextSecondary]).
func ParagraphSecondary() ParagraphOption {
	return func(c *paragraphConfig) { c.secondary = true }
}

// ParagraphBold renders the text with the bold weight.
func ParagraphBold() ParagraphOption {
	return func(c *paragraphConfig) { c.bold = true }
}

// Paragraph renders inline text that wraps at word boundaries. Unlike
// [github.com/gogpu/ui/primitives].Text, which draws a single line and lets
// long content clip, a Paragraph measures and draws every wrapped line, so it
// grows in height instead of overflowing at narrow widths.
//
//	component.Paragraph(theme, "A long description that wraps.",
//		component.ParagraphSecondary(),
//	)
//
// theme may be nil to use the default (light) Tasteful palette.
func Paragraph(theme *tasteful.Theme, text string, opts ...ParagraphOption) widget.Widget {
	cs := colorsOf(theme)
	cfg := paragraphConfig{size: tasteful.BodySize}
	for _, opt := range opts {
		opt(&cfg)
	}
	cfg.size = theme.FontSize(cfg.size)
	color := cs.Text
	if cfg.secondary {
		color = cs.TextSecondary
	}
	if cfg.hasColor {
		color = cfg.color
	}
	return tasteful.RichText([]tasteful.Run{{
		Text:     text,
		Color:    color,
		HasColor: true,
	}}, theme, cfg.size, cfg.bold)
}
