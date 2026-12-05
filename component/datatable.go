package component

import (
	"github.com/gogpu/ui/core/datatable"

	"github.com/laetho/tasteful/theme"
)

// DataTable creates a data table styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful DataTablePainter is installed as the default; a PainterOpt in
// opts overrides it.
func DataTable(theme *tasteful.Theme, opts ...datatable.Option) *datatable.Widget {
	painter := tasteful.DataTablePainter{Theme: theme}
	opts = append([]datatable.Option{datatable.PainterOpt(painter)}, opts...)
	return datatable.New(opts...)
}
