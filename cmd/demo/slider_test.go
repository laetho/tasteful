//go:build !js

package main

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
	"github.com/laetho/tasteful/component"
)

// sliderTestWindow is a minimal window provider for the app pipeline.
type sliderTestWindow struct{ w, h int }

func (m *sliderTestWindow) Size() (int, int)     { return m.w, m.h }
func (m *sliderTestWindow) ScaleFactor() float64 { return 1 }
func (m *sliderTestWindow) RequestRedraw()       {}

func runSliderApp(t *testing.T, root widget.Widget, w, h int) *app.App {
	t.Helper()
	a := app.New(app.WithWindowProvider(&sliderTestWindow{w: w, h: h}))
	a.SetRoot(root)
	a.Window().Frame()
	return a
}

// windowOriginOf recovers a widget's window-space top-left by summing the
// parent chain's Bounds.Min, mirroring how the host translates events down to
// each container before the pointer-capture path takes over.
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

// sliderCardRoot builds the showcase container stack around a slider: a card
// inside a row inside the scrollable content column inside the HBox scaffold,
// exactly as buildUI lays it out.
func sliderCardRoot(theme *tasteful.Theme, s widget.Widget) widget.Widget {
	return primitives.HBox(
		primitives.Expanded(component.ScrollView(theme,
			primitives.Box(
				row(card(theme, "Slider", s)),
			).Padding(contentPadding).Gap(16).CrossAlign(primitives.CrossAxisStretch),
		)),
	).Background(theme.Colors.Background)
}

// TestDemoSliderDragFollowsPointer reproduces the reported bug through the
// showcase's real container tree: a slider nested in a card, a row, the
// scrollable content column and the HBox scaffold. A press on the thumb
// followed by a drag and release must set the value that corresponds to the
// painted thumb position.
func TestDemoSliderDragFollowsPointer(t *testing.T) {
	sig := state.NewSignal[float32](60)
	s := component.Slider(tasteful.New(), slider.ValueSignal(sig), slider.Min(0), slider.Max(100))
	root := sliderCardRoot(tasteful.New(), s)
	a := runSliderApp(t, root, canvasW, canvasH)

	bounds := boundsOf(s)
	origin := windowOriginOf(s)
	if origin.X == 0 && origin.Y == 0 {
		t.Fatalf("demo slider is not offset from the window origin: bounds %v", bounds)
	}

	r := tasteful.SliderPainter{}.SliderThumbRadius()
	trackW := bounds.Width() - 2*r
	centerY := origin.Y + bounds.Height()/2

	// Press at the thumb for the current value (60), then drag to value 80.
	from := geometry.Pt(origin.X+r+0.60*trackW, centerY)
	to := geometry.Pt(origin.X+r+0.80*trackW, centerY)
	a.HandleEvent(event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, from, from, event.ModNone))
	a.HandleEvent(event.NewMouseEvent(event.MouseMove, event.ButtonNone, event.ButtonStateLeft, to, to, event.ModNone))
	a.HandleEvent(event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, to, to, event.ModNone))

	if got := sig.Get(); got < 79 || got > 81 {
		t.Fatalf("demo drag: value = %v, want ~80 (origin %v, track %v)", got, origin, trackW)
	}
}

func boundsOf(w widget.Widget) geometry.Rect {
	return w.(interface{ Bounds() geometry.Rect }).Bounds()
}
