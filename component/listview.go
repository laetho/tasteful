package component

import (
	"github.com/gogpu/ui/core/listview"

	"github.com/laetho/tasteful/theme"
)

// ListView creates a list view styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful ListViewPainter is installed as the default; a PainterOpt in
// opts overrides it.
func ListView(theme *tasteful.Theme, opts ...listview.Option) *listview.Widget {
	painter := tasteful.ListViewPainter{Theme: theme}
	opts = append([]listview.Option{listview.PainterOpt(painter)}, opts...)
	return listview.New(opts...)
}
