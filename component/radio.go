package component

import (
	"github.com/gogpu/ui/core/radio"

	"github.com/laetho/tasteful/theme"
)

// RadioGroup creates a radio group styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful RadioPainter is installed as the default; a GroupPainter in
// opts overrides it.
func RadioGroup(theme *tasteful.Theme, opts ...radio.GroupOption) *radio.Group {
	painter := tasteful.RadioPainter{Theme: theme}
	opts = append([]radio.GroupOption{radio.GroupPainter(painter)}, opts...)
	return radio.NewGroup(opts...)
}
