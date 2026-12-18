package component

import (
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

func newTestStatusDot(t *testing.T, opts ...StatusDotOption) (*statusDotWidget, widget.Context) {
	t.Helper()
	w, ok := StatusDot(tasteful.New(), opts...).(*statusDotWidget)
	if !ok {
		t.Fatalf("StatusDot returned %T, want *statusDotWidget", w)
	}
	ctx := widget.NewContext()
	size := w.Layout(ctx, geometry.Loose(geometry.Sz(300, 40)))
	w.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return w, ctx
}

func TestStatusDotLayout(t *testing.T) {
	bare, _ := newTestStatusDot(t)
	if got := bare.Bounds().Size(); got != geometry.Sz(statusDotSize, statusDotSize) {
		t.Fatalf("bare dot size = %v, want %v", got, geometry.Sz(statusDotSize, statusDotSize))
	}

	big, _ := newTestStatusDot(t, StatusDotSize(10))
	if big.Bounds().Width() != 10 || big.Bounds().Height() != 10 {
		t.Fatalf("sized dot = %v, want 10x10", big.Bounds().Size())
	}

	labelled, _ := newTestStatusDot(t, StatusDotLabel("Synced"))
	if labelled.Bounds().Width() <= statusDotSize {
		t.Fatalf("labelled dot width = %v, want > %v", labelled.Bounds().Width(), statusDotSize)
	}
}

func TestStatusDotDefaultsNeutral(t *testing.T) {
	w, _ := newTestStatusDot(t)
	if w.cfg.variant != StatusNeutral {
		t.Fatalf("variant = %v, want StatusNeutral", w.cfg.variant)
	}
	if w.pulses() {
		t.Fatal("neutral dot must not pulse by default")
	}
}

func TestStatusDotBusyPulses(t *testing.T) {
	w, _ := newTestStatusDot(t, StatusDotVariant(StatusBusy))
	if !w.pulses() {
		t.Fatal("busy dot must pulse by default")
	}

	// An explicit override wins over the variant default.
	off, _ := newTestStatusDot(t, StatusDotVariant(StatusBusy), StatusDotPulse(false))
	if off.pulses() {
		t.Fatal("StatusDotPulse(false) must disable the pulse")
	}
	on, _ := newTestStatusDot(t, StatusDotVariant(StatusOK), StatusDotPulse(true))
	if !on.pulses() {
		t.Fatal("StatusDotPulse(true) must enable the pulse")
	}
}

func TestStatusDotAccessibility(t *testing.T) {
	w, _ := newTestStatusDot(t, StatusDotVariant(StatusBusy))
	acc, ok := any(w).(a11y.Accessible)
	if !ok {
		t.Fatal("status dot must implement a11y.Accessible")
	}
	if got := acc.AccessibilityLabel(); got != "Busy" {
		t.Fatalf("label = %q, want %q", got, "Busy")
	}
	if !acc.AccessibilityState().Busy {
		t.Fatal("busy dot must report State.Busy")
	}

	labelled, _ := newTestStatusDot(t, StatusDotLabel("Writing changes"))
	acc = any(labelled).(a11y.Accessible)
	if got := acc.AccessibilityLabel(); got != "Writing changes" {
		t.Fatalf("label = %q, want %q", got, "Writing changes")
	}
	if got := acc.AccessibilityRole(); got != a11y.RoleStatusBar {
		t.Fatalf("role = %v, want RoleStatusBar", got)
	}

	okDot, _ := newTestStatusDot(t, StatusDotVariant(StatusOK))
	if got := any(okDot).(a11y.Accessible).AccessibilityLabel(); got != "OK" {
		t.Fatalf("ok label = %q, want %q", got, "OK")
	}
}

func TestStatusDotClickableBecomesButton(t *testing.T) {
	w, _ := newTestStatusDot(t, StatusDotOnClick(func() {}))
	if !w.IsFocusable() {
		t.Fatal("clickable dot must be focusable")
	}
	if got := w.AccessibilityRole(); got != a11y.RoleButton {
		t.Fatalf("role = %v, want RoleButton", got)
	}
	if acts := w.AccessibilityActions(); len(acts) != 1 || acts[0] != a11y.ActionClick {
		t.Fatalf("actions = %v, want [ActionClick]", acts)
	}
	if got := w.AccessibilityHint(); got != "Activates" {
		t.Fatalf("hint = %q, want %q", got, "Activates")
	}

	// A plain dot stays an image and is not a focus target.
	bare, _ := newTestStatusDot(t)
	if bare.IsFocusable() {
		t.Fatal("plain dot must not be focusable")
	}
	if got := bare.AccessibilityRole(); got != a11y.RoleImage {
		t.Fatalf("plain role = %v, want RoleImage", got)
	}
}

func TestStatusDotKeyboardActivates(t *testing.T) {
	calls := 0
	w, ctx := newTestStatusDot(t, StatusDotOnClick(func() { calls++ }))
	w.SetFocused(true)

	w.Event(ctx, event.NewKeyEvent(event.KeyPress, event.KeyEnter, 0, event.ModNone))
	if calls != 0 {
		t.Fatalf("Enter press fired before release")
	}
	w.Event(ctx, event.NewKeyEvent(event.KeyRelease, event.KeyEnter, 0, event.ModNone))
	if calls != 1 {
		t.Fatalf("Enter activated %d times, want 1", calls)
	}

	w.Event(ctx, event.NewKeyEvent(event.KeyPress, event.KeySpace, 0, event.ModNone))
	w.Event(ctx, event.NewKeyEvent(event.KeyRelease, event.KeySpace, 0, event.ModNone))
	if calls != 2 {
		t.Fatalf("Space activated %d times total, want 2", calls)
	}
}

func TestStatusDotClickActivatesOnRelease(t *testing.T) {
	calls := 0
	w, ctx := newTestStatusDot(t, StatusDotOnClick(func() { calls++ }))
	at := geometry.Pt(w.Bounds().Width()/2, w.Bounds().Height()/2)

	w.Event(ctx, &event.MouseEvent{
		MouseType: event.MousePress, Button: event.ButtonLeft, Buttons: event.ButtonStateLeft, Position: at,
	})
	if calls != 0 {
		t.Fatalf("press fired before release")
	}
	w.Event(ctx, &event.MouseEvent{
		MouseType: event.MouseRelease, Button: event.ButtonLeft, Position: at,
	})
	if calls != 1 {
		t.Fatalf("click fired %d times, want 1", calls)
	}
}

func TestStatusDotClickActivatesWithoutTakingFocus(t *testing.T) {
	calls := 0
	w, ctx := newTestStatusDot(t, StatusDotOnClick(func() { calls++ }))
	target := newTestFocusTarget(ctx)
	at := geometry.Pt(w.Bounds().Width()/2, w.Bounds().Height()/2)

	w.Event(ctx, &event.MouseEvent{
		MouseType: event.MousePress, Button: event.ButtonLeft, Buttons: event.ButtonStateLeft, Position: at,
	})
	w.Event(ctx, &event.MouseEvent{
		MouseType: event.MouseRelease, Button: event.ButtonLeft, Position: at,
	})
	if calls != 1 {
		t.Fatalf("click fired %d times, want 1", calls)
	}
	// A pointer press must not move keyboard focus (macOS-style): focus stays on
	// the already-focused widget.
	if got := ctx.FocusedWidget(); got != target {
		t.Fatalf("pointer press moved focus to %p, want it to stay on %p", got, target)
	}
}

func TestStatusDotTooltipShowsAndHides(t *testing.T) {
	w, _ := newTestStatusDot(t, StatusDotTooltip("Saved"))
	ctx := widget.NewContext()
	om := &overlayRecorder{}
	ctx.SetOverlayManager(om)

	w.showTip(ctx)
	if !w.tipOpen {
		t.Fatal("tip did not open")
	}
	if om.pushed == nil {
		t.Fatal("showTip did not push an overlay")
	}
	w.hideTip(ctx)
	if w.tipOpen {
		t.Fatal("tip did not close")
	}
	if om.removed == nil {
		t.Fatal("hideTip did not remove the overlay")
	}
}

func TestStatusDotNoTooltipHookWhenNotSet(t *testing.T) {
	w, _ := newTestStatusDot(t)
	ctx := widget.NewContext()
	om := &overlayRecorder{}
	ctx.SetOverlayManager(om)
	w.showTip(ctx)
	if w.tipOpen {
		t.Fatal("tip opened without a tooltip string")
	}
	if om.pushed != nil {
		t.Fatal("no tooltip string must push nothing")
	}
}

func TestStatusDotMotionReplacesStaleTooltipOnRebuild(t *testing.T) {
	motion := NewMotionState()
	ctx := widget.NewContext()
	om := &overlayRecorder{}
	ctx.SetOverlayManager(om)

	build := func(c widget.Context) *statusDotWidget {
		w, ok := StatusDot(tasteful.New(),
			StatusDotLabel("on"),
			StatusDotTooltip("Daemon status"),
			StatusDotMotion(motion, "status:daemon"),
		).(*statusDotWidget)
		if !ok {
			t.Fatalf("StatusDot returned %T, want *statusDotWidget", w)
		}
		size := w.Layout(c, geometry.Loose(geometry.Sz(300, 40)))
		w.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
		return w
	}

	old := build(ctx)
	old.showTip(ctx)
	oldTip := om.pushed
	if oldTip == nil {
		t.Fatal("old dot did not push a tooltip")
	}

	// Rebuilding the tree creates a new dot with the same key. Its Layout drops
	// the previous build's overlay so it cannot linger stale or be stacked.
	rebuilt := build(ctx)
	if om.removed != oldTip {
		t.Fatalf("rebuilt dot Layout removed %p, want old tooltip %p", om.removed, oldTip)
	}
	if rebuilt.tipOpen {
		t.Fatal("rebuilt dot should not claim the old overlay; hover enter reopens it")
	}

	// Replay enter pushes exactly one fresh overlay.
	rebuilt.showTip(ctx)
	if om.pushed == nil || om.pushed == oldTip {
		t.Fatalf("rebuilt dot did not push a fresh tooltip (pushed=%p old=%p)", om.pushed, oldTip)
	}
	rebuilt.hideTip(ctx)
	if rebuilt.tipOpen {
		t.Fatal("tooltip did not close after leave")
	}

	// A rebuild after the tooltip closed has no stale overlay to remove.
	om.removed = nil
	_ = build(ctx)
	if om.removed != nil {
		t.Fatalf("Layout removed %p after tooltip was already closed", om.removed)
	}
}
