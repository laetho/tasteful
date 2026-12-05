package component

import (
	"github.com/gogpu/ui/core/splitview"

	"github.com/laetho/tasteful/theme"
)

// SplitView creates a split view styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful SplitViewPainter is installed as the default; a PainterOpt in
// opts overrides it.
func SplitView(theme *tasteful.Theme, opts ...splitview.Option) *splitview.Widget {
	painter := tasteful.SplitViewPainter{Theme: theme}
	opts = append([]splitview.Option{splitview.PainterOpt(painter)}, opts...)
	return splitview.New(opts...)
}
