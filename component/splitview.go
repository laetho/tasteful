package component

import (
	"github.com/gogpu/ui/core/splitview"

	"github.com/laetho/tasteful"
)

// SplitView creates a split view styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful SplitViewPainter is installed as the default; a PainterOpt in
// opts overrides it.
//
// NOTE: this wrapper is built on the gogpu core [splitview.Widget], which
// implements gesture.GestureAware and returns its DragRecognizer for ANY point
// inside the whole split, not just the divider. Because the window's gesture
// arena collects recognizers from every GestureAware widget whose bounds
// contain the press, a drag anywhere inside an outer SplitView can also drive
// it, even when the press is on a nested split's divider. Prefer [Panes] (and
// [PanelSplit], its two-pane wrapper) for an app shell: Panes is not
// GestureAware, so this whole-split-recognizer bug cannot occur.
func SplitView(theme *tasteful.Theme, opts ...splitview.Option) *splitview.Widget {
	painter := tasteful.SplitViewPainter{Theme: theme}
	opts = append([]splitview.Option{splitview.PainterOpt(painter)}, opts...)
	return splitview.New(opts...)
}
