package component

import (
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful/theme"
)

// ScrollView creates a scroll view styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful ScrollViewPainter is installed as the default; a PainterOpt in
// opts overrides it.
func ScrollView(theme *tasteful.Theme, content widget.Widget, opts ...scrollview.Option) *scrollview.Widget {
	painter := tasteful.ScrollViewPainter{Theme: theme}
	opts = append([]scrollview.Option{scrollview.PainterOpt(painter)}, opts...)
	return scrollview.New(content, opts...)
}
