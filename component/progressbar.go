package component

import (
	"github.com/gogpu/ui/core/progressbar"

	"github.com/laetho/tasteful/theme"
)

// ProgressBar creates a linear progress bar styled with the Tasteful design
// language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful ProgressBarPainter is installed as the default; a PainterOpt in
// opts overrides it.
func ProgressBar(theme *tasteful.Theme, opts ...progressbar.Option) *progressbar.Widget {
	painter := tasteful.ProgressBarPainter{Theme: theme}
	opts = append([]progressbar.Option{progressbar.PainterOpt(painter)}, opts...)
	return progressbar.New(opts...)
}
