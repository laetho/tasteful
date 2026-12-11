package component

import (
	"testing"

	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// sliderTestApp runs the given root in a test window and returns the app.
func sliderTestApp(t *testing.T, root widget.Widget, w, h int) *app.App {
	t.Helper()
	return runApp(t, root, w, h)
}

// windowOriginOf walks the parent chain summing each node's Bounds.Min to
// recover a widget's top-left in window coordinates. This is what the platform
// supplies as the frame for the events the app dispatches.
func windowOriginOf(w widget.Widget) geometry.Point {
	var acc geometry.Point
	for p := w; p != nil; {
		if bs, ok := p.(interface{ Bounds() geometry.Rect }); ok {
			acc = acc.Add(bs.Bounds().Min)
		}
		pp, ok := p.(interface{ Parent() widget.Widget })
		if !ok {
			break
		}
		p = pp.Parent()
	}
	return acc
}

// pressDragRelease drives a real pointer sequence in window coordinates: press
// at from, a series of moves to to, then release at to.
func pressDragRelease(a *app.App, from, to geometry.Point) {
	a.HandleEvent(event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, from, from, event.ModNone))
	mid := from
	for i := 1; i <= 4; i++ {
		mid = geometry.Pt(from.X+(to.X-from.X)*float32(i)/4, from.Y+(to.Y-from.Y)*float32(i)/4)
		a.HandleEvent(event.NewMouseEvent(event.MouseMove, event.ButtonNone, event.ButtonStateLeft, mid, mid, event.ModNone))
	}
	a.HandleEvent(event.NewMouseEvent(event.MouseMove, event.ButtonNone, event.ButtonStateLeft, to, to, event.ModNone))
	a.HandleEvent(event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, to, to, event.ModNone))
}

// thumbWindow returns the window-space point of the painted thumb centre for a
// value, plus the widget's window height, using the painter's track geometry.
func thumbWindow(w widget.Widget, min, max, value float32) (geometry.Point, float32) {
	bounds := boundsOf(w)
	origin := windowOriginOf(w)
	r := tasteful.SliderPainter{}.SliderThumbRadius()
	trackW := bounds.Width() - 2*r
	progress := (value - min) / (max - min)
	return geometry.Pt(origin.X+r+progress*trackW, origin.Y+bounds.Height()/2), bounds.Height()
}

// sliderCard builds the showcase card shape: a titled, padded box containing a
// slider, wrapped in a padded outer box so the slider is offset from the window
// origin exactly as it is in the demo's content() tree.
func sliderCard(theme *tasteful.Theme, s widget.Widget) widget.Widget {
	return primitives.Box(
		primitives.Box(
			primitives.Text("Slider").FontSize(14).Bold(),
			s,
		).Padding(16).Gap(12),
	).Padding(24)
}

// TestSliderWidgetExportsCoreMethods verifies the returned *SliderWidget keeps
// the core *slider.Widget reachable: its own methods are promoted, and the
// embedded widget is directly accessible, so no core API is lost by wrapping.
func TestSliderWidgetExportsCoreMethods(t *testing.T) {
	s := Slider(tasteful.New(), slider.Min(0), slider.Max(100), slider.Value(60))
	if s.Widget == nil {
		t.Fatal("embedded *slider.Widget is nil")
	}
	if !s.IsFocusable() {
		t.Fatal("core IsFocusable() not reachable through the wrapper")
	}
	if s.Children() != nil {
		t.Fatal("core Children() should be a leaf (nil)")
	}
	// A fluent core method returns and operates on the embedded widget.
	if got := s.Padding(0); got != s.Widget {
		t.Fatalf("core fluent method returned %p, want the embedded widget %p", got, s.Widget)
	}
}

// TestSliderDragFollowsPointerIsolated: the slider as the app root (window
// origin == local origin) tracks the pointer through a press→drag→release.
func TestSliderDragFollowsPointerIsolated(t *testing.T) {
	sig := state.NewSignal[float32](60)
	s := Slider(tasteful.New(), slider.ValueSignal(sig), slider.Min(0), slider.Max(100))
	a := sliderTestApp(t, s, 400, 100)

	from, _ := thumbWindow(s, 0, 100, sig.Get())
	to, _ := thumbWindow(s, 0, 100, 80)
	pressDragRelease(a, from, to)

	if got := sig.Get(); got < 79 || got > 81 {
		t.Fatalf("isolated drag: value = %v, want ~80", got)
	}
}

// TestSliderDragFollowsPointerNested reproduces the showcase: the slider sits
// inside a padded card inside rows inside a ScrollView, so its own bounds are
// offset from the window origin. Dragging must still set the value that
// corresponds to the painted thumb position.
func TestSliderDragFollowsPointerNested(t *testing.T) {
	sig := state.NewSignal[float32](60)
	s := Slider(tasteful.New(), slider.ValueSignal(sig), slider.Min(0), slider.Max(100))
	root := sliderCard(tasteful.New(), s)
	a := sliderTestApp(t, root, 400, 200)

	bounds := boundsOf(s)
	if bounds.Min.X == 0 && bounds.Min.Y == 0 {
		t.Fatalf("nested slider has no offset from the window origin: %v", bounds)
	}

	from, _ := thumbWindow(s, 0, 100, sig.Get())
	to, _ := thumbWindow(s, 0, 100, 80)
	pressDragRelease(a, from, to)

	if got := sig.Get(); got < 79 || got > 81 {
		t.Fatalf("nested drag: value = %v, want ~80 (bounds %v)", got, bounds)
	}
}

// TestSliderClickSelectsTrackValue: a click on the track away from the thumb
// selects the value under the pointer, even when the slider is nested.
func TestSliderClickSelectsTrackValue(t *testing.T) {
	sig := state.NewSignal[float32](60)
	s := Slider(tasteful.New(), slider.ValueSignal(sig), slider.Min(0), slider.Max(100))
	root := sliderCard(tasteful.New(), s)
	a := sliderTestApp(t, root, 400, 200)

	at, _ := thumbWindow(s, 0, 100, 30)
	click(a, at)

	if got := sig.Get(); got < 29 || got > 31 {
		t.Fatalf("click on track: value = %v, want ~30", got)
	}
}
