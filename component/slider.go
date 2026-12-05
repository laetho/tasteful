package component

import (
	"github.com/gogpu/ui/core/slider"

	"github.com/laetho/tasteful/theme"
)

// Slider creates a slider styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful SliderPainter is installed as the default; a PainterOpt in
// opts overrides it.
func Slider(theme *tasteful.Theme, opts ...slider.Option) *slider.Widget {
	painter := tasteful.SliderPainter{Theme: theme}
	opts = append([]slider.Option{slider.PainterOpt(painter)}, opts...)
	return slider.New(opts...)
}
