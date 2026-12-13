package component

import (
	"strings"
	"testing"

	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// completionItems returns a small roster-like candidate pool with two harness
// groups, mirroring the dramallama @mention list.
func completionItems() []CompletionItem {
	return []CompletionItem{
		{ID: "opencode/explorer", Label: "explorer", Detail: "Explores codebases", Group: "OpenCode"},
		{ID: "opencode/build", Label: "build", Detail: "Builds and validates", Group: "OpenCode"},
		{ID: "pi", Label: "Pi", Detail: "Whole harness", Group: "Pi"},
	}
}

// newTestCompletion builds a valued TextArea wired to a completion with the given
// items, focused so its Event handler drives the completion.
func newTestCompletion(t *testing.T, items []CompletionItem, onSelect func(CompletionItem)) (*TextAreaWidget, *CompletionWidget) {
	t.Helper()
	sig := state.NewSignal[string]("")
	ta := TextArea(tasteful.New(), TextAreaValue(sig), TextAreaBare(), TextAreaPadding(0, 0))
	ta.SetFocused(true)
	c := TextAreaCompletion(tasteful.New(), ta, CompletionOnSelect(onSelect))
	c.SetItems(items)
	return ta, c
}

// completionCtx returns a context with the given window size and a recording
// overlay manager, so the popup's open/close paths run without a real window.
func completionCtx(window geometry.Size) (widget.Context, *popupOverlayRecorder) {
	ctx := widget.NewContext()
	ctx.SetWindowSize(window)
	om := &popupOverlayRecorder{}
	ctx.SetOverlayManager(om)
	return ctx, om
}

func TestTextAreaCompletionOpensOnTrigger(t *testing.T) {
	ta, c := newTestCompletion(t, completionItems(), nil)
	ctx, om := completionCtx(geometry.Sz(800, 600))

	if c.IsOpen() {
		t.Fatal("popup should start closed")
	}
	ta.Event(ctx, areaKey(event.Key(0), '@', false))
	if !c.IsOpen() {
		t.Fatal("typing @ should open the popup")
	}
	if om.pushed != c {
		t.Fatalf("opened widget = %+v, want the completion", om.pushed)
	}
	if got := len(c.Items()); got != 3 {
		t.Fatalf("open with no query should show every candidate; got %d", got)
	}
	if got := ta.valueString(); got != "@" {
		t.Fatalf("the trigger should still be inserted by the field; value = %q", got)
	}
}

func TestTextAreaCompletionFiltersAsYouType(t *testing.T) {
	ta, c := newTestCompletion(t, completionItems(), nil)
	ctx, _ := completionCtx(geometry.Sz(800, 600))

	ta.Event(ctx, areaKey(event.Key(0), '@', false))
	ta.Event(ctx, areaKey(event.Key(0), 'b', false))
	ids := itemIDs(c.Items())
	if len(ids) != 1 || ids[0] != "opencode/build" {
		t.Fatalf("filtered items = %v, want [opencode/build]", ids)
	}
	// A query with no match keeps a single placeholder row so the popup does not
	// vanish mid-typing.
	ta.Event(ctx, areaKey(event.Key(0), 'z', false))
	ta.Event(ctx, areaKey(event.Key(0), 'z', false))
	if got := len(c.Items()); got != 1 || c.Items()[0].ID != "\x00" {
		t.Fatalf("no-match query should show a placeholder; got %d items", got)
	}
}

func TestTextAreaCompletionGroupHeaders(t *testing.T) {
	_, c := newTestCompletion(t, completionItems(), nil)
	// Rebuild the rows for the unfiltered list and check the leading headers.
	c.items = completionItems()
	c.buildRows()
	headers := 0
	for _, r := range c.rows {
		if r.header {
			headers++
		}
	}
	if headers != 2 {
		t.Fatalf("expected 2 group headers, got %d", headers)
	}
}

func TestTextAreaCompletionUpDownSelects(t *testing.T) {
	var chosen CompletionItem
	ta, c := newTestCompletion(t, completionItems(), func(it CompletionItem) { chosen = it })
	ctx, _ := completionCtx(geometry.Sz(800, 600))

	ta.Event(ctx, areaKey(event.Key(0), '@', false))
	if c.Highlighted() != 0 {
		t.Fatalf("initial highlight = %d, want 0", c.Highlighted())
	}
	ta.Event(ctx, areaKey(event.KeyDown, 0, false))
	if c.Highlighted() != 1 {
		t.Fatalf("highlight after down = %d, want 1", c.Highlighted())
	}
	ta.Event(ctx, areaKey(event.KeyEnter, 0, false))
	if chosen.ID != "opencode/build" {
		t.Fatalf("chosen = %+v, want opencode/build", chosen)
	}
	if !strings.HasSuffix(ta.valueString(), "opencode/build ") {
		t.Fatalf("the accepted id should be inserted; value = %q", ta.valueString())
	}
	if c.IsOpen() {
		t.Fatal("select should close the popup")
	}
}

func TestTextAreaCompletionTabSelects(t *testing.T) {
	var chosen CompletionItem
	ta, c := newTestCompletion(t, completionItems(), func(it CompletionItem) { chosen = it })
	ctx, _ := completionCtx(geometry.Sz(800, 600))

	ta.Event(ctx, areaKey(event.Key(0), '@', false))
	ta.Event(ctx, areaKey(event.KeyTab, 0, false))
	if chosen.ID != "opencode/explorer" {
		t.Fatalf("Tab should select the first item: %+v", chosen)
	}
	if c.IsOpen() {
		t.Fatal("Tab should close the popup")
	}
}

func TestTextAreaCompletionEscapeCloses(t *testing.T) {
	ta, c := newTestCompletion(t, completionItems(), nil)
	ctx, _ := completionCtx(geometry.Sz(800, 600))

	ta.Event(ctx, areaKey(event.Key(0), '@', false))
	if !c.IsOpen() {
		t.Fatal("popup should be open")
	}
	ta.Event(ctx, areaKey(event.KeyEscape, 0, false))
	if c.IsOpen() {
		t.Fatal("Escape should close the popup")
	}
	if got := ta.valueString(); got != "@" {
		t.Fatalf("Escape must not edit the value; got %q", got)
	}
}

func TestTextAreaCompletionClosesOnSpace(t *testing.T) {
	ta, c := newTestCompletion(t, completionItems(), nil)
	ctx, _ := completionCtx(geometry.Sz(800, 600))

	ta.Event(ctx, areaKey(event.Key(0), '@', false))
	ta.Event(ctx, areaKey(event.Key(0), ' ', false))
	if c.IsOpen() {
		t.Fatal("a space should close the popup")
	}
	if got := ta.valueString(); got != "@ " {
		t.Fatalf("space should be inserted by the field; value = %q", got)
	}
}

func TestTextAreaCompletionClosedEnterSubmits(t *testing.T) {
	sig := state.NewSignal[string]("whoa")
	submitted := ""
	ta := TextArea(tasteful.New(), TextAreaValue(sig), TextAreaOnSubmit(func(v string) { submitted = v }))
	ta.SetFocused(true)
	// Install a completion; when closed its pre-handler must fall through so Enter
	// still submits.
	TextAreaCompletion(tasteful.New(), ta, CompletionOnSelect(func(CompletionItem) {}))
	if !ta.Event(nil, areaKey(event.KeyEnter, 0, false)) {
		t.Fatal("Enter should be consumed by the field (submit)")
	}
	if submitted != "whoa" {
		t.Fatalf("closed completion must not block Enter submit; submitted = %q", submitted)
	}
}

func TestTextAreaCompletionMovesCaretAwayCloses(t *testing.T) {
	ta, c := newTestCompletion(t, completionItems(), nil)
	ctx, _ := completionCtx(geometry.Sz(800, 600))

	ta.Event(ctx, areaKey(event.Key(0), '@', false))
	if !c.IsOpen() {
		t.Fatal("popup should be open")
	}
	// Left arrow moves the caret out of the mention, closing the popup but letting
	// the field perform the move.
	ta.Event(ctx, areaKey(event.KeyLeft, 0, false))
	if c.IsOpen() {
		t.Fatal("moving the caret should close the popup")
	}
	if ta.caret != 0 {
		t.Fatalf("left arrow should move the caret; caret = %d", ta.caret)
	}
}

// itemIDs extracts the stable IDs from a filtered item slice.
func itemIDs(items []CompletionItem) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.ID)
	}
	return out
}

// completionDrawCall records one DrawText call with its bounding rect.
type completionDrawCall struct {
	text   string
	bounds geometry.Rect
}

// completionRecordingCanvas records the bounds of every DrawText call, so a
// completion's two-line row layout can be asserted: the title and description
// must not overlap vertically and both must stay inside the popup, width-clamped.
type completionRecordingCanvas struct {
	*recordingCanvas
	calls []completionDrawCall
}

func (c *completionRecordingCanvas) DrawText(text string, b geometry.Rect, _ float32, _ widget.Color, _ bool, _ widget.TextAlign) {
	c.calls = append(c.calls, completionDrawCall{text, b})
}

func (c *completionRecordingCanvas) MeasureText(text string, fontSize float32, _ bool) float32 {
	return float32(len([]rune(text))) * fontSize * 0.5
}

// TestTextAreaCompletionTwoLineRowLayout asserts a candidate that carries a
// description is drawn as a two-line row (title above, muted description below,
// with no vertical overlap) and that every line is width-clamped inside the
// popup, with the long description ellipsized.
func TestTextAreaCompletionTwoLineRowLayout(t *testing.T) {
	ta, c := newTestCompletion(t, nil, nil)
	_ = ta
	c.items = []CompletionItem{{
		ID:     "opencode/explorer",
		Label:  "explorer",
		Detail: "Explores codebases to locate files, trace behavior and answer questions.",
		Group:  "opencode",
	}}
	c.buildRows()
	c.SetBounds(geometry.FromPointSize(geometry.Pt(0, 0), geometry.Sz(c.width(), c.contentHeight())))
	c.highlight = -1

	cv := &completionRecordingCanvas{recordingCanvas: &recordingCanvas{}}
	c.Draw(nil, cv)

	var label, detail completionDrawCall
	for _, call := range cv.calls {
		switch call.text {
		case "explorer":
			label = call
		}
		if strings.HasPrefix(call.text, "Explores") {
			detail = call
		}
	}
	if label.bounds.IsEmpty() {
		t.Fatal("no label was drawn")
	}
	if detail.bounds.IsEmpty() {
		t.Fatal("no description was drawn")
	}
	// The title sits in the top half and the description in the bottom half, so
	// the description starts at (or below) the title's bottom edge.
	if label.bounds.Max.Y > detail.bounds.Min.Y {
		t.Fatalf("label and description overlap vertically: label=%v detail=%v", label.bounds, detail.bounds)
	}
	// Both lines stay inside the popup.
	b := c.Bounds()
	if !rectWithin(label.bounds, b) {
		t.Fatalf("label exceeds popup: %v vs %v", label.bounds, b)
	}
	if !rectWithin(detail.bounds, b) {
		t.Fatalf("description exceeds popup: %v vs %v", detail.bounds, b)
	}
	// The long description is width-clamped with an ellipsis.
	if !strings.HasSuffix(detail.text, "…") {
		t.Fatalf("description not ellipsized: %q", detail.text)
	}
}

// rectWithin reports whether inner sits fully inside outer.
func rectWithin(inner, outer geometry.Rect) bool {
	return inner.Min.X >= outer.Min.X && inner.Min.Y >= outer.Min.Y &&
		inner.Max.X <= outer.Max.X && inner.Max.Y <= outer.Max.Y
}
