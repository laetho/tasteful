package component

import (
	"strings"
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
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

func TestListRowDefaultPaddingTokened(t *testing.T) {
	_, body, _ := newTestListRow(t, ListRowTitle("Open"))
	if body.cfg.padX != tasteful.SpaceM || body.cfg.padY != tasteful.SpaceS {
		t.Fatalf("default padding = (%v,%v), want (SpaceM,SpaceS)=(%v,%v)",
			body.cfg.padX, body.cfg.padY, tasteful.SpaceM, tasteful.SpaceS)
	}
	if body.cfg.sideGap != tasteful.SpaceS {
		t.Fatalf("default sideGap = %v, want SpaceS (%v)", body.cfg.sideGap, tasteful.SpaceS)
	}
}

func TestListRowPaddingOverridesTokens(t *testing.T) {
	_, body, _ := newTestListRow(t,
		ListRowTitle("Open"),
		ListRowPadding(4, 0),
		ListRowTitleGap(0),
	)
	if body.cfg.padX != 4 || body.cfg.padY != 0 {
		t.Fatalf("padding = (%v,%v), want (4,0)", body.cfg.padX, body.cfg.padY)
	}
	if body.cfg.sideGap != 0 {
		t.Fatalf("sideGap = %v, want 0", body.cfg.sideGap)
	}
	// sideGap 0 with no leading icon puts the title flush at padX.
	if left := body.titleR.Min.X; left != body.cfg.padX {
		t.Fatalf("title left = %v, want padX (%v)", left, body.cfg.padX)
	}
}

func TestListRowZeroPaddingAlignsTitle(t *testing.T) {
	// A no-leading, no-padding, no-gap row puts its title at the content edge,
	// so it can line up with a plain text section label rendered beside it.
	_, body, _ := newTestListRow(t, ListRowTitle("Open"), ListRowPadding(0, 0), ListRowTitleGap(0))
	if left := body.titleR.Min.X; left != 0 {
		t.Fatalf("title left = %v, want 0 (flush with content edge)", left)
	}
}

func TestListRowTruncateRowTextStaysSingleLine(t *testing.T) {
	long := strings.Repeat("A very long row title ", 20)
	for _, width := range []float32{60, 120, 200, 300} {
		got := truncateRowText(long, 13, width)
		charW := float32(13) * 0.6
		if n := len([]rune(got)); n > int(width/charW) {
			t.Fatalf("truncateRowText(%v) = %d runes, more than one line allows (%d)", width, n, int(width/charW))
		}
		if rowTextWidth(got, 13) > width {
			t.Fatalf("truncateRowText(%v) = %q, width %v > %v", width, got, rowTextWidth(got, 13), width)
		}
		if !strings.HasSuffix(got, "…") {
			t.Fatalf("truncateRowText(%v) did not append an ellipsis: %q", width, got)
		}
	}
}

func TestListRowTruncatedTitleFillsToTrailingAction(t *testing.T) {
	// The trailing action's left edge is at size.Width - padX - trailingW. A
	// truncated title must fill the text column up to that edge minus the side
	// gap (to within a character), and stay a single line.
	trailing := primitives.Box().Width(50).Height(18)
	long := strings.Repeat("Design review notes with the platform", 3)
	p := ListRow(tasteful.New(), ListRowTitle(long), ListRowTrailing(trailing))
	ctx := widget.NewContext()
	size := p.Layout(ctx, geometry.Loose(geometry.Sz(300, 100)))
	body := p.child.(*listRowBody)

	contentW := size.Width - 2*body.cfg.padX
	trailingW := body.trailingR.Width()
	textW := contentW - trailingW - 2*body.cfg.sideGap // leading width is 0

	titleW := body.titleSize.Width
	if titleW > textW+0.01 {
		t.Fatalf("title width %v exceeds text column %v", titleW, textW)
	}
	// Fills to within a character of the action's left edge minus the gap.
	gap := (size.Width - body.cfg.padX - trailingW) - (body.cfg.padX + body.cfg.sideGap + titleW)
	if gap > body.cfg.sideGap+13*0.6+0.01 {
		t.Fatalf("gap between title and action = %v, want <= sideGap+char (%v)", gap, body.cfg.sideGap+13*0.6)
	}
	// Single line: the row content height is one title line (not two).
	if body.titleSize.Height > 13*1.2+0.01 {
		t.Fatalf("title height = %v, expected one line (~%v); title wrapped", body.titleSize.Height, 13*1.2)
	}
}

func TestListRowIndicatorAndMuted(t *testing.T) {
	p, sel, _ := newTestListRow(t, ListRowTitle("Open"), ListRowTitleSize(tasteful.SizeTitle), ListRowSelected(true), ListRowIndicator())
	if got := sel.titleColor(); got != sel.cs.Accent {
		t.Fatalf("indicator title colour = %v, want Accent", got)
	}
	if got := sel.titleText.Style().FontSize; got != tasteful.New().FontSize(tasteful.SizeTitle) {
		t.Fatalf("title size = %v, want SizeTitle", got)
	}
	if got := p.fillColor(); got != SelectionTint(p.cs) {
		t.Fatalf("indicator fill = %v, want the selection tint", got)
	}
	_, muted, _ := newTestListRow(t, ListRowTitle("Open"), ListRowMuted(true))
	if got := muted.titleColor(); got != muted.cs.TextSecondary {
		t.Fatalf("muted title colour = %v, want TextSecondary", got)
	}
}

// TestListRowTrailingButtonGetsItsClick: a click on the trailing action
// button runs the button, not the row. The row used to take every pointer
// event, so the action was unreachable by mouse.
func TestListRowTrailingButtonGetsItsClick(t *testing.T) {
	rowClicks, actionClicks := 0, 0
	action := button.New(
		button.TextOpt("…"),
		button.VariantOpt(button.TextOnly),
		button.OnClick(func() { actionClicks++ }),
	)
	p, body, ctx := newTestListRow(t,
		ListRowTitle("Design review"),
		ListRowTrailing(action),
		ListRowOnClick(func() { rowClicks++ }),
	)
	click := func(at geometry.Point) {
		p.Event(ctx, event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, at, at, event.ModNone))
		p.Event(ctx, event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, at, at, event.ModNone))
	}
	r := body.trailingR
	click(geometry.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2))
	if actionClicks != 1 || rowClicks != 0 {
		t.Fatalf("click on the action: action=%d row=%d, want 1 and 0", actionClicks, rowClicks)
	}
	click(geometry.Pt(body.titleR.Min.X+2, (body.titleR.Min.Y+body.titleR.Max.Y)/2))
	if actionClicks != 1 || rowClicks != 1 {
		t.Fatalf("click on the title: action=%d row=%d, want 1 and 1", actionClicks, rowClicks)
	}
}

// TestListRowTrailingOnHover: the trailing widget is hidden (and not
// clickable) until the row is hovered or focused.
func TestListRowTrailingOnHover(t *testing.T) {
	actionClicks := 0
	action := button.New(button.TextOpt("…"), button.OnClick(func() { actionClicks++ }))
	p, body, ctx := newTestListRow(t, ListRowTitle("Row"), ListRowTrailing(action), ListRowTrailingOnHover())
	if p.TrailingShown() {
		t.Fatal("trailing shows before hover")
	}
	at := body.trailingR.Min.Add(geometry.Pt(2, 2))
	p.Event(ctx, event.NewMouseEvent(event.MouseEnter, event.ButtonNone, 0, at, at, event.ModNone))
	if !p.TrailingShown() {
		t.Fatal("trailing hidden while hovered")
	}
	p.Event(ctx, event.NewMouseEvent(event.MouseLeave, event.ButtonNone, 0, at, at, event.ModNone))
	if p.TrailingShown() {
		t.Fatal("trailing still shows after the pointer left")
	}
	p.SetFocused(true)
	if !p.TrailingShown() {
		t.Fatal("trailing hidden while the row has keyboard focus")
	}
	plain, _, _ := newTestListRow(t, ListRowTitle("Row"), ListRowTrailing(button.New(button.TextOpt("…"))))
	if !plain.TrailingShown() {
		t.Fatal("trailing without TrailingOnHover must always show")
	}
}
