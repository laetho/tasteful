package component

import (
	"github.com/gogpu/ui/core/collapsible"

	"github.com/laetho/tasteful/theme"
)

// Collapsible creates a collapsible section styled with the Tasteful design
// language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful CollapsiblePainter is installed as the default; a PainterOpt in
// opts overrides it.
func Collapsible(theme *tasteful.Theme, opts ...collapsible.Option) *collapsible.Widget {
	painter := tasteful.CollapsiblePainter{Theme: theme}
	opts = append([]collapsible.Option{collapsible.PainterOpt(painter)}, opts...)
	return collapsible.New(opts...)
}
