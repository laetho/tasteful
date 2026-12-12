package component

import (
	"strings"
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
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

// narrowSegmented lays out a control at the given width and returns it and
// its size.
func narrowSegmented(t *testing.T, width float32, opts ...SegmentedOption) (*segmentedWidget, geometry.Size) {
	t.Helper()
	w, ok := Segmented(tasteful.New(), opts...).(*segmentedWidget)
	if !ok {
		t.Fatalf("Segmented returned %T, want *segmentedWidget", w)
	}
	size := w.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(width, 60)))
	w.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return w, size
}

func TestSegmentedTightensPaddingAtNarrowWidth(t *testing.T) {
	w, size := narrowSegmented(t, 160, SegmentedItems("Day", "Week", "Month"))
	if size.Width > 160 {
		t.Fatalf("width = %v, want <= 160", size.Width)
	}
	if w.padX != tasteful.SpaceXS {
		t.Errorf("padX = %v, want SpaceXS (%v)", w.padX, tasteful.SpaceXS)
	}
	for _, s := range w.labelTexts {
		if strings.Contains(s, "…") {
			t.Errorf("label %q unexpectedly truncated at this width", s)
		}
	}
}

func TestSegmentedTruncatesLabelsAtVeryNarrowWidth(t *testing.T) {
	w, size := narrowSegmented(t, 120,
		SegmentedItems("Connection", "Appearance", "Catalog", "Advanced"))
	if size.Width > 120 {
		t.Fatalf("width = %v, want <= 120", size.Width)
	}

	// The labels must be truncated with an ellipsis, and the drawn widths must
	// be equal shares that fit the track.
	truncated := false
	for _, s := range w.labelTexts {
		if s == "" {
			t.Fatal("a label was truncated to empty")
		}
		if strings.Contains(s, "…") {
			truncated = true
		}
	}
	if !truncated {
		t.Error("expected at least one truncated label at 120px")
	}

	var sum float32
	for _, wd := range w.widths {
		sum += wd
	}
	if sum+2*segmentedInset > 120.01 {
		t.Errorf("drawn widths sum %v overflow the 120px track", sum)
	}
}

func TestSegmentedTruncatedLabelsAlwaysIndicate(t *testing.T) {
	// A truncated label must never render as a bare glyph prefix (the reported
	// "Week" cut to "We" with no ellipsis): every shortened label ends in an
	// ellipsis and is a prefix of the original text.
	w, _ := narrowSegmented(t, 90, SegmentedItems("Day", "Week", "Month"))
	orig := []string{"Day", "Week", "Month"}
	for i, got := range w.labelTexts {
		if got == orig[i] {
			continue
		}
		if !strings.HasSuffix(got, "…") {
			t.Errorf("label %d = %q: shortened without an ellipsis", i, got)
		}
		if r := []rune(got); r[len(r)-1] == '…' && !strings.HasPrefix(orig[i], strings.TrimSuffix(got, "…")) {
			t.Errorf("label %d = %q is not a prefix of %q", i, got, orig[i])
		}
	}
}

func TestSegmentedIndexAtUsesDrawnWidths(t *testing.T) {
	w, size := narrowSegmented(t, 80, SegmentedItems("A", "B", "C", "D"))
	if size.Width > 80 {
		t.Fatalf("width = %v, want <= 80", size.Width)
	}
	// A press at the right edge of the last drawn segment must hit the last item.
	right := size.Width - segmentedInset - 2
	if got := w.indexAt(right); got != len(w.cfg.items)-1 {
		t.Fatalf("indexAt(%v) = %d, want %d (last segment)", right, got, len(w.cfg.items)-1)
	}
}

func TestSegmentedSmallGeometry(t *testing.T) {
	def, _ := newTestSegmented(t, SegmentedItems("A", "B", "C"))
	small, _ := newTestSegmented(t, SegmentedItems("A", "B", "C"), SegmentedSize(SegmentedSizeSmall))

	// The small control is shorter and uses tighter padding than the default.
	if small.Bounds().Height() >= def.Bounds().Height() {
		t.Errorf("small height %v, want < default %v", small.Bounds().Height(), def.Bounds().Height())
	}
	if small.inset != segmentedSmallInset || small.baseHeight != segmentedSmallHeight || small.itemPadX != segmentedSmallItemPadX {
		t.Errorf("small geometry = (%v,%v,%v), want (%v,%v,%v)",
			small.inset, small.baseHeight, small.itemPadX,
			segmentedSmallInset, segmentedSmallHeight, segmentedSmallItemPadX)
	}
	if small.cfg.fontSize >= def.cfg.fontSize {
		t.Errorf("small font %v, want < default %v", small.cfg.fontSize, def.cfg.fontSize)
	}
	// The default is unchanged: it keeps the package base geometry.
	if def.inset != segmentedInset || def.baseHeight != segmentedHeight || def.itemPadX != segmentedItemPadX {
		t.Errorf("default geometry changed = (%v,%v,%v)", def.inset, def.baseHeight, def.itemPadX)
	}
}

func TestSegmentedSmallLayoutFits(t *testing.T) {
	// A nested small control lays out within a narrow column (the settings
	// content width at 900px with the catalog drawer open) without overflowing.
	w, size := narrowSegmented(t, 340, SegmentedSize(SegmentedSizeSmall), SegmentedQuiet(true),
		SegmentedItems("Connection", "Model", "Models", "Catalog"))
	if size.Width > 340 {
		t.Fatalf("width = %v, want <= 340", size.Width)
	}
	if w.Bounds().Width() > 340 {
		t.Errorf("bounds width %v, want <= 340", w.Bounds().Width())
	}
	if size.Height < segmentedSmallHeight {
		t.Errorf("height = %v, want >= %v", size.Height, segmentedSmallHeight)
	}
}

func TestSegmentedQuietInputStillWorks(t *testing.T) {
	var calls []int
	w, ctx := newTestSegmented(t,
		SegmentedItems("A", "B", "C"),
		SegmentedSize(SegmentedSizeSmall),
		SegmentedQuiet(true),
		SegmentedOnChange(func(i int) { calls = append(calls, i) }),
	)
	if !w.cfg.quiet {
		t.Error("quiet flag not set")
	}
	w.SetFocused(true)
	w.Event(ctx, &event.KeyEvent{KeyType: event.KeyPress, Key: event.KeyRight})
	if w.cfg.selected != 1 {
		t.Errorf("selected = %d, want 1", w.cfg.selected)
	}
	if len(calls) != 1 || calls[0] != 1 {
		t.Errorf("onChange = %v, want [1]", calls)
	}
}
