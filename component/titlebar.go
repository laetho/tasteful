package component

import (
	"github.com/gogpu/ui/core/titlebar"

	"github.com/laetho/tasteful/theme"
)

// TitleBar creates a title bar styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful TitleBarPainter is installed as the default; a PainterOpt in
// opts overrides it.
func TitleBar(theme *tasteful.Theme, opts ...titlebar.Option) *titlebar.Widget {
	painter := tasteful.TitleBarPainter{Theme: theme}
	opts = append([]titlebar.Option{titlebar.PainterOpt(painter)}, opts...)
	return titlebar.New(opts...)
}
