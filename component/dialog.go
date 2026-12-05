package component

import (
	"github.com/gogpu/ui/core/dialog"

	"github.com/laetho/tasteful/theme"
)

// Dialog creates a dialog styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful DialogPainter is installed as the default; a PainterOpt in
// opts overrides it.
func Dialog(theme *tasteful.Theme, opts ...dialog.Option) *dialog.Widget {
	painter := tasteful.DialogPainter{Theme: theme}
	opts = append([]dialog.Option{dialog.PainterOpt(painter)}, opts...)
	return dialog.New(opts...)
}
