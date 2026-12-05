package component

import (
	"github.com/gogpu/ui/core/dropdown"

	"github.com/laetho/tasteful/theme"
)

// Dropdown creates a dropdown styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful DropdownPainter is installed as the default; a PainterOpt in
// opts overrides it.
func Dropdown(theme *tasteful.Theme, opts ...dropdown.Option) *dropdown.Widget {
	painter := tasteful.DropdownPainter{Theme: theme}
	opts = append([]dropdown.Option{dropdown.PainterOpt(painter)}, opts...)
	return dropdown.New(opts...)
}
