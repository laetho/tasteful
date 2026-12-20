package component

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// findExpandableLabel walks a widget tree for a descendant whose accessibility
// label matches, so tests can locate the toggle Link without knowing its type.
func findExpandableLabel(w widget.Widget, label string) widget.Widget {
	if w == nil {
		return nil
	}
	if a, ok := w.(interface{ AccessibilityLabel() string }); ok && a.AccessibilityLabel() == label {
		return w
	}
	for _, c := range w.Children() {
		if f := findExpandableLabel(c, label); f != nil {
			return f
		}
	}
	return nil
}

const expandableTestText = "go test ./internal/parser/... ./internal/codegen/... ./internal/workflow/... ./dramabrain/... && go vet ./internal/... && gofmt -l ./internal/ui/... ./dramabrain/... && golangci-lint run --config .golangci.yml"

// TestExpandableTextShortNoToggle: text that fits within the clamp shows no
// toggle and is not clamped.
func TestExpandableTextShortNoToggle(t *testing.T) {
	theme := tasteful.New()
	e := ExpandableText(theme, "run_command · go test ./internal/parser/...")
	size := e.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(600, 600)))
	if size.Height <= 0 {
		t.Fatalf("short text laid out to height %v, want > 0", size.Height)
	}
	ch := e.Children()
	if len(ch) != 1 {
		t.Fatalf("short text children = %d, want 1 (no toggle)", len(ch))
	}
	if findExpandableLabel(e, "Show more") != nil || findExpandableLabel(e, "Show less") != nil {
		t.Fatal("short text unexpectedly offers a toggle")
	}
}

// TestExpandableTextWideFitsNarrowClamps: the same long text fits on one line
// at a wide width (no toggle) and wraps past the clamp at a narrow width, where
// it is clamped and offers a "Show more" toggle — decided at layout time.
func TestExpandableTextWideFitsNarrowClamps(t *testing.T) {
	theme := tasteful.New()
	e := ExpandableText(theme, expandableTestText, ExpandableTextMaxLines(3))

	wide := e.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(1400, 1000)))
	if findExpandableLabel(e, "Show more") != nil {
		t.Fatal("wide text should fit and offer no toggle")
	}

	narrow := e.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(220, 1000)))
	if findExpandableLabel(e, "Show more") == nil {
		t.Fatal("narrow text should be clamped and offer Show more")
	}
	if narrow.Height <= wide.Height {
		t.Fatalf("narrow height %v, want > wide %v (narrow should wrap more)", narrow.Height, wide.Height)
	}
}

// TestExpandableTextExpandedFullHeight: an expanded block shows the full text
// (taller than the collapsed clamp) at the same narrow width.
func TestExpandableTextExpandedFullHeight(t *testing.T) {
	theme := tasteful.New()
	collapsed := ExpandableText(theme, expandableTestText, ExpandableTextMaxLines(2))
	expanded := ExpandableText(theme, expandableTestText, ExpandableTextMaxLines(2), ExpandableTextExpanded(true))

	collapsedSize := collapsed.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(220, 2000)))
	expandedSize := expanded.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(220, 2000)))

	if expandedSize.Height <= collapsedSize.Height {
		t.Fatalf("expanded height %v, want > collapsed %v", expandedSize.Height, collapsedSize.Height)
	}
	if findExpandableLabel(expanded, "Show more") != nil {
		t.Fatal("expanded text should not offer Show more")
	}
}

// TestExpandableTextToggleOnClick: a real pointer click through the window path
// on the toggle calls OnToggle with the new expanded state.
func TestExpandableTextToggleOnClick(t *testing.T) {
	theme := tasteful.New()
	var got []bool
	e := ExpandableText(theme, expandableTestText,
		ExpandableTextMaxLines(2),
		ExpandableTextOnToggle(func(v bool) { got = append(got, v) }),
	)
	root := primitives.HBox(primitives.Box().Width(180), e).Padding(20)
	app := pointerApp(t, root, 320, 500)
	// The hosted window lays out but does not draw; draw once offscreen so the
	// container stamps its children's screen origins, as a real frame does.
	renderImage(t, app.Window().Root(), theme, 320, 500)

	toggle := findExpandableLabel(app.Window().Root(), "Show more")
	if toggle == nil {
		t.Fatal("no Show more toggle to click")
	}
	sb := toggle.(interface{ ScreenBounds() geometry.Rect }).ScreenBounds()
	x, y := (sb.Min.X+sb.Max.X)/2, (sb.Min.Y+sb.Max.Y)/2
	sendPointer(app, pointerDown(x, y), pointerUp(x, y))

	if len(got) != 1 || got[0] != true {
		t.Fatalf("onToggle = %v, want [true]", got)
	}
}
