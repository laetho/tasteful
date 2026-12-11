package component

import (
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// colorFade animates a painter-level colour towards a target over
// [tasteful.MotionFast] with [tasteful.SmoothStep].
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
// resolve returns true only while the fade is still running, so the caller can
// stop scheduling animation frames once it settles.
type colorFade struct {
	theme    *tasteful.Theme
	curr     widget.Color // colour drawn this frame
	from     widget.Color // transition start
	to       widget.Color // transition end
	t        float32      // transition progress, 0..1
	resolved bool         // has the fade reached its target at least once?
}

// current returns the colour to draw this frame.
func (f *colorFade) current() widget.Color { return f.curr }

// resolve eases the fade toward target. It returns true when another frame is
// still needed (the fade is still running).
func (f *colorFade) resolve(ctx widget.Context, target widget.Color) bool {
	if !f.resolved {
		f.curr, f.from, f.to, f.t = target, target, target, 1
		f.resolved = true
		return false
	}
	if target == f.to {
		return f.advance(ctx)
	}
	if reducedMotion(f.theme) {
		f.curr, f.from, f.to, f.t = target, target, target, 1
		return false
	}
	f.from, f.to, f.t = f.curr, target, 0
	return f.advance(ctx)
}

// advance steps the fade by the frame delta and reports whether it is still
// running.
func (f *colorFade) advance(ctx widget.Context) bool {
	if f.t >= 1 {
		return false
	}
	dt := float32(ctx.DeltaTime().Seconds())
	if dt <= 0 {
		dt = 1.0 / 60.0
	}
	m := motionOf(f.theme)
	f.t += dt / float32(m.Fast.Seconds())
	if f.t >= 1 {
		f.t = 1
		f.curr = f.to
		return false
	}
	f.curr = f.from.Lerp(f.to, m.Standard(f.t))
	return true
}
