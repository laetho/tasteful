package component

import (
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// Slider creates a slider styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful SliderPainter is installed as the default; a PainterOpt in
// opts overrides it.
//
// The returned *[SliderWidget] embeds the core [*slider.Widget], so every core
// method (Layout, Draw, Bounds, padding, focus, gestures, …) stays available.
// Its only override, SliderWidget.Event, corrects the coordinates of the events
// the gogpu/ui window delivers through pointer capture, until the upstream fix
// lands (see the draft at /tmp/opencode/gogpu-ui-drafts/slider-issue.md).
func Slider(theme *tasteful.Theme, opts ...slider.Option) *SliderWidget {
	painter := tasteful.SliderPainter{Theme: theme}
	opts = append([]slider.Option{slider.PainterOpt(painter)}, opts...)
	return &SliderWidget{Widget: slider.New(opts...)}
}

// SliderWidget wraps a core slider and corrects the coordinate frame of the
// events the window delivers through its pointer-capture path.
//
// gogpu/ui hands pointer-captured mouse events to the captured widget directly,
// bypassing the tree's per-container coordinate translation (app/window.go,
// ADR-031). Those events keep their window (screen) coordinates, but the core
// slider maps a pointer position to a value from its parent-local Bounds. A
// slider nested away from the window origin therefore computes drag values that
// are shifted by the widget's window offset — the thumb jumps under the pointer
// and dragging clamps to the wrong end.
//
// The wrapper re-projects every incoming mouse position from window space back
// to parent-local space using [Geometry]: window → parent = GlobalPosition -
// windowOrigin + Bounds.Min. This is the identity for normally routed events
// (which arrive already translated) and corrects the captured-drag ones. It
// then re-homes pointer capture on itself so every subsequent captured move
// flows through that same projection.
//
// Only Event differs from the embedded [*slider.Widget]; Layout, Draw, Bounds
// and the accessibility surface are inherited unchanged.
type SliderWidget struct {
	*slider.Widget
}

// Event re-projects mouse coordinates and delegates to the embedded core
// slider, then re-homes pointer capture so captured drags keep the corrected
// frame.
func (w *SliderWidget) Event(ctx widget.Context, e event.Event) bool {
	me, ok := e.(*event.MouseEvent)
	if !ok {
		return w.Widget.Event(ctx, e)
	}

	local := *me
	local.Position = me.GlobalPosition.Sub(w.windowOrigin()).Add(w.Bounds().Min)
	consumed := w.Widget.Event(ctx, &local)

	// The core slider captures itself in its press handler; re-home capture to
	// this wrapper so the window keeps delivering the drag here, where the
	// coordinate projection is applied. Only do this for a genuinely handled
	// left press (a disabled slider does not consume it and must not capture).
	if consumed && me.MouseType == event.MousePress && me.Button == event.ButtonLeft {
		if pc, ok := ctx.(widget.PointerCapturer); ok {
			pc.CapturePointer(w)
		}
	}
	return consumed
}

// windowOrigin reports the widget's top-left in window coordinates.
//
// It prefers the draw-computed ScreenOrigin (which folds in every ancestor
// transform, including scroll offsets) and falls back to summing each ancestor's
// parent-local Bounds.Min, which is what the pre-draw case (and test harness)
// needs.
func (w *SliderWidget) windowOrigin() geometry.Point {
	type originSource interface {
		IsScreenOriginValid() bool
		ScreenOrigin() geometry.Point
	}
	if os, ok := any(w).(originSource); ok && os.IsScreenOriginValid() {
		return os.ScreenOrigin()
	}

	var acc geometry.Point
	for p := widget.Widget(w); p != nil; {
		if bs, ok := p.(interface{ Bounds() geometry.Rect }); ok {
			acc = acc.Add(bs.Bounds().Min)
		}
		parent, ok := p.(interface{ Parent() widget.Widget })
		if !ok {
			break
		}
		p = parent.Parent()
	}
	return acc
}

// Compile-time checks.
var (
	_ widget.Widget = (*SliderWidget)(nil)
)
