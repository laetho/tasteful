package component

import (
	"github.com/gogpu/ui/core/toolbar"

	"github.com/laetho/tasteful/theme"
)

// Toolbar creates a toolbar styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful ToolbarPainter is installed as the default; a PainterOpt in
// opts overrides it.
func Toolbar(theme *tasteful.Theme, opts ...toolbar.Option) *toolbar.Widget {
	painter := tasteful.ToolbarPainter{Theme: theme}
	opts = append([]toolbar.Option{toolbar.PainterOpt(painter)}, opts...)
	return toolbar.New(opts...)
}
