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

// newTestListRow builds a laid-out ListRow and returns the pressable, its row
// body, and a fresh context.
func newTestListRow(t *testing.T, opts ...ListRowOption) (*PressableWidget, *listRowBody, widget.Context) {
	t.Helper()
	p := ListRow(tasteful.New(), opts...)
	ctx := widget.NewContext()
	size := p.Layout(ctx, geometry.Loose(geometry.Sz(320, 100)))
	p.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	body, ok := p.child.(*listRowBody)
	if !ok {
		t.Fatalf("ListRow child is %T, want *listRowBody", p.child)
	}
	return p, body, ctx
}

func TestListRowReturnsPressable(t *testing.T) {
	p, _, _ := newTestListRow(t, ListRowTitle("Open"))
	if p == nil {
		t.Fatal("ListRow returned nil")
	}
}

func TestListRowUsesTokenSizes(t *testing.T) {
	theme := tasteful.New()
	_, body, _ := newTestListRow(t, ListRowTitle("Design review"), ListRowSubtitle("project: tasteful"))

	if body.titleText == nil {
		t.Fatal("titleText is nil")
	}
	if got := body.titleText.Style().FontSize; got != theme.FontSize(tasteful.SizeBody) {
		t.Fatalf("title font = %v, want %v (SizeBody)", got, theme.FontSize(tasteful.SizeBody))
	}
	if body.subtitleText == nil {
		t.Fatal("subtitleText is nil")
	}
	if got := body.subtitleText.Style().FontSize; got != theme.FontSize(tasteful.SizeHint) {
		t.Fatalf("subtitle font = %v, want %v (SizeHint)", got, theme.FontSize(tasteful.SizeHint))
	}
	if body.subtitleText.Style().Color != body.cs.TextSecondary {
		t.Fatalf("subtitle colour not TextSecondary")
	}
}

func TestListRowTitleColourOnSelected(t *testing.T) {
	_, plain, _ := newTestListRow(t, ListRowTitle("Open"))
	if got := plain.titleColor(); got != plain.cs.Text {
		t.Fatalf("plain title colour = %v, want Text", got)
	}
	_, sel, _ := newTestListRow(t, ListRowTitle("Open"), ListRowSelected(true))
	if got := sel.titleColor(); got != sel.cs.RowSelectedText {
		t.Fatalf("selected title colour = %v, want RowSelectedText", got)
	}
}

func TestListRowTruncatesLongTitle(t *testing.T) {
	long := strings.Repeat("A very long row title ", 20)
	_, body, _ := newTestListRow(t, ListRowTitle(long), ListRowSubtitle(long))
	if body.titleText == nil {
		t.Fatal("titleText is nil")
	}
	if content := body.titleText.Content(); !strings.HasSuffix(content, "…") {
		t.Fatalf("title was not truncated: %q", content)
	}
	if content := body.subtitleText.Content(); !strings.HasSuffix(content, "…") {
		t.Fatalf("subtitle was not truncated: %q", content)
	}
}

func TestListRowShortTitleNotTruncated(t *testing.T) {
	_, body, _ := newTestListRow(t, ListRowTitle("Short title"))
	if content := body.titleText.Content(); content != "Short title" {
		t.Fatalf("short title modified to %q", content)
	}
}

func TestListRowAccessibilityAndClick(t *testing.T) {
	calls := 0
	p, _, ctx := newTestListRow(t, ListRowTitle("Open"), ListRowOnClick(func() { calls++ }))

	var acc a11y.Accessible = p
	if acc.AccessibilityRole() != a11y.RoleButton {
		t.Fatalf("role = %v, want RoleButton", acc.AccessibilityRole())
	}
	if got := acc.AccessibilityLabel(); got != "Open" {
		t.Fatalf("label = %q, want %q (defaults to title)", got, "Open")
	}

	at := geometry.Pt(p.Bounds().Width()/2, p.Bounds().Height()/2)
	p.Event(ctx, &event.MouseEvent{
		MouseType: event.MousePress, Button: event.ButtonLeft, Buttons: event.ButtonStateLeft, Position: at,
	})
	p.Event(ctx, &event.MouseEvent{
		MouseType: event.MouseRelease, Button: event.ButtonLeft, Position: at,
	})
	if calls != 1 {
		t.Fatalf("row clicked %d times, want 1", calls)
	}
}

func TestListRowClickActivatesWithoutTakingFocus(t *testing.T) {
	calls := 0
	p, _, ctx := newTestListRow(t, ListRowTitle("Open"), ListRowOnClick(func() { calls++ }))
	target := newTestFocusTarget(ctx)
	at := geometry.Pt(p.Bounds().Width()/2, p.Bounds().Height()/2)

	p.Event(ctx, &event.MouseEvent{
		MouseType: event.MousePress, Button: event.ButtonLeft, Buttons: event.ButtonStateLeft, Position: at,
	})
	p.Event(ctx, &event.MouseEvent{
		MouseType: event.MouseRelease, Button: event.ButtonLeft, Position: at,
	})
	if calls != 1 {
		t.Fatalf("row clicked %d times, want 1", calls)
	}
	// A pointer press must not move keyboard focus (macOS-style): clicking a keyed
	// rail row leaves focus where it was instead of stealing it.
	if got := ctx.FocusedWidget(); got != target {
		t.Fatalf("pointer press moved focus to %p, want it to stay on %p", got, target)
	}
}

func TestListRowLabelOverride(t *testing.T) {
	p, _, _ := newTestListRow(t, ListRowTitle("Open"), ListRowLabel("Open the file"))
	var acc a11y.Accessible = p
	if got := acc.AccessibilityLabel(); got != "Open the file" {
		t.Fatalf("label = %q, want %q", got, "Open the file")
	}
}

func TestListRowFocusKey(t *testing.T) {
	p, _, _ := newTestListRow(t, ListRowTitle("Open"), ListRowFocusKey("chat:abc"))
	if got := p.FocusKey(); got != "chat:abc" {
		t.Fatalf("FocusKey = %q, want %q", got, "chat:abc")
	}
	if p, _, _ := newTestListRow(t, ListRowTitle("Open")); p.FocusKey() != "" {
		t.Fatalf("unset FocusKey = %q, want empty", p.FocusKey())
	}
}
