package component

import (
	"github.com/gogpu/ui/core/menu"

	"github.com/laetho/tasteful/theme"
)

// MenuBar creates a menu bar styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful MenuPainter is installed as the default; a PainterOpt in
// opts overrides it.
func MenuBar(theme *tasteful.Theme, menus []menu.TopMenu, opts ...menu.BarOption) *menu.Bar {
	painter := tasteful.MenuPainter{Theme: theme}
	opts = append([]menu.BarOption{menu.PainterOpt(painter)}, opts...)
	return menu.NewBar(menus, opts...)
}
