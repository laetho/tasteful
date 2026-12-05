package component

import (
	"github.com/gogpu/ui/core/docking"

	"github.com/laetho/tasteful/theme"
)

// DockingHost creates a docking host styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful DockingPainter is installed as the default; a PainterOpt in
// opts overrides it.
func DockingHost(theme *tasteful.Theme, opts ...docking.HostOption) *docking.Host {
	painter := tasteful.DockingPainter{Theme: theme}
	opts = append([]docking.HostOption{docking.PainterOpt(painter)}, opts...)
	return docking.NewHost(opts...)
}
