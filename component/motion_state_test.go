package component

import (
	"math"
	"testing"

	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// drawNavItem lays out and draws a NavItem once, advancing a MotionFast frame.
func drawNavItem(t *testing.T, it *NavItemWidget, ctx widget.Context) {
	t.Helper()
	size := it.Layout(ctx, geometry.Loose(geometry.Sz(200, 500)))
	it.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	it.Draw(ctx, newTestCanvas())
}

// navItem scenery: any stale sizing/invalidation is contained by the helper.
func TestNavItemSelectionAnimatesAcrossRebuild(t *testing.T) {
	m := NewMotionState()
	theme := tasteful.New()
	build := func(selected bool) *NavItemWidget {
		it := NavItem(theme, "Models", NavItemSelected(selected))
		it.setMotion(m)
		return it
	}
	ctx := widget.NewContext()
	drawNavItem(t, build(false), ctx)

	it := build(true)
	drawNavItem(t, it, ctx)
	sel := theme.Colors.RowSelected
	got := it.bg.current()
	if got == sel || got.IsTransparent() {
		t.Fatalf("selection across a rebuild snap-arrived (got %v), want a mid-fade", got)
	}
	for range 40 {
		drawNavItem(t, it, ctx)
	}
	if it.bg.current() != sel {
		t.Fatalf("nav selected bg = %v, want %v after settling", it.bg.current(), sel)
	}
}

func TestSectionListSelectionAnimatesAcrossRebuild(t *testing.T) {
	m := NewMotionState()
	theme := tasteful.New()
	items := []SectionItem{{Label: "A"}, {Label: "B"}}
	build := func(sel int) *SectionListWidget {
		return SectionList(theme, SectionListItems(items...), SectionListSelected(sel), SectionListMotion(m))
	}
	ctx := widget.NewContext()
	draw := func(sl *SectionListWidget) {
		sl.Layout(ctx, geometry.Loose(geometry.Sz(200, 300)))
		sl.Draw(ctx, newTestCanvas())
	}

	draw(build(0))
	sl := build(1)
	draw(sl)
	sel := theme.Colors.RowSelected
	got := sl.rowFades[1].current()
	if got == sel || got.IsTransparent() {
		t.Fatalf("new selection snap-arrived (got %v), want a mid-fade", got)
	}

	for range 40 {
		draw(sl)
	}
	if sl.rowFades[1].current() != sel {
		t.Fatalf("selected row bg = %v, want %v", sl.rowFades[1].current(), sel)
	}
	if !sl.rowFades[0].current().IsTransparent() {
		t.Fatal("deselected row did not fade back to transparent")
	}
}

func TestSectionListRebuildSameTargetDoesNotReplay(t *testing.T) {
	m := NewMotionState()
	theme := tasteful.New()
	ctx := widget.NewContext()
	draw := func(sl *SectionListWidget) {
		sl.Layout(ctx, geometry.Loose(geometry.Sz(200, 300)))
		sl.Draw(ctx, newTestCanvas())
	}
	// A first build settles the selected row; a rebuild with the same selection
	// must not restart the fade (no animation frames scheduled).
	draw(SectionList(theme, SectionListItems(SectionItem{Label: "A"}, SectionItem{Label: "B"}), SectionListSelected(0), SectionListMotion(m)))

	scheduled := 0
	ctx.SetOnScheduleAnimation(func() { scheduled++ })
	sl := SectionList(theme, SectionListItems(SectionItem{Label: "A"}, SectionItem{Label: "B"}), SectionListSelected(0), SectionListMotion(m))
	draw(sl)
	if sl.rowFades[0].current() != theme.Colors.RowSelected {
		t.Fatalf("selected row = %v, want %v", sl.rowFades[0].current(), theme.Colors.RowSelected)
	}
	if scheduled != 0 {
		t.Fatalf("same-target rebuild replayed the fade (%d frames scheduled)", scheduled)
	}
}

func TestSectionListRebuildMidTransitionContinues(t *testing.T) {
	m := NewMotionState()
	theme := tasteful.New()
	items := []SectionItem{{Label: "A"}, {Label: "B"}}
	ctx := widget.NewContext()
	draw := func(sl *SectionListWidget) {
		sl.Layout(ctx, geometry.Loose(geometry.Sz(200, 300)))
		sl.Draw(ctx, newTestCanvas())
	}
	draw(SectionList(theme, SectionListItems(items...), SectionListSelected(0), SectionListMotion(m)))

	// Move selection to B and advance a couple frames so the fade is mid-flight.
	sl := SectionList(theme, SectionListItems(items...), SectionListSelected(1), SectionListMotion(m))
	draw(sl)
	draw(sl)
	mid := sl.rowFades[1].current()
	if mid == theme.Colors.RowSelected || mid.IsTransparent() {
		t.Fatalf("fade not mid-flight: %v", mid)
	}

	// Rebuild at the same selection: it must continue from mid, not restart.
	sl2 := SectionList(theme, SectionListItems(items...), SectionListSelected(1), SectionListMotion(m))
	draw(sl2)
	cont := sl2.rowFades[1].current()
	if cont == mid {
		t.Fatalf("rebuild did not advance the fade (mid=%v cont=%v)", mid, cont)
	}
	if cont == theme.Colors.RowSelected {
		t.Fatal("rebuild jumped straight to the end colour")
	}
	if cont.IsTransparent() {
		t.Fatal("rebuild reset the fade to the start colour")
	}
}

func TestPanelSplitCollapseAnimatesAcrossRebuild(t *testing.T) {
	m := NewMotionState()
	theme := tasteful.New()
	size := state.NewSignal[float32](250)
	collapsed := state.NewSignal[bool](false)
	build := func() *PanelSplitWidget {
		return PanelSplit(theme, PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
			PanelSplitSize(size), PanelSplitMinFirst(200), PanelSplitMinSecond(100),
			PanelSplitCollapsed(collapsed), PanelSplitMotion(m), PanelSplitKey("panel"))
	}
	p := build()
	layoutSplit(p, 1000)
	expanded := p.ratio.Get()

	collapsed.Set(true)
	layoutSplit(p, 1000)
	if got := p.ratio.Get(); got == 0 || got >= expanded {
		t.Fatalf("collapse did not animate (ratio %v, expanded %v)", got, expanded)
	}

	// A rebuild mid-collapse continues the easing rather than resetting.
	p2 := build()
	layoutSplit(p2, 1000)
	if got := p2.ratio.Get(); got == 0 || got >= expanded {
		t.Fatalf("rebuild did not continue the collapse (ratio %v)", got)
	}
	settleSplit(p2, 1000)
	if p2.ratio.Get() != 0 {
		t.Fatalf("collapsed ratio = %v, want 0", p2.ratio.Get())
	}
}

// TestPanelSplitSizeCollapseAnimatesAcrossRebuild exercises the rail collapse in
// Dramallama: the sized panel's pixel size change (Ctrl+B) animates, a rebuild
// continues it, and it ends at the collapsed width.
func TestPanelSplitSizeCollapseAnimatesAcrossRebuild(t *testing.T) {
	m := NewMotionState()
	theme := tasteful.New()
	size := state.NewSignal[float32](254)
	build := func() *PanelSplitWidget {
		return PanelSplit(theme, PanelSplitFirst(fixedBox(1, 1)), PanelSplitSecond(fixedBox(1, 1)),
			PanelSplitSize(size), PanelSplitMinFirst(64), PanelSplitMinSecond(480),
			PanelSplitMotion(m), PanelSplitKey("rail"))
	}
	p := build()
	layoutSplit(p, 1200)
	expanded := p.ratio.Get()

	size.Set(64)
	layoutSplit(p, 1200)
	if got := p.ratio.Get(); got == 0 || got >= expanded {
		t.Fatalf("rail collapse did not animate (ratio %v, expanded %v)", got, expanded)
	}

	p2 := build()
	layoutSplit(p2, 1200)
	if got := p2.ratio.Get(); got == 0 || got >= expanded {
		t.Fatalf("rebuild did not continue the rail collapse (ratio %v)", got)
	}
	settleSplit(p2, 1200)
	want := float32(64) / (1200 - panelSplitDivider)
	if math.Abs(float64(p2.ratio.Get()-want)) > 0.001 {
		t.Fatalf("rail ratio = %v, want %v", p2.ratio.Get(), want)
	}
}

func TestSegmentedSelectionAnimatesAcrossRebuild(t *testing.T) {
	m := NewMotionState()
	theme := tasteful.New()
	build := func(sel int) *segmentedWidget {
		w, _ := Segmented(theme, SegmentedItems("A", "B", "C"), SegmentedSelected(sel),
			SegmentedMotion(m, "seg:x")).(*segmentedWidget)
		return w
	}
	ctx := widget.NewContext()

	// First build settles at 0 (a freshly built control must render settled).
	build(0).advance(ctx)

	// A rebuild that selects 1 must start partway, not snap to 1.
	w := build(1)
	w.advance(ctx)
	if w.anim <= 0 || w.anim >= 1 {
		t.Fatalf("selection across rebuild anim = %v, want partway (0<anim<1)", w.anim)
	}
	mid := w.anim

	// Rebuild at the same selection: continue from mid, not restart or snap.
	w2 := build(1)
	w2.advance(ctx)
	if w2.anim == mid {
		t.Fatal("rebuild did not advance the pill")
	}
	if w2.anim <= mid {
		t.Fatalf("rebuild snapped or reset the pill: mid=%v now=%v", mid, w2.anim)
	}
	if w2.anim >= 1 {
		t.Fatal("rebuild jumped to the end in one frame")
	}

	for range 40 {
		w2.advance(ctx)
	}
	if w2.anim != 1 {
		t.Fatalf("pill = %v, want 1 after settling", w2.anim)
	}
}

func TestSegmentedRebuildSameTargetDoesNotReplay(t *testing.T) {
	m := NewMotionState()
	theme := tasteful.New()
	build := func(sel int) *segmentedWidget {
		w, _ := Segmented(theme, SegmentedItems("A", "B", "C"), SegmentedSelected(sel),
			SegmentedMotion(m, "seg:same")).(*segmentedWidget)
		return w
	}
	ctx := widget.NewContext()
	build(0).advance(ctx)

	scheduled := 0
	ctx.SetOnScheduleAnimation(func() { scheduled++ })
	// A rebuild with the same selection must not restart the pill slide.
	w := build(0)
	w.advance(ctx)
	if w.anim != 0 {
		t.Fatalf("same-target rebuild anim = %v, want 0", w.anim)
	}
	if scheduled != 0 {
		t.Fatalf("same-target rebuild replayed the slide (%d frames scheduled)", scheduled)
	}
}

func TestSegmentedMotionReducedMotionSnapsAcrossRebuild(t *testing.T) {
	m := NewMotionState()
	theme := reducedTheme()
	build := func(sel int) *segmentedWidget {
		w, _ := Segmented(theme, SegmentedItems("A", "B", "C"), SegmentedSelected(sel),
			SegmentedMotion(m, "seg:rm")).(*segmentedWidget)
		return w
	}
	ctx := widget.NewContext()
	build(0).advance(ctx)

	w := build(1)
	w.advance(ctx)
	if w.anim != 1 {
		t.Fatalf("reduced-motion rebuild anim = %v, want 1 (snapped)", w.anim)
	}
}

func TestMotionStatePruneRemovesUnusedKeys(t *testing.T) {
	m := NewMotionState()
	m.BeginBuild()
	m.Entry("nav:a")
	m.Entry("nav:b")
	m.Prune()
	if _, ok := m.entries["nav:a"]; !ok {
		t.Fatal("'nav:a' was pruned while in the tree")
	}
	if _, ok := m.entries["nav:b"]; !ok {
		t.Fatal("'nav:b' was pruned while in the tree")
	}
	// A later build only references a; b must be pruned.
	m.BeginBuild()
	m.Entry("nav:a")
	m.Prune()
	if _, ok := m.entries["nav:a"]; !ok {
		t.Fatal("'nav:a' pruned while still in the tree")
	}
	if _, ok := m.entries["nav:b"]; ok {
		t.Fatal("'nav:b' was not pruned after its widget left the tree")
	}
}

// TestMotionStateIdlePruneKeepsLiveEntries guards against keying entry lifetime
// to draws: a retained renderer never redraws an unchanged widget, so pruning on
// idle (not just on rebuild) would silently drop a selection fade mid-flight.
func TestMotionStateIdlePruneKeepsLiveEntries(t *testing.T) {
	m := NewMotionState()
	m.BeginBuild()
	m.Entry("nav:a")
	m.Prune()
	// Many idle prune calls with no new build must not drop a live entry.
	for i := 0; i < 20; i++ {
		m.Prune()
	}
	if _, ok := m.entries["nav:a"]; !ok {
		t.Fatal("idle prune dropped a live entry")
	}
}

// TestSectionListSelectionAnimatesAfterIdleRebuild exercises the Dramallama
// flow: a selection fade settles, the app idles (no draws, but a stray prune),
// then a rebuild selects a different row. Both the outgoing and incoming rows
// must still animate because the entries were marked when the widget was built,
// not merely when it was drawn.
func TestSectionListSelectionAnimatesAfterIdleRebuild(t *testing.T) {
	m := NewMotionState()
	theme := tasteful.New()
	items := []SectionItem{{Label: "A"}, {Label: "B"}}
	ctx := widget.NewContext()
	draw := func(sl *SectionListWidget) {
		sl.Layout(ctx, geometry.Loose(geometry.Sz(200, 300)))
		sl.Draw(ctx, newTestCanvas())
	}

	// First build: A selected, both row keys marked at construction.
	sl := SectionList(theme, SectionListItems(items...), SectionListSelected(0), SectionListMotion(m))
	draw(sl)

	// Idle: prune calls must not drop the live entries (a retained renderer
	// wouldn't have redrawn the settled rows).
	for i := 0; i < 20; i++ {
		m.Prune()
	}

	// The click that selects B triggers a rebuild; mark the new build, then
	// prune exactly as the app does right after building.
	m.BeginBuild()
	sl = SectionList(theme, SectionListItems(items...), SectionListSelected(1), SectionListMotion(m))
	m.Prune()

	draw(sl)
	sel := theme.Colors.RowSelected
	out := sl.rowFades[0].current() // A was selected, now deselecting
	in := sl.rowFades[1].current()  // B is now selected
	if out.IsTransparent() {
		t.Fatal("outgoing row snapped off instead of fading out")
	}
	if in == sel || in.IsTransparent() {
		t.Fatal("incoming row did not animate")
	}
}

// TestMotionStatePrunesRemovedSectionRow verifies that a key whose widget leaves
// the tree is pruned on the next rebuild while a live key survives.
func TestMotionStatePrunesRemovedSectionRow(t *testing.T) {
	m := NewMotionState()
	theme := tasteful.New()
	build := func(items ...SectionItem) {
		SectionList(theme, SectionListItems(items...), SectionListSelected(0), SectionListMotion(m))
	}

	build(SectionItem{Label: "A"}, SectionItem{Label: "B"})
	if _, ok := m.entries["sec:B"]; !ok {
		t.Fatal("'sec:B' entry missing after building A and B")
	}

	m.BeginBuild()
	build(SectionItem{Label: "A"})
	m.Prune()
	if _, ok := m.entries["sec:B"]; ok {
		t.Fatal("'sec:B' was not pruned after its row left the tree")
	}
	if _, ok := m.entries["sec:A"]; !ok {
		t.Fatal("'sec:A' was pruned while its row is still in the tree")
	}
}

// TestNavItemHoverFadesWithMotionState confirms attaching a MotionState does not
// disturb the widget-local hover fade on a non-rebuilt tree.
func TestNavItemHoverFadesWithMotionState(t *testing.T) {
	m := NewMotionState()
	theme := tasteful.New()
	it := NavItem(theme, "Models")
	it.setMotion(m)
	ctx := widget.NewContext()
	drawNavItem(t, it, ctx)

	scheduled := 0
	ctx.SetOnScheduleAnimation(func() { scheduled++ })
	it.Event(ctx, &event.MouseEvent{MouseType: event.MouseEnter})
	drawNavItem(t, it, ctx)
	if it.bg.current() == theme.Colors.SurfaceHover {
		t.Fatal("hover snap-arrived in one frame; must ease")
	}
	if scheduled == 0 {
		t.Fatal("hover fade did not schedule a frame")
	}
	for range 40 {
		drawNavItem(t, it, ctx)
	}
	if it.bg.current() != theme.Colors.SurfaceHover {
		t.Fatalf("hover bg = %v, want %v", it.bg.current(), theme.Colors.SurfaceHover)
	}
}
