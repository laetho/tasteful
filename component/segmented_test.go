package component

import (
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful/theme"
)

func newTestSegmented(t *testing.T, opts ...SegmentedOption) (*segmentedWidget, widget.Context) {
	t.Helper()
	w, ok := Segmented(tasteful.New(), opts...).(*segmentedWidget)
	if !ok {
		t.Fatalf("Segmented returned %T, want *segmentedWidget", w)
	}
	ctx := widget.NewContext()
	size := w.Layout(ctx, geometry.Loose(geometry.Sz(400, 60)))
	w.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return w, ctx
}

func TestSegmentedLayout(t *testing.T) {
	empty := Segmented(tasteful.New())
	if size := empty.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(400, 60))); size.Width != 0 {
		t.Fatalf("empty segmented width = %v, want 0", size.Width)
	}

	one, _ := newTestSegmented(t, SegmentedItems("Solo"))
	three, _ := newTestSegmented(t, SegmentedItems("Canvas", "Split", "Preview"))

	if three.Bounds().Width() <= one.Bounds().Width() {
		t.Errorf("three items width %v <= one item width %v", three.Bounds().Width(), one.Bounds().Width())
	}
	want := 2 * segmentedInset
	for _, w := range three.widths {
		want += w
	}
	if three.Bounds().Width() != want {
		t.Errorf("width = %v, want %v (+ inset)", three.Bounds().Width(), want)
	}
	if three.Bounds().Height() < segmentedHeight {
		t.Errorf("height = %v, want >= %v", three.Bounds().Height(), segmentedHeight)
	}
}

func TestSegmentedInitialSelection(t *testing.T) {
	w, _ := newTestSegmented(t, SegmentedItems("A", "B", "C"), SegmentedSelected(1))
	if w.cfg.selected != 1 || w.anim != 1 {
		t.Fatalf("selected = %d anim = %v, want 1/1", w.cfg.selected, w.anim)
	}

	w, _ = newTestSegmented(t, SegmentedItems("A", "B"), SegmentedSelected(9))
	if w.cfg.selected != 0 {
		t.Fatalf("out-of-range selected = %d, want 0", w.cfg.selected)
	}
}

func TestSegmentedMouseSelect(t *testing.T) {
	var calls []int
	w, ctx := newTestSegmented(t,
		SegmentedItems("A", "B", "C"),
		SegmentedOnChange(func(i int) { calls = append(calls, i) }),
	)

	x := segmentedInset + w.widths[0] + w.widths[1]/2
	press := &event.MouseEvent{
		MouseType: event.MousePress,
		Button:    event.ButtonLeft,
		Buttons:   event.ButtonStateLeft,
		Position:  geometry.Pt(x, w.Bounds().Height()/2),
	}
	if !w.Event(ctx, press) {
		t.Fatal("press was not consumed")
	}
	if w.cfg.selected != 1 {
		t.Errorf("selected = %d, want 1", w.cfg.selected)
	}
	if len(calls) != 1 || calls[0] != 1 {
		t.Errorf("onChange calls = %v, want [1]", calls)
	}

	// Pressing the already-selected segment must not notify again.
	w.Event(ctx, press)
	if len(calls) != 1 {
		t.Errorf("onChange calls after re-press = %v, want [1]", calls)
	}

	// A press outside the control is ignored.
	outside := &event.MouseEvent{
		MouseType: event.MousePress,
		Button:    event.ButtonLeft,
		Buttons:   event.ButtonStateLeft,
		Position:  geometry.Pt(w.Bounds().Width()+20, 10),
	}
	if w.Event(ctx, outside) {
		t.Error("outside press was consumed")
	}
}

func TestSegmentedKeyboard(t *testing.T) {
	w, ctx := newTestSegmented(t, SegmentedItems("A", "B", "C"))
	w.SetFocused(true)

	key := func(k event.Key) {
		t.Helper()
		w.Event(ctx, &event.KeyEvent{KeyType: event.KeyPress, Key: k})
	}

	key(event.KeyRight)
	if w.cfg.selected != 1 {
		t.Fatalf("after Right selected = %d, want 1", w.cfg.selected)
	}
	key(event.KeyRight)
	key(event.KeyRight) // wraps to 0
	if w.cfg.selected != 0 {
		t.Fatalf("after wrap selected = %d, want 0", w.cfg.selected)
	}
	key(event.KeyLeft) // wraps back to 2
	if w.cfg.selected != 2 {
		t.Fatalf("after Left selected = %d, want 2", w.cfg.selected)
	}
	key(event.KeyHome)
	if w.cfg.selected != 0 {
		t.Fatalf("after Home selected = %d, want 0", w.cfg.selected)
	}
	key(event.KeyEnd)
	if w.cfg.selected != 2 {
		t.Fatalf("after End selected = %d, want 2", w.cfg.selected)
	}
}

func TestSegmentedDisabledIgnoresInput(t *testing.T) {
	var calls int
	w, ctx := newTestSegmented(t,
		SegmentedItems("A", "B"),
		SegmentedDisabled(true),
		SegmentedOnChange(func(int) { calls++ }),
	)
	w.SetFocused(true)

	press := &event.MouseEvent{
		MouseType: event.MousePress,
		Button:    event.ButtonLeft,
		Buttons:   event.ButtonStateLeft,
		Position:  geometry.Pt(segmentedInset+w.widths[0]+w.widths[1]/2, w.Bounds().Height()/2),
	}
	if w.Event(ctx, press) {
		t.Error("disabled control consumed a press")
	}
	w.Event(ctx, &event.KeyEvent{KeyType: event.KeyPress, Key: event.KeyRight})

	if w.cfg.selected != 0 || calls != 0 {
		t.Errorf("disabled control changed: selected=%d calls=%d", w.cfg.selected, calls)
	}
}

func TestSegmentedAccessibility(t *testing.T) {
	w, _ := newTestSegmented(t, SegmentedItems("Canvas", "Split"))
	var acc a11y.Accessible = w

	if got := acc.AccessibilityRole(); got != a11y.RoleRadioGroup {
		t.Errorf("role = %v, want %v", got, a11y.RoleRadioGroup)
	}
	if got := acc.AccessibilityLabel(); got != "Segmented control" {
		t.Errorf("label = %q, want default", got)
	}
	if got := acc.AccessibilityValue(); got != "Canvas" {
		t.Errorf("value = %q, want %q", got, "Canvas")
	}

	named, _ := newTestSegmented(t, SegmentedItems("A", "B"), SegmentedLabel("Timeline scale"))
	if got := named.AccessibilityLabel(); got != "Timeline scale" {
		t.Errorf("label = %q, want %q", got, "Timeline scale")
	}
}

func TestSegmentedAnimationSettles(t *testing.T) {
	w, ctx := newTestSegmented(t, SegmentedItems("A", "B", "C"))
	w.SetFocused(true)
	w.Event(ctx, &event.KeyEvent{KeyType: event.KeyPress, Key: event.KeyRight})

	for range 40 {
		w.advance(ctx)
	}
	if w.anim != 1 {
		t.Errorf("anim = %v, want 1 after settling", w.anim)
	}
}
