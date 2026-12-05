package component

import (
	"github.com/gogpu/ui/core/popover"

	"github.com/laetho/tasteful/theme"
)

// Popover creates a popover styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful PopoverPainter is installed as the default; a PainterOpt in
// opts overrides it.
func Popover(theme *tasteful.Theme, opts ...popover.Option) *popover.Popover {
	painter := tasteful.PopoverPainter{Theme: theme}
	opts = append([]popover.Option{popover.PainterOpt(painter)}, opts...)
	return popover.NewPopover(opts...)
}

// Tooltip creates a tooltip styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful PopoverPainter is installed as the default; a PainterOpt in
// opts overrides it.
func Tooltip(theme *tasteful.Theme, opts ...popover.Option) *popover.Tooltip {
	painter := tasteful.PopoverPainter{Theme: theme}
	opts = append([]popover.Option{popover.PainterOpt(painter)}, opts...)
	return popover.NewTooltip(opts...)
}
