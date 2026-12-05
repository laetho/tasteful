package component

import (
	"github.com/gogpu/ui/core/gridview"

	"github.com/laetho/tasteful/theme"
)

// GridView creates a grid view styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful GridViewPainter is installed as the default; a PainterOpt in
// opts overrides it.
func GridView(theme *tasteful.Theme, opts ...gridview.Option) *gridview.Widget {
	painter := tasteful.GridViewPainter{Theme: theme}
	opts = append([]gridview.Option{gridview.PainterOpt(painter)}, opts...)
	return gridview.New(opts...)
}
