package component

import (
	"github.com/gogpu/ui/core/tabview"

	"github.com/laetho/tasteful/theme"
)

// TabView creates a tab view styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful TabViewPainter is installed as the default; a PainterOpt in
// opts overrides it.
func TabView(theme *tasteful.Theme, tabs []tabview.Tab, opts ...tabview.Option) *tabview.Widget {
	painter := tasteful.TabViewPainter{Theme: theme}
	opts = append([]tabview.Option{tabview.PainterOpt(painter)}, opts...)
	return tabview.New(tabs, opts...)
}
