package component

import (
	"testing"

	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/gesture"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// --- Real-pointer-path helpers ------------------------------------------

// pointerDown builds a gesture.PointerEvent for a left-button press at (x, y)
// in window coordinates. PointerID 1 (mouse), intended to be fed to
// Window.HandlePointerEvent so the gesture arena AND the legacy mouse dispatch
// both run, reproducing the real input path.
func pointerDown(x, y float32) *gesture.PointerEvent {
	return &gesture.PointerEvent{
		Base:           event.NewBase(event.TypeMouse, event.ModNone),
		EventType:      gesture.PointerDown,
		PointerID:      1,
		PointerType:    gesture.PointerTypeMouse,
		Position:       geometry.Pt(x, y),
		GlobalPosition: geometry.Pt(x, y),
		Button:         event.ButtonLeft,
		Buttons:        event.ButtonStateLeft,
		Pressure:       0.5,
		ContactWidth:   1.0,
		ContactHeight:  1.0,
	}
}

func pointerMove(x, y float32) *gesture.PointerEvent {
	return &gesture.PointerEvent{
		Base:           event.NewBase(event.TypeMouse, event.ModNone),
		EventType:      gesture.PointerMove,
		PointerID:      1,
		PointerType:    gesture.PointerTypeMouse,
		Position:       geometry.Pt(x, y),
		GlobalPosition: geometry.Pt(x, y),
		Button:         event.ButtonNone,
		Buttons:        event.ButtonStateLeft, // left held during the drag
		Pressure:       0.5,
		ContactWidth:   1.0,
		ContactHeight:  1.0,
	}
}

func pointerUp(x, y float32) *gesture.PointerEvent {
	return &gesture.PointerEvent{
		Base:           event.NewBase(event.TypeMouse, event.ModNone),
		EventType:      gesture.PointerUp,
		PointerID:      1,
		PointerType:    gesture.PointerTypeMouse,
		Position:       geometry.Pt(x, y),
		GlobalPosition: geometry.Pt(x, y),
		Button:         event.ButtonLeft,
		Buttons:        0,
		Pressure:       0.0,
		ContactWidth:   1.0,
		ContactHeight:  1.0,
	}
}

// sendPointer feeds a sequence of pointer events through the real window
// pointer path (Window.HandlePointerEvent), so both the gesture arena and the
// legacy mouse dispatch run for each event.
func sendPointer(a *app.App, evs ...*gesture.PointerEvent) {
	w := a.Window()
	for _, ev := range evs {
		w.HandlePointerEvent(ev)
	}
}

// pointerApp builds an app with the Panes/PanelSplit widget as the root and
// frames once, so bounds and pane rects are computed.
func pointerApp(t *testing.T, root widget.Widget, w, h int) *app.App {
	t.Helper()
	a := app.New(app.WithWindowProvider(&testWindow{w: w, h: h}))
	a.SetRoot(root)
	a.Window().Frame()
	return a
}

// --- Panes unit tests ---------------------------------------------------

func paneBounds(w widget.Widget) geometry.Rect {
	return w.(interface{ Bounds() geometry.Rect }).Bounds()
}

func TestPanesThreePanesLayout(t *testing.T) {
	railW := state.NewSignal[float32](250)
	panelW := state.NewSignal[float32](200)
	p := Panes(tasteful.New(),
		Pane(fixedBox(1, 1), PaneSize(railW), PaneMin(220), PaneMax(600)),
		Pane(fixedBox(1, 1), PaneMin(360)), // flexible
		Pane(fixedBox(1, 1), PaneSize(panelW), PaneMin(100), PaneMax(400)),
	)
	p.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(1006, 600)))

	// track = 1006 - 2*6 = 994; sized = 250 + 200 = 450; flex = 544.
	want := []float32{250, 544, 200}
	for i, exp := range want {
		if got := p.PaneBounds(i).Width(); got < exp-0.1 || got > exp+0.1 {
			t.Fatalf("pane %d width = %v, want %v", i, got, exp)
		}
	}
}

func TestPanesConstraintPrecedence(t *testing.T) {
	railW := state.NewSignal[float32](300)
	panelW := state.NewSignal[float32](200)
	p := Panes(tasteful.New(),
		Pane(fixedBox(1, 1), PaneSize(railW), PaneMin(220)),
		Pane(fixedBox(1, 1), PaneMin(200)), // flexible
		Pane(fixedBox(1, 1), PaneSize(panelW), PaneMin(160)),
	)
	// track = 1006 - 12 = 994; sized = 500; flex = 494 (>= 200). No shrink.
	p.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(1006, 600)))
	if got := p.PaneBounds(1).Width(); got != 494 {
		t.Fatalf("flexible at wide = %v, want 494", got)
	}

	// Shrink track so flex would be 150 (< 200): sized panes shrink first.
	// track = 700 - 12 = 688; sized = 500; flex = 188 (< 200), deficit = 12.
	// Both sized have headroom (300-220=80, 200-160=40; total 120).
	// rail shrinks by 12*80/120 = 8 -> 292; panel shrinks by 12*40/120 = 4 -> 196.
	p.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(700, 600)))
	if got := p.PaneBounds(0).Width(); got != 292 {
		t.Fatalf("rail after precedence shrink = %v, want 292", got)
	}
	if got := p.PaneBounds(2).Width(); got != 196 {
		t.Fatalf("panel after precedence shrink = %v, want 196", got)
	}
	if got := p.PaneBounds(1).Width(); got != 200 {
		t.Fatalf("flexible after precedence = %v, want its 200 minimum", got)
	}
}

func TestPanesEachDividerIndependent(t *testing.T) {
	railW := state.NewSignal[float32](250)
	panelW := state.NewSignal[float32](200)
	left, right := fixedBox(1, 1), fixedBox(1, 1)
	p := Panes(tasteful.New(),
		Pane(left, PaneSize(railW), PaneMin(100)),
		Pane(fixedBox(1, 1), PaneMin(100)),
		Pane(right, PaneSize(panelW), PaneMin(100)),
	)
	a := pointerApp(t, p, 1206, 600)

	// Drag divider 0 (rail | flex) by +50: only the rail grows.
	// Divider 0 sits at railMax = 250; center 253. Move to 303 -> rail 300.
	sendPointer(a, pointerDown(253, 300), pointerMove(303, 300), pointerUp(303, 300))
	if got := railW.Get(); got != 300 {
		t.Fatalf("divider 0: rail = %v, want 300", got)
	}
	if got := panelW.Get(); got != 200 {
		t.Fatalf("divider 0: panel must stay 200, got %v", got)
	}

	// Drag divider 1 (flex | panel) by -40: only the panel shrinks.
	// After divider 0 moved, layout: rail 300, div 6, flex, div 6, panel 200.
	// Divider 1 left edge = 300 + 6 + flexWidth. flexWidth = 1206-12-500 = 694.
	// Divider 1 x range = [300+6+694, +6] -> divider rect left = 1000, center 1003.
	// Move left by 40: newSize = end - (pos+3). end = panelMax = 1206.
	// At pos=963: newSize = 1206 - 966 = 240.
	sendPointer(a, pointerDown(1003, 300), pointerMove(963, 300), pointerUp(963, 300))
	if got := panelW.Get(); got != 240 {
		t.Fatalf("divider 1: panel = %v, want 240", got)
	}
	if got := railW.Get(); got != 300 {
		t.Fatalf("divider 1: rail must stay 300, got %v", got)
	}
}

func TestPanesMaxClampsOnDragAndKeys(t *testing.T) {
	railW := state.NewSignal[float32](250)
	p := Panes(tasteful.New(),
		Pane(fixedBox(1, 1), PaneSize(railW), PaneMin(100), PaneMax(400)),
		Pane(fixedBox(1, 1), PaneMin(100)),
	)
	a := pointerApp(t, p, 1206, 600)

	// Drag divider 0 far right: rail clamps to its 400 max.
	sendPointer(a, pointerDown(253, 300), pointerMove(800, 300), pointerUp(800, 300))
	if got := railW.Get(); got != 400 {
		t.Fatalf("drag to max: rail = %v, want 400", got)
	}
}

func TestPanesMaxClampsOnDisplay(t *testing.T) {
	railW := state.NewSignal[float32](900)
	p := Panes(tasteful.New(),
		Pane(fixedBox(1, 1), PaneSize(railW), PaneMin(100), PaneMax(400)),
		Pane(fixedBox(1, 1), PaneMin(100)),
	)
	p.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(1206, 600)))
	if got := p.PaneBounds(0).Width(); got != 400 {
		t.Fatalf("display clamp: rail = %v, want 400", got)
	}
}

func TestPanesCollapseMotion(t *testing.T) {
	m := NewMotionState()
	railW := state.NewSignal[float32](250)
	collapsed := state.NewSignal[bool](false)
	p := Panes(tasteful.New(),
		Pane(fixedBox(1, 1), PaneSize(railW), PaneMin(64), PaneCollapsed(collapsed), PaneKey("rail")),
		Pane(fixedBox(1, 1), PaneMin(200)),
		PanesMotion(m),
	)
	p.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(1006, 600)))
	if got := p.PaneBounds(0).Width(); got != 250 {
		t.Fatalf("expanded rail = %v, want 250", got)
	}
	collapsed.Set(true)
	p.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(1006, 600)))
	// One frame: partway, not yet 0.
	if got := p.PaneBounds(0).Width(); got == 0 || got >= 250 {
		t.Fatalf("collapse anim = %v, want 0 < w < 250", got)
	}
	for i := 0; i < 200; i++ {
		p.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(1006, 600)))
	}
	if got := p.PaneBounds(0).Width(); got != 0 {
		t.Fatalf("collapsed rail = %v, want 0", got)
	}
}

func TestPanesVertical(t *testing.T) {
	topW := state.NewSignal[float32](200)
	p := Panes(tasteful.New(),
		Pane(fixedBox(1, 1), PaneSize(topW), PaneMin(100)),
		Pane(fixedBox(1, 1), PaneMin(100)),
		PanesVertical(),
	)
	p.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(600, 806)))
	// track = 806 - 6 = 800; top = 200; flex = 600.
	if got := p.PaneBounds(0).Height(); got != 200 {
		t.Fatalf("top pane height = %v, want 200", got)
	}
	if got := p.PaneBounds(1).Height(); got != 600 {
		t.Fatalf("flexible pane height = %v, want 600", got)
	}
}

// --- PanelSplit wrapper, real pointer path ------------------------------

func TestPanelSplitDragThroughPointerPath(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	a := pointerApp(t, p, 1006, 600)

	x := float32(250 + panelSplitDivider/2) // 253
	sendPointer(a, pointerDown(x, 300), pointerMove(x+100, 300), pointerUp(x+100, 300))
	if got := size.Get(); got < 349 || got > 351 {
		t.Fatalf("dragged size = %v, want ~350", got)
	}
}

func TestPanelSplitPressOffDividerDoesNothing(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	a := pointerApp(t, p, 1006, 600)

	// Press and drag INSIDE a pane (well away from the divider): the size must
	// not change.
	sendPointer(a, pointerDown(100, 300), pointerMove(160, 300), pointerUp(160, 300))
	if got := size.Get(); got != 250 {
		t.Fatalf("press off divider changed size to %v, want 250", got)
	}
}

func TestPanelSplitDragDoesNotMoveOuterSplit(t *testing.T) {
	// Outer Panes: rail (sized 300) + content (flexible). The content is a
	// PanelSplit. Dragging the PanelSplit's inner divider must NOT move the
	// outer rail. This is the regression the gesture-arena bug would cause:
	// an outer GestureAware split would join the arena for ANY press inside it.
	railW := state.NewSignal[float32](300)
	innerSize := state.NewSignal[float32](250)
	inner := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(innerSize), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	outer := Panes(tasteful.New(),
		Pane(fixedBox(1, 1), PaneSize(railW), PaneMin(200)),
		Pane(inner, PaneMin(200)),
	)
	a := pointerApp(t, outer, 1406, 600)
	// Layout: rail 300, div 6, flex = 1406-12-300 = 1094. Inner fills flex.
	// Inner: left sized 250, div 6, flex. Inner divider centre in window x =
	// 300 + 6 + 250 + 3 = 559. Drag it +100 px -> inner left pane = 350.
	sendPointer(a, pointerDown(559, 300), pointerMove(659, 300), pointerUp(659, 300))
	if got := innerSize.Get(); got < 349 || got > 351 {
		t.Fatalf("inner drag changed inner size to %v, want ~350", got)
	}
	if got := railW.Get(); got != 300 {
		t.Fatalf("inner drag moved the OUTER rail to %v, want 300 (bug!)", got)
	}
}

func TestPanelSplitKeyboardStillWorks(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	a := pointerApp(t, p, 1006, 600)
	a.Window().Context().RequestFocus(p)
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyRight, 0, event.ModNone))
	if got := size.Get(); got < 265 || got > 267 {
		t.Fatalf("Right -> size %v, want ~266", got)
	}
}

func TestPanelSplitDragClampsToMax(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMaxSize(400), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	a := pointerApp(t, p, 1206, 600)
	x := float32(250 + panelSplitDivider/2)
	sendPointer(a, pointerDown(x, 300), pointerMove(x+300, 300), pointerUp(x+300, 300))
	if got := size.Get(); got < 399 || got > 401 {
		t.Fatalf("dragged size = %v, want clamped to max 400", got)
	}
}

func TestPanelSplitCollapseAnimatesOnToggle(t *testing.T) {
	size := state.NewSignal[float32](250)
	collapsed := state.NewSignal[bool](false)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(200), PanelSplitMinSecond(100),
		PanelSplitCollapsed(collapsed))
	layoutSplit(p, 1006)
	if got := panePixel(p, 0); got != 250 {
		t.Fatalf("expanded first panel = %v, want 250", got)
	}
	collapsed.Set(true)
	layoutSplit(p, 1006)
	if got := panePixel(p, 0); got == 0 || got >= 250 {
		t.Fatalf("collapse anim = %v, want 0 < w < 250", got)
	}
	for i := 0; i < 200; i++ {
		layoutSplit(p, 1006)
	}
	if got := panePixel(p, 0); got != 0 {
		t.Fatalf("collapsed first panel = %v, want 0", got)
	}
}

func TestPanelSplitVerticalThroughPointerPath(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(100), PanelSplitMinSecond(100), PanelSplitVertical())
	a := pointerApp(t, p, 600, 1006)
	x := float32(250 + panelSplitDivider/2)
	sendPointer(a, pointerDown(300, x), pointerMove(300, x+80), pointerUp(300, x+80))
	if got := size.Get(); got < 329 || got > 331 {
		t.Fatalf("vertical drag size = %v, want ~330", got)
	}
}

// dragRecorder is a pane child that, like a scrollbar or a text selection, owns
// a drag from a press inside its bounds until the release, wherever that lands.
type dragRecorder struct {
	widget.WidgetBase
	pressed, released bool
	moves             int
}

func newDragRecorder() *dragRecorder {
	r := &dragRecorder{}
	r.SetVisible(true)
	r.SetEnabled(true)
	return r
}

func (r *dragRecorder) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	return c.Biggest()
}

func (r *dragRecorder) Draw(widget.Context, widget.Canvas) {}

func (r *dragRecorder) Event(_ widget.Context, e event.Event) bool {
	me, ok := e.(*event.MouseEvent)
	if !ok {
		return false
	}
	switch me.MouseType {
	case event.MousePress:
		if r.Bounds().Contains(me.Position) {
			r.pressed = true
			return true
		}
	case event.MouseMove:
		if r.pressed {
			r.moves++
			return true
		}
	case event.MouseRelease:
		if r.pressed {
			r.pressed, r.released = false, true
			return true
		}
	}
	return false
}

// TestPanesChildDragSurvivesLeavingItsPane checks a drag that starts inside a
// pane keeps receiving moves and its release after the pointer crosses into
// another pane, so a scrollbar or selection drag never gets stuck.
func TestPanesChildDragSurvivesLeavingItsPane(t *testing.T) {
	rec := newDragRecorder()
	size := state.NewSignal[float32](300)
	p := Panes(tasteful.New(),
		Pane(rec, PaneSize(size), PaneMin(100)),
		Pane(fixedBox(1, 1), PaneMin(100)),
	)
	a := pointerApp(t, p, 1000, 600)
	sendPointer(a, pointerDown(150, 300), pointerMove(500, 300), pointerMove(800, 300), pointerUp(800, 300))
	if !rec.released || rec.moves < 2 {
		t.Fatalf("child drag lost after leaving its pane: moves=%d released=%v", rec.moves, rec.released)
	}
	if got := size.Get(); got != 300 {
		t.Fatalf("a drag inside a pane resized it: %v", got)
	}
}
