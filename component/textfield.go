package component

import (
	"github.com/gogpu/ui/core/textfield"

	"github.com/laetho/tasteful/theme"
)

// TextField creates a text field styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful TextFieldPainter is installed as the default; a PainterOpt in
// opts overrides it.
func TextField(theme *tasteful.Theme, opts ...textfield.Option) *textfield.Widget {
	painter := tasteful.TextFieldPainter{Theme: theme}
	opts = append([]textfield.Option{textfield.PainterOpt(painter)}, opts...)
	return textfield.New(opts...)
}
