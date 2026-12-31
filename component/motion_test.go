package component

import (
	"math"
	"testing"

	"github.com/gogpu/gg"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/render"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// newTestCanvas returns a small canvas for driving Draw in tests.
func newTestCanvas() widget.Canvas {
	return render.NewCanvas(gg.NewContext(64, 64), 64, 64)
}

// reducedTheme returns a theme with reduced motion enabled.
func reducedTheme() *tasteful.Theme {
	rm := tasteful.New()
	rm.Motion.Reduced = true
	return rm
}

func TestMotionControlsStopRepainting(t *testing.T) {
	ctx := widget.NewContext()
	canvas := newTestCanvas()
	sw := Switch(nil).(*switchWidget)
	seg := Segmented(nil, SegmentedItems("A", "B")).(*segmentedWidget)
	type control interface {
		widget.Widget
		SetBounds(geometry.Rect)
		ClearRedraw()
		NeedsRedraw() bool
	}
	for _, tc := range []struct {
		w      control
		change func()
	}{
		{sw, func() { sw.toggle(ctx) }},
		{seg, func() { seg.selectIndex(ctx, 1) }},
	} {
		w := tc.w
		w.SetBounds(geometry.FromPointSize(geometry.Point{}, w.Layout(ctx, geometry.Loose(geometry.Sz(128, 64)))))
		w.ClearRedraw()
		w.Draw(ctx, canvas)
		if w.NeedsRedraw() {
			t.Fatalf("%T dirtied itself while idle", w)
		}
		tc.change()
		if !w.NeedsRedraw() {
			t.Fatalf("%T did not request its first frame", w)
		}
		for i := 0; i < 60 && w.NeedsRedraw(); i++ {
			w.ClearRedraw()
			w.Draw(ctx, canvas)
		}
		if w.NeedsRedraw() {
			t.Fatalf("%T never settled", w)
		}
	}
	if sw.pos != 1 || seg.anim != 1 {
		t.Fatalf("animation stopped early: switch=%v segmented=%v", sw.pos, seg.anim)
	}
}

func TestColorFadeSnapsOnFirstResolve(t *testing.T) {
	var f colorFade
	ctx := widget.NewContext()
	target := widget.Hex(0x123456)
	if f.resolve(ctx, target) {
		t.Fatal("first resolve must not animate")
	}
	if f.current() != target {
		t.Fatalf("first resolve = %v, want snap to target %v", f.current(), target)
	}
}

func TestColorFadeEasesOnChangeAndSettles(t *testing.T) {
	var f colorFade
	ctx := widget.NewContext()
	initial := widget.Hex(0x000000)
	next := widget.Hex(0xFFFFFF)
	f.resolve(ctx, initial)
	if !f.resolve(ctx, next) {
		t.Fatal("a change must start animating")
	}
	if f.current() == next {
		t.Fatal("a change must not snap immediately")
	}
	for range 40 {
		f.resolve(ctx, next)
	}
	if f.current() != next {
		t.Fatalf("fade = %v, want %v after settling", f.current(), next)
	}
}

func TestColorFadeReducedMotionSnaps(t *testing.T) {
	f := colorFade{theme: reducedTheme()}
	ctx := widget.NewContext()
	f.resolve(ctx, widget.Hex(0x111111))
	if f.resolve(ctx, widget.Hex(0xFFFFFF)) {
		t.Fatal("reduced motion must not animate")
	}
	if f.current() != widget.Hex(0xFFFFFF) {
		t.Fatalf("reduced motion = %v, want snap to target", f.current())
	}
}

func TestSwitchReducedMotionJumpsToEnd(t *testing.T) {
	sw, ok := Switch(reducedTheme(), SwitchOn(true)).(*switchWidget)
	if !ok {
		t.Fatal("Switch did not return a *switchWidget")
	}
	ctx := widget.NewContext()
	sw.toggle(ctx) // on -> off
	sw.advance(ctx)
	if sw.pos != 0 {
		t.Fatalf("reduced-motion knob = %v, want 0 (jumped to end)", sw.pos)
	}
}

func TestSegmentedReducedMotionJumpsToEnd(t *testing.T) {
	w, ok := Segmented(reducedTheme(), SegmentedItems("A", "B", "C")).(*segmentedWidget)
	if !ok {
		t.Fatal("Segmented did not return a *segmentedWidget")
	}
	ctx := widget.NewContext()
	w.SetFocused(true)
	w.Event(ctx, &event.KeyEvent{KeyType: event.KeyPress, Key: event.KeyRight})
	w.advance(ctx)
	if w.anim != 1 {
		t.Fatalf("reduced-motion anim = %v, want 1 (jumped to end)", w.anim)
	}
}

func TestSpinnerReducedMotionStatic(t *testing.T) {
	sp, ok := Spinner(reducedTheme()).(*spinnerWidget)
	if !ok {
		t.Fatal("Spinner did not return a *spinnerWidget")
	}
	ctx := widget.NewContext()
	scheduled := false
	ctx.SetOnScheduleAnimation(func() { scheduled = true })

	// A reduced-motion spinner must not keep scheduling animation frames.
	sp.TickAnimation(ctx)
	if scheduled {
		t.Fatal("reduced-motion spinner scheduled a frame; must be static")
	}
}

func TestStatusDotReducedMotionStatic(t *testing.T) {
	rm := reducedTheme()
	d, ok := StatusDot(rm, StatusDotVariant(StatusBusy)).(*statusDotWidget)
	if !ok {
		t.Fatal("StatusDot did not return a *statusDotWidget")
	}
	ctx := widget.NewContext()
	size := d.Layout(ctx, geometry.Loose(geometry.Sz(300, 40)))
	d.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	scheduled := false
	ctx.SetOnScheduleAnimation(func() { scheduled = true })

	d.Draw(ctx, newTestCanvas())
	if scheduled {
		t.Fatal("reduced-motion status dot scheduled a frame; must be static")
	}
}

func TestNavItemSelectedRendersFinalOnFirstDraw(t *testing.T) {
	item := NavItem(tasteful.New(), "Models", NavItemSelected(true))
	ctx := widget.NewContext()
	size := item.Layout(ctx, geometry.Loose(geometry.Sz(300, 500)))
	item.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	scheduled := 0
	ctx.SetOnScheduleAnimation(func() { scheduled++ })

	item.Draw(ctx, newTestCanvas())
	if item.bg.current() != tasteful.New().Colors.RowSelected {
		t.Fatalf("selected bg = %v, want %v (settled on first draw)", item.bg.current(), tasteful.New().Colors.RowSelected)
	}
	if scheduled != 0 {
		t.Fatalf("a freshly built selected item scheduled %d frames", scheduled)
	}
}

func TestNavItemHoverFades(t *testing.T) {
	item := NavItem(tasteful.New(), "Models")
	ctx := widget.NewContext()
	size := item.Layout(ctx, geometry.Loose(geometry.Sz(300, 500)))
	item.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	scheduled := 0
	ctx.SetOnScheduleAnimation(func() { scheduled++ })
	hover := tasteful.New().Colors.SurfaceHover

	item.Draw(ctx, newTestCanvas())
	if !item.bg.current().IsTransparent() {
		t.Fatalf("idle bg = %v, want transparent", item.bg.current())
	}
	if scheduled != 0 {
		t.Fatalf("idle item scheduled %d frames", scheduled)
	}

	item.Event(ctx, &event.MouseEvent{MouseType: event.MouseEnter})
	item.Draw(ctx, newTestCanvas())
	if item.bg.current() == hover {
		t.Fatal("hover snap-arrived in one frame; must ease")
	}
	if scheduled == 0 {
		t.Fatal("hover fade did not schedule a frame")
	}

	for range 40 {
		item.Draw(ctx, newTestCanvas())
	}
	if item.bg.current() != hover {
		t.Fatalf("hover bg = %v, want %v after settling", item.bg.current(), hover)
	}
}

func TestSectionListSelectionFades(t *testing.T) {
	sl := SectionList(tasteful.New(),
		SectionListItems(SectionItem{Label: "A"}, SectionItem{Label: "B"}),
		SectionListSelected(0))
	ctx := widget.NewContext()
	sl.Layout(ctx, geometry.Loose(geometry.Sz(200, 300)))
	scheduled := 0
	ctx.SetOnScheduleAnimation(func() { scheduled++ })
	rowSel := tasteful.New().Colors.RowSelected

	sl.Draw(ctx, newTestCanvas())
	if sl.rowFades[0].current() != rowSel {
		t.Fatalf("selected row bg = %v, want %v", sl.rowFades[0].current(), rowSel)
	}
	if !sl.rowFades[1].current().IsTransparent() {
		t.Fatal("unselected row must be transparent on first draw")
	}
	if scheduled != 0 {
		t.Fatalf("first draw scheduled %d frames", scheduled)
	}

	sl.selectRow(1)
	sl.Draw(ctx, newTestCanvas())
	if sl.rowFades[1].current() == rowSel {
		t.Fatal("row change snap-arrived in one frame; must ease")
	}
	if scheduled == 0 {
		t.Fatal("selection fade did not schedule a frame")
	}

	for range 40 {
		sl.Draw(ctx, newTestCanvas())
	}
	if sl.rowFades[1].current() != rowSel {
		t.Fatalf("row 1 bg = %v, want %v after settling", sl.rowFades[1].current(), rowSel)
	}
	if !sl.rowFades[0].current().IsTransparent() {
		t.Fatal("row 0 must fade back to transparent")
	}
}

func TestPanelSplitCollapseAnimates(t *testing.T) {
	size := state.NewSignal[float32](250)
	collapsed := state.NewSignal[bool](false)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(200), PanelSplitMinSecond(100),
		PanelSplitCollapsed(collapsed))
	layoutSplit(p, 1000)
	expanded := panePixel(p, 0)

	collapsed.Set(true)
	layoutSplit(p, 1000)
	// One MotionMedium frame: the pane must be partway, not already at 0.
	if got := panePixel(p, 0); got == 0 || got >= expanded {
		t.Fatalf("collapse anim = %v, want partway (0 < r < %v)", got, expanded)
	}

	settleSplit(p, 1000)
	if panePixel(p, 0) != 0 {
		t.Fatalf("collapsed width = %v, want 0", panePixel(p, 0))
	}
}

func TestPanelSplitReducedMotionSnaps(t *testing.T) {
	size := state.NewSignal[float32](250)
	collapsed := state.NewSignal[bool](false)
	p := PanelSplit(reducedTheme(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(200), PanelSplitMinSecond(100),
		PanelSplitCollapsed(collapsed))
	layoutSplit(p, 1000)
	collapsed.Set(true)
	layoutSplit(p, 1000)
	if panePixel(p, 0) != 0 {
		t.Fatalf("reduced-motion collapse width = %v, want 0 (snapped)", panePixel(p, 0))
	}
}

func TestPanelSplitDragSnapsInsteadOfAnimating(t *testing.T) {
	size := state.NewSignal[float32](250)
	p := PanelSplit(tasteful.New(), PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
		PanelSplitSize(size), PanelSplitMinFirst(100), PanelSplitMinSecond(100))
	layoutSplit(p, 1000)

	// Simulate a divider drag: the pointer is down, so the pane must track the
	// cursor and snap to the target size instead of easing.
	p.noAnimate = true
	size.Set(300)
	layoutSplit(p, 1000)
	if got := panePixel(p, 0); math.Abs(float64(got-300)) > 0.001 {
		t.Fatalf("drag width = %v, want 300 (snapped)", got)
	}
}
