package component

import (
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// colorFade animates a painter-level colour towards a target over
// [tasteful.MotionFast] with [tasteful.SmoothStep]. It is used by [NavItem]
// and [SectionList] rows.
//
// It snaps to the target on its first resolution and whenever the theme is
// reduced-motion, so:
//
//   - a freshly built widget renders directly at its settled colour and never
//     animates from zero (the main app rebuilds its tree on every state change,
//     so a new widget must appear in its final state), and
//   - a state change within the widget's lifetime fades in/out, and a
//     reduced-motion theme jumps straight to the end colour.
//
// When a [MotionState] is supplied (via the owning widget's motion option), the
// fade is stored under a stable key in that state instead of in the widget, so
// a tree rebuild that re-creates the widget picks the transition up where it
// left off and continues it instead of starting settled. Without a state the
// fade is widget-local and behaves as it always has.
//
// resolve returns true only while the fade is still running, so the caller can
// stop scheduling animation frames once it settles.
type colorFade struct {
	theme *tasteful.Theme
	state *MotionState // nil => widget-local fade (backward compatible)
	key   string       // stable key into state, used when state != nil

	local motionEntry // holds the fade when state == nil
	e     *motionEntry
}

// lookup resolves the entry this fade reads and writes, creating/marking it in
// the state when one is configured, or falling back to the widget-local entry.
func (f *colorFade) lookup() *motionEntry {
	if f.e != nil {
		return f.e
	}
	if f.state != nil {
		f.e = f.state.Entry(f.key)
		f.e.kind = motionColor
	} else {
		f.local.kind = motionColor
		f.e = &f.local
	}
	return f.e
}

// current returns the colour to draw this frame.
func (f *colorFade) current() widget.Color { return f.lookup().fade.curr }

// resolve eases the fade toward target. It returns true when another frame is
// still needed (the fade is still running).
func (f *colorFade) resolve(ctx widget.Context, target widget.Color) bool {
	e := f.lookup()
	return resolveFade(&e.fade, f.theme, ctx, target)
}
