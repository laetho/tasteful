package component

import (
	"github.com/gogpu/ui/core/chip"

	"github.com/laetho/tasteful/theme"
)

// Chip creates a chip styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful ChipPainter is installed as the default; a PainterOpt in
// opts overrides it.
func Chip(theme *tasteful.Theme, opts ...chip.Option) *chip.Widget {
	painter := tasteful.ChipPainter{Theme: theme}
	opts = append([]chip.Option{chip.PainterOpt(painter)}, opts...)
	return chip.New(opts...)
}
