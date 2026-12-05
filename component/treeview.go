package component

import (
	"github.com/gogpu/ui/core/treeview"

	"github.com/laetho/tasteful/theme"
)

// TreeView creates a tree view styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful TreeViewPainter is installed as the default; a PainterOpt in
// opts overrides it.
func TreeView(theme *tasteful.Theme, opts ...treeview.Option) *treeview.Widget {
	painter := tasteful.TreeViewPainter{Theme: theme}
	opts = append([]treeview.Option{treeview.PainterOpt(painter)}, opts...)
	return treeview.New(opts...)
}
