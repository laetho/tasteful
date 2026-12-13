package component

import (
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// testWindow is a minimal window provider for driving widgets through the
// app event pipeline.
type testWindow struct{ w, h int }

func (m *testWindow) Size() (int, int)     { return m.w, m.h }
func (m *testWindow) ScaleFactor() float64 { return 1 }
func (m *testWindow) RequestRedraw()       {}

func runApp(t *testing.T, root widget.Widget, w, h int) *app.App {
	t.Helper()
	a := app.New(app.WithWindowProvider(&testWindow{w: w, h: h}))
	a.SetRoot(root)
	a.Window().Frame()
	return a
}

func click(a *app.App, p geometry.Point) {
	a.HandleEvent(event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, p, p, event.ModNone))
	a.HandleEvent(event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, p, p, event.ModNone))
}

func boundsOf(w widget.Widget) geometry.Rect {
	return w.(interface{ Bounds() geometry.Rect }).Bounds()
}

func fixedBox(w, h float32) widget.Widget { return primitives.Box().Width(w).Height(h) }

func TestFlowWrapsItems(t *testing.T) {
	items := []widget.Widget{fixedBox(60, 20), fixedBox(60, 30), fixedBox(60, 20)}
	f := Flow(FlowItems(items...), FlowGap(10), FlowRunGap(4))
	size := f.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(140, 500)))

	// Two items fit on the first line (60+10+60 = 130 <= 140); the third wraps.
	if got := boundsOf(items[1]).Min.X; got != 70 {
		t.Fatalf("second item x = %v, want 70", got)
	}
	if got := boundsOf(items[2]); got.Min.X != 0 || got.Min.Y != 34 {
		t.Fatalf("third item at %v, want (0, 34): line height 30 + run gap 4", got.Min)
	}
	// The shorter item is centred on its line.
	if got := boundsOf(items[0]).Min.Y; got != 5 {
		t.Fatalf("first item y = %v, want 5 (centred in a 30px line)", got)
	}
	if size.Width != 130 || size.Height != 54 {
		t.Fatalf("size = %v, want 130x54", size)
	}
}

func TestFlowSingleLineWhenWide(t *testing.T) {
	items := []widget.Widget{fixedBox(60, 20), fixedBox(60, 20)}
	f := Flow(FlowItems(items...))
	size := f.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(1000, 500)))
	if size.Height != 20 {
		t.Fatalf("height = %v, want 20 on a single line", size.Height)
	}
}

func TestChipGroupSelectsWrappedChip(t *testing.T) {
	labels := []string{"Connection", "Appearance", "Catalog", "Model", "Brain", "Scheduler", "Agents", "Policies", "Telemetry", "Advanced"}
	picked := -1
	g := ChipGroup(tasteful.New(), ChipGroupItems(labels...), ChipGroupSelected(0),
		ChipGroupOnChange(func(i int) { picked = i })).(*chipGroupWidget)
	a := runApp(t, primitives.VBox(g), 300, 400)

	chips := g.flow.(*flowWidget).cfg.items
	first, last := boundsOf(chips[0]), boundsOf(chips[len(chips)-1])
	if last.Min.Y <= first.Min.Y {
		t.Fatalf("chips did not wrap at 300px: first=%v last=%v", first, last)
	}
	if last.Max.X > 300 {
		t.Fatalf("wrapped chip overflows: %v", last)
	}

	click(a, last.Center().Add(g.Bounds().Min))
	if picked != len(labels)-1 {
		t.Fatalf("picked %d, want %d", picked, len(labels)-1)
	}
	if g.selected[0].Get() || !g.selected[len(labels)-1].Get() {
		t.Fatal("selection did not move to the clicked chip")
	}

	// Clicking the selected chip keeps it selected and does not notify.
	picked = -1
	click(a, last.Center().Add(g.Bounds().Min))
	if picked != -1 || !g.selected[len(labels)-1].Get() {
		t.Fatalf("re-clicking the selection changed it (picked=%d)", picked)
	}
}

func TestChipGroupAccessibility(t *testing.T) {
	g := ChipGroup(tasteful.New(), ChipGroupItems("A", "B"), ChipGroupSelected(1), ChipGroupLabel("Filters"))
	acc, ok := g.(a11y.Accessible)
	if !ok {
		t.Fatal("ChipGroup does not implement a11y.Accessible")
	}
	if acc.AccessibilityRole() != a11y.RoleRadioGroup || acc.AccessibilityLabel() != "Filters" || acc.AccessibilityValue() != "B" {
		t.Fatalf("a11y = %v %q %q", acc.AccessibilityRole(), acc.AccessibilityLabel(), acc.AccessibilityValue())
	}
}

func tallContent() widget.Widget {
	rows := make([]widget.Widget, 40)
	for i := range rows {
		rows[i] = fixedBox(100, 30)
	}
	return primitives.VBox(rows...)
}

func TestScrollAreaOffsetSurvivesRebuild(t *testing.T) {
	offset := state.NewSignal[float32](0)
	build := func() widget.Widget {
		return ScrollArea(tasteful.New(), tallContent(), ScrollAreaOffset(offset))
	}
	a := runApp(t, build(), 300, 400)
	at := geometry.Pt(100, 200)
	a.HandleEvent(event.NewWheelEvent(geometry.Pt(0, 3), at, at, event.ModNone))
	a.Window().Frame()
	got := offset.Get()
	if got <= 0 {
		t.Fatalf("wheel did not scroll: %v", got)
	}
	a.SetRoot(build())
	a.Window().Frame()
	if offset.Get() != got {
		t.Fatalf("offset changed across rebuild: %v -> %v", got, offset.Get())
	}
}

func TestScrollAreaClampsStaleOffset(t *testing.T) {
	offset := state.NewSignal[float32](5000)
	area := ScrollArea(tasteful.New(), tallContent(), ScrollAreaOffset(offset))
	area.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(300, 400)))
	if want := float32(40*30 - 400); offset.Get() != want {
		t.Fatalf("offset = %v, want clamped to %v", offset.Get(), want)
	}
}

func TestScrollAreaStickToEnd(t *testing.T) {
	offset := state.NewSignal[float32](0)
	area := ScrollArea(tasteful.New(), tallContent(), ScrollAreaOffset(offset),
		ScrollAreaStickToEnd(func() bool { return true }))
	area.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(300, 400)))
	if offset.Get() != area.MaxOffset() || area.MaxOffset() == 0 {
		t.Fatalf("offset = %v, want end %v", offset.Get(), area.MaxOffset())
	}
}

func TestScrollAreaReservesGutter(t *testing.T) {
	row := fixedBox(10, 30)
	area := ScrollArea(tasteful.New(), primitives.VBox(row).CrossAlign(primitives.CrossAxisStretch))
	area.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(300, 400)))
	if w := area.ScrollView().ContentSize().Width; w != 300 {
		t.Fatalf("content width = %v, want the full viewport", w)
	}
	if b := boundsOf(row); b.Max.X > 300-scrollAreaGutter {
		t.Fatalf("content reaches into the scrollbar gutter: %v", b)
	}
}

func layoutSplit(p *PanelSplitWidget, w float32) {
	p.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(w, 600)))
}

// settleSplit keeps laying out a PanelSplit until its collapse/expand
// animation finishes (each call advances one MotionMedium frame). It works for
// both the widget-local and the MotionState-backed animation state.
func settleSplit(p *PanelSplitWidget, w float32) {
	p.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(w, 600)))
	for i := 0; i < 200; i++ {
		p.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(w, 600)))
	}
}

// panePixel returns the displayed width of a PanelSplit's pane i (the size it
// actually occupies after layout), for asserting the constraint solver output.
func panePixel(p *PanelSplitWidget, i int) float32 { return p.PaneBounds(i).Width() }

func TestPanelSplitKeepsPixelSize(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(200), PanelSplitMinSecond(300))
	for _, w := range []float32{1000, 2000, 800} {
		layoutSplit(p, w)
		if got := panePixel(p, 0); got < 249.9 || got > 250.1 {
			t.Fatalf("width %v: first panel = %v, want 250", w, got)
		}
	}
	// Minimums hold at layout time, not only while dragging.
	layoutSplit(p, 520)
	if got := panePixel(p, 0); got < 213.9 || got > 214.1 {
		t.Fatalf("narrow: first panel = %v, want 214 (second keeps its 300 minimum)", got)
	}
	// When both minimums cannot fit, the sized pane is clamped to its own
	// minimum on display; the size signal keeps the raw value.
	layoutSplit(p, 400)
	if got := panePixel(p, 0); got < 199.9 || got > 200.1 {
		t.Fatalf("too narrow: first panel = %v, want its 200 minimum", got)
	}
	size.Set(50)
	layoutSplit(p, 1000)
	if got := panePixel(p, 0); got < 199.9 {
		t.Fatalf("first panel %v below its 200 minimum", got)
	}
}

func TestPanelSplitSizedSecond(t *testing.T) {
	size := state.NewSignal[float32](300)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitSizeSecond())
	layoutSplit(p, 1206)
	if got := panePixel(p, 1); got < 299.9 || got > 300.1 {
		t.Fatalf("second panel = %v, want 300", got)
	}
}

// TestPanelSplitSizedSecondFlexMinIsLast checks the precedence documented for
// [Panes]: the sized pane is shrunk toward its minimum before the flexible pane
// falls below its own minimum. Here the flexible (first) pane cannot keep its
// 360 minimum, so the sized (second) pane drops to its 260 minimum and the
// flexible pane takes the remainder (240).
func TestPanelSplitSizedSecondFlexMinIsLast(t *testing.T) {
	size := state.NewSignal[float32](300)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitSizeSecond(), PanelSplitMinFirst(360), PanelSplitMinSecond(260))
	layoutSplit(p, 506) // 500 of panel space: cannot fit 360 + 260.
	if got := panePixel(p, 1); got < 259.9 || got > 260.1 {
		t.Fatalf("too narrow: sized second = %v, want its 260 minimum", got)
	}
	if got := panePixel(p, 0); got != 240 {
		t.Fatalf("flexible first = %v, want 240 (below its 360 minimum)", got)
	}
}

func TestPanelSplitDragAdoptsSize(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	a := runApp(t, p, 1006, 600)
	x := float32(250 + panelSplitDivider/2)
	from, to := geometry.Pt(x, 300), geometry.Pt(x+100, 300)
	a.HandleEvent(event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, from, from, event.ModNone))
	a.HandleEvent(event.NewMouseEvent(event.MouseMove, event.ButtonNone, event.ButtonStateLeft, to, to, event.ModNone))
	a.HandleEvent(event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, to, to, event.ModNone))
	if got := size.Get(); got < 349 || got > 351 {
		t.Fatalf("dragged size = %v, want ~350", got)
	}
}

func TestPanelSplitCollapsed(t *testing.T) {
	size := state.NewSignal[float32](250)
	collapsed := state.NewSignal[bool](false)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(200), PanelSplitMinSecond(100),
		PanelSplitCollapsed(collapsed))
	layoutSplit(p, 1000)
	if got := panePixel(p, 0); got < 249.9 || got > 250.1 {
		t.Fatalf("expanded first panel = %v, want 250", got)
	}
	// Collapsing the (first) sized panel animates it to 0, ignoring its minimum.
	collapsed.Set(true)
	settleSplit(p, 1000)
	if got := panePixel(p, 0); got != 0 {
		t.Fatalf("collapsed first panel = %v, want 0", got)
	}
	// Re-expanding restores the sized width.
	collapsed.Set(false)
	settleSplit(p, 1000)
	if got := panePixel(p, 0); got < 249.9 || got > 250.1 {
		t.Fatalf("re-expanded first panel = %v, want 250", got)
	}
}

func TestPanelSplitCollapsedSizedSecond(t *testing.T) {
	size := state.NewSignal[float32](250)
	collapsed := state.NewSignal[bool](false)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitSizeSecond(), PanelSplitMinFirst(100), PanelSplitMinSecond(200),
		PanelSplitCollapsed(collapsed))
	layoutSplit(p, 1000)
	collapsed.Set(true)
	settleSplit(p, 1000)
	// Sized panel is the second; collapsing takes it to zero, so first takes all.
	if got := panePixel(p, 1); got != 0 {
		t.Fatalf("collapsed second panel = %v, want 0", got)
	}
	if got := panePixel(p, 0); got <= 990 || got > 995 {
		t.Fatalf("expanded first panel = %v, want ~994 (whole track)", got)
	}
}

func TestPanelSplitKeyboardResize(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	a := runApp(t, p, 1006, 600)
	layoutSplit(p, 1006)

	// Focus the divider programmatically (a click must not move focus); then
	// arrow keys resize.
	a.Window().Context().RequestFocus(p)
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyRight, 0, event.ModNone))
	if got := size.Get(); got < 265 || got > 267 {
		t.Fatalf("Right -> size %v, want ~266", got)
	}
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyLeft, 0, event.ModNone))
	if got := size.Get(); got < 249 || got > 251 {
		t.Fatalf("Left -> size %v, want ~250", got)
	}
	// Shift accelerates the step to 64.
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyRight, 0, event.ModShift))
	if got := size.Get(); got < 313 || got > 315 {
		t.Fatalf("Shift+Right -> size %v, want ~314", got)
	}
}

func TestPanelSplitKeyboardResizeClampsToMin(t *testing.T) {
	size := state.NewSignal[float32](30)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(200), PanelSplitMinSecond(100))
	a := runApp(t, p, 1006, 600)
	layoutSplit(p, 1006)
	a.Window().Context().RequestFocus(p)
	// Arrow keys never drop the sized panel below its own minimum.
	for i := 0; i < 30; i++ {
		a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyLeft, 0, event.ModNone))
	}
	if got := size.Get(); got < 199 || got > 201 {
		t.Fatalf("Left spam -> size %v, want clamped to 200", got)
	}
}

func TestPanelSplitMaxSizeOnDisplay(t *testing.T) {
	size := state.NewSignal[float32](900)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMaxSize(600), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	layoutSplit(p, 1206)
	if got := panePixel(p, 0); got < 599.9 || got > 600.1 {
		t.Fatalf("first panel = %v, want clamped to max 600", got)
	}
}

func TestPanelSplitMaxSizeOnDrag(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMaxSize(400), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	a := runApp(t, p, 1206, 600)
	x := float32(250 + panelSplitDivider/2)
	from, to := geometry.Pt(x, 300), geometry.Pt(x+300, 300)
	a.HandleEvent(event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, from, from, event.ModNone))
	a.HandleEvent(event.NewMouseEvent(event.MouseMove, event.ButtonNone, event.ButtonStateLeft, to, to, event.ModNone))
	a.HandleEvent(event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, to, to, event.ModNone))
	if got := size.Get(); got < 399 || got > 401 {
		t.Fatalf("dragged size = %v, want clamped to max 400", got)
	}
}

func TestPanelSplitMaxSizeOnKeys(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMaxSize(300), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	a := runApp(t, p, 1006, 600)
	layoutSplit(p, 1006)
	a.Window().Context().RequestFocus(p)
	for i := 0; i < 10; i++ {
		a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyRight, 0, event.ModNone))
	}
	if got := size.Get(); got < 299 || got > 301 {
		t.Fatalf("Right spam -> size %v, want clamped to max 300", got)
	}
}

func TestPanelSplitPressDoesNotFocus(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	a := runApp(t, p, 1006, 600)
	layoutSplit(p, 1006)
	x := float32(250 + panelSplitDivider/2)
	at := geometry.Pt(x, 300)
	a.HandleEvent(event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, at, at, event.ModNone))
	a.HandleEvent(event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, at, at, event.ModNone))
	if p.IsFocused() || a.Window().Context().FocusedWidget() != nil {
		t.Fatal("pressing the divider must not take focus")
	}
}

func TestPanelSplitArrowKeysResizeWhenProgrammaticallyFocused(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	a := runApp(t, p, 1006, 600)
	layoutSplit(p, 1006)
	a.Window().Context().RequestFocus(p)
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyRight, 0, event.ModNone))
	if got := size.Get(); got < 265 || got > 267 {
		t.Fatalf("Right -> size %v, want ~266", got)
	}
}

func TestPanelSplitAccessibility(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	acc, ok := any(p).(a11y.Accessible)
	if !ok {
		t.Fatal("PanelSplit does not implement a11y.Accessible")
	}
	if acc.AccessibilityRole() != a11y.RoleSlider || acc.AccessibilityValue() != "250" {
		t.Fatalf("a11y = %v %q", acc.AccessibilityRole(), acc.AccessibilityValue())
	}
	if st := acc.AccessibilityState(); st.ValueNow == nil || *st.ValueNow != 250 {
		t.Fatalf("a11y state = %+v, want ValueNow 250", st)
	}
}

func TestScrollAreaKeyboardScroll(t *testing.T) {
	offset := state.NewSignal[float32](0)
	area := ScrollArea(tasteful.New(), tallContent(), ScrollAreaOffset(offset))
	a := runApp(t, area, 300, 400)
	area.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(300, 400)))

	// Click empty space to focus the area (rows are not interactive, so the
	// press is not consumed and the area requests focus).
	at := geometry.Pt(250, 200)
	a.HandleEvent(event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, at, at, event.ModNone))
	a.HandleEvent(event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, at, at, event.ModNone))

	before := offset.Get()
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyDown, 0, event.ModNone))
	if got := offset.Get(); got <= before || got != scrollAreaStep {
		t.Fatalf("Down -> offset %v, want %v (scrollAreaStep)", got, scrollAreaStep)
	}
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyUp, 0, event.ModNone))
	if got := offset.Get(); got != scrollAreaStep-scrollAreaStep {
		t.Fatalf("Up -> offset %v, want 0", got)
	}
	// Home/End jump to the boundaries.
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyEnd, 0, event.ModNone))
	if got := offset.Get(); got != area.MaxOffset() || area.MaxOffset() == 0 {
		t.Fatalf("End -> offset %v, want MaxOffset %v", got, area.MaxOffset())
	}
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyHome, 0, event.ModNone))
	if got := offset.Get(); got != 0 {
		t.Fatalf("Home -> offset %v, want 0", got)
	}
}

func TestScrollAreaHorizontalScrolls(t *testing.T) {
	offset := state.NewSignal[float32](0)
	wide := primitives.HBox(fixedBox(800, 40), fixedBox(800, 40), fixedBox(800, 40))
	area := ScrollArea(tasteful.New(), wide, ScrollAreaOffset(offset), ScrollAreaHorizontal())
	a := runApp(t, primitives.VBox(area), 300, 400)
	area.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(300, 400)))

	// Horizontal-only content overflows in width and clamps on the X axis.
	if got := area.MaxOffset(); got <= 0 {
		t.Fatalf("MaxOffset = %v, want a horizontal overflow", got)
	}
	if inset := area.ScrollView().ScrollbarInset(); inset != 0 {
		t.Fatalf("vertical scrollbar inset = %v, want 0 (no vertical overflow)", inset)
	}

	// Wheel delta-x scrolls horizontally, writing to the shared offset signal.
	at := geometry.Pt(100, 100)
	a.HandleEvent(event.NewWheelEvent(geometry.Pt(3, 0), at, at, event.ModNone))
	a.Window().Frame()
	if got := offset.Get(); got <= 0 {
		t.Fatalf("horizontal wheel did not scroll: %v", got)
	}
}

func TestScrollAreaHorizontalKeyboard(t *testing.T) {
	offset := state.NewSignal[float32](0)
	wide := primitives.HBox(fixedBox(800, 40), fixedBox(800, 40), fixedBox(800, 40))
	area := ScrollArea(tasteful.New(), wide, ScrollAreaOffset(offset), ScrollAreaHorizontal())
	a := runApp(t, primitives.VBox(area), 300, 400)
	area.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(300, 400)))

	// Focus the area by clicking empty space (rows are not interactive).
	at := geometry.Pt(250, 200)
	a.HandleEvent(event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, at, at, event.ModNone))
	a.HandleEvent(event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, at, at, event.ModNone))

	before := offset.Get()
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyRight, 0, event.ModNone))
	if got := offset.Get(); got <= before {
		t.Fatalf("Right -> offset %v, want > %v", got, before)
	}
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyLeft, 0, event.ModNone))
	if got := offset.Get(); got != before {
		t.Fatalf("Left -> offset %v, want back to %v", got, before)
	}
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyEnd, 0, event.ModNone))
	if got := offset.Get(); got != area.MaxOffset() || area.MaxOffset() == 0 {
		t.Fatalf("End -> offset %v, want MaxOffset %v", got, area.MaxOffset())
	}
	a.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyHome, 0, event.ModNone))
	if got := offset.Get(); got != 0 {
		t.Fatalf("Home -> offset %v, want 0", got)
	}
}
