package component

import (
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// popupMenuTestRows builds a menu mirroring the project-actions pattern from
// dramallama: two actions, a section header, a checked action, a disabled
// action, a separator and a final action with a shortcut.
func popupMenuTestRows() []MenuItem {
	return []MenuItem{
		ActionItem("New chat in project", nil),
		ActionItem("Add folder…", nil),
		HeaderItem("Scope"),
		CheckItem("Whole project", false, nil),
		func() MenuItem { it := ActionItem("Disabled item", nil); it.Disabled = true; return it }(),
		SeparatorItem(),
		func() MenuItem { it := ActionItem("Project memory", nil); it.Shortcut = "Ctrl+M"; return it }(),
	}
}

// rowCenterY returns the window-space Y at the vertical centre of row i, so
// pointer tests can target a row regardless of its actual height (headers and
// separators are shorter than actions).
func rowCenterY(m *PopupMenuWidget, i int) float32 {
	tops := m.tops()
	top := tops[i] - tops[m.scroll]
	return top + m.rows[i].height/2
}

// buildPopupTestMenu creates a menu laid out from the origin so row positions
// are predictable. Row height is fixed at 40 for easy arithmetic.
func buildPopupTestMenu(rows []MenuItem) *PopupMenuWidget {
	m := PopupMenu(tasteful.New(), rows, PopupMenuRowHeight(40))
	m.SetBounds(geometry.FromPointSize(geometry.Pt(0, 0), geometry.Sz(220, m.naturalSize().Height)))
	m.SetVisible(true)
	m.SetEnabled(true)
	return m
}

// openAtOrigin marks the menu open, sizes it from the origin and records overlay
// removals, so pointer/keyboard behaviour can be exercised without a window.
func openAtOrigin(t *testing.T, m *PopupMenuWidget, om *popupOverlayRecorder) {
	t.Helper()
	m.SetBounds(geometry.FromPointSize(geometry.Pt(0, 0), geometry.Sz(220, m.naturalSize().Height)))
	m.SetVisible(true)
	m.SetEnabled(true)
	m.open = true
	m.dismissFn = func() { om.removed = m }
}

func moveAt(m *PopupMenuWidget, x, y float32) {
	m.handleMouse(nil, event.NewMouseEvent(event.MouseMove, event.ButtonNone, 0,
		geometry.Pt(x, y), geometry.Pt(x, y), event.ModNone))
}

func leaveMenu(m *PopupMenuWidget) {
	m.handleMouse(nil, event.NewMouseEvent(event.MouseLeave, event.ButtonNone, 0,
		geometry.Pt(600, 600), geometry.Pt(600, 600), event.ModNone))
}

func pressAt(m *PopupMenuWidget, ctx widget.Context, x, y float32) bool {
	return m.handleMouse(ctx, event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft,
		geometry.Pt(x, y), geometry.Pt(x, y), event.ModNone))
}

func keyAt(ctx widget.Context, m *PopupMenuWidget, k event.Key) {
	m.handleKey(ctx, event.NewKeyEvent(event.KeyPress, k, 0, event.ModNone))
}

// popupOverlayRecorder records pushed/removed overlays so the menu's open and
// close paths can be exercised without a real window.
type popupOverlayRecorder struct {
	pushed    widget.Widget
	onDismiss func()
	removed   widget.Widget
}

func (m *popupOverlayRecorder) PushOverlay(w widget.Widget, onDismiss func()) {
	m.pushed = w
	m.onDismiss = onDismiss
}
func (m *popupOverlayRecorder) PopOverlay()                   {}
func (m *popupOverlayRecorder) RemoveOverlay(w widget.Widget) { m.removed = w }

// newPopupTestContext builds a context with the given window size and a
// recording overlay manager.
func newPopupTestContext(window geometry.Size) (widget.Context, *popupOverlayRecorder) {
	ctx := widget.NewContext()
	ctx.SetWindowSize(window)
	om := &popupOverlayRecorder{}
	ctx.SetOverlayManager(om)
	return ctx, om
}

func TestPopupMenu_HoverHighlightsOnlyEnabledAction(t *testing.T) {
	m := buildPopupTestMenu(popupMenuTestRows())

	moveAt(m, 100, rowCenterY(m, 0)) // row 0 (action)
	if m.highlight != 0 {
		t.Fatalf("highlight = %d, want 0 (action)", m.highlight)
	}

	moveAt(m, 100, rowCenterY(m, 2)) // row 2 (header)
	if m.highlight != -1 {
		t.Fatalf("header must never highlight: highlight = %d, want -1", m.highlight)
	}

	moveAt(m, 100, rowCenterY(m, 4)) // row 4 (disabled)
	if m.highlight != -1 {
		t.Fatalf("disabled item must never highlight: highlight = %d, want -1", m.highlight)
	}

	moveAt(m, 100, rowCenterY(m, 6)) // row 6 (action with shortcut)
	if m.highlight != 6 {
		t.Fatalf("highlight = %d, want 6 (action)", m.highlight)
	}
}

func TestPopupMenu_LeaveClearsHover(t *testing.T) {
	m := buildPopupTestMenu(popupMenuTestRows())
	moveAt(m, 100, 24)
	if m.highlight != 0 {
		t.Fatalf("expected highlight before leave, got %d", m.highlight)
	}
	leaveMenu(m)
	if m.highlight != -1 {
		t.Fatalf("MouseLeave did not clear highlight: got %d", m.highlight)
	}
	moveAt(m, 100, 24)
	if m.highlight != 0 {
		t.Fatalf("expected highlight after re-enter, got %d", m.highlight)
	}
	// A move completely outside the menu also clears it.
	moveAt(m, 100, 9000)
	if m.highlight != -1 {
		t.Fatalf("out-of-bounds move did not clear highlight: got %d", m.highlight)
	}
}

func TestPopupMenu_HighlightNeverLandsOnNonAction(t *testing.T) {
	m := buildPopupTestMenu(popupMenuTestRows())
	// Directly requesting a header, separator or disabled item must not move
	// the highlight. (Index 3 is a *checked action*, which is selectable, so it
	// is not in this list.)
	for _, bad := range []int{2, 4, 5} {
		m.setHighlight(bad)
		if m.highlight != -1 {
			t.Fatalf("setHighlight(%d) = %d, want -1", bad, m.highlight)
		}
	}
	m.setHighlight(6) // action
	if m.highlight != 6 {
		t.Fatalf("setHighlight(action) = %d, want 6", m.highlight)
	}
}

func TestPopupMenu_KeyboardSkipsNonActionsAndWraps(t *testing.T) {
	ctx, _ := newPopupTestContext(geometry.Sz(400, 600))
	m := buildPopupTestMenu(popupMenuTestRows())
	m.open = true

	// Down from no highlight lands on the first action.
	keyAt(ctx, m, event.KeyDown)
	if m.highlight != 0 {
		t.Fatalf("first Down = %d, want 0", m.highlight)
	}
	keyAt(ctx, m, event.KeyDown)
	if m.highlight != 1 {
		t.Fatalf("second Down = %d, want 1", m.highlight)
	}
	// Down skips header(2) and disabled(4) to land on action(3).
	keyAt(ctx, m, event.KeyDown)
	if m.highlight != 3 {
		t.Fatalf("third Down = %d, want 3 (skips header + disabled)", m.highlight)
	}
	// Down skips separator(5) to land on action(6).
	keyAt(ctx, m, event.KeyDown)
	if m.highlight != 6 {
		t.Fatalf("fourth Down = %d, want 6 (skips separator)", m.highlight)
	}
	// Down wraps to the first action.
	keyAt(ctx, m, event.KeyDown)
	if m.highlight != 0 {
		t.Fatalf("wrapped Down = %d, want 0", m.highlight)
	}
	// Up wraps to the last action.
	keyAt(ctx, m, event.KeyUp)
	if m.highlight != 6 {
		t.Fatalf("wrapped Up = %d, want 6", m.highlight)
	}
	// Home / End.
	keyAt(ctx, m, event.KeyHome)
	if m.highlight != 0 {
		t.Fatalf("Home = %d, want 0", m.highlight)
	}
	keyAt(ctx, m, event.KeyEnd)
	if m.highlight != 6 {
		t.Fatalf("End = %d, want 6", m.highlight)
	}
}

func TestPopupMenu_EnterSelectsAndCloses(t *testing.T) {
	ctx, om := newPopupTestContext(geometry.Sz(400, 600))
	fired := ""
	closed := false
	m := PopupMenu(tasteful.New(), []MenuItem{
		ActionItem("First", func() { fired = "first" }),
		ActionItem("Second", func() { fired = "second" }),
	}, PopupMenuRowHeight(40), PopupMenuOnClose(func() { closed = true }))
	openAtOrigin(t, m, om)

	m.highlight = 1
	keyAt(ctx, m, event.KeyEnter)
	if fired != "second" {
		t.Fatalf("Enter fired %q, want second", fired)
	}
	if m.open {
		t.Fatal("Enter did not close the menu")
	}
	if !closed {
		t.Fatal("PopupMenuOnClose was not called")
	}
	if om.removed == nil {
		t.Fatal("Enter did not remove the overlay")
	}
}

func TestPopupMenu_SpaceSelectsHighlightedActionViaKeyboard(t *testing.T) {
	ctx, om := newPopupTestContext(geometry.Sz(400, 600))
	fired := ""
	m := PopupMenu(tasteful.New(), []MenuItem{
		ActionItem("File", func() { fired = "file" }),
	}, PopupMenuRowHeight(40))
	openAtOrigin(t, m, om)

	m.highlight = 0
	keyAt(ctx, m, event.KeySpace)
	if fired != "file" {
		t.Fatalf("Space fired %q, want file", fired)
	}
	if m.open {
		t.Fatal("Space did not close the menu")
	}
	if om.removed == nil {
		t.Fatal("Space did not remove the overlay")
	}
}

func TestPopupMenu_ClickSelectsAndCloses(t *testing.T) {
	ctx, om := newPopupTestContext(geometry.Sz(400, 600))
	fired := ""
	m := PopupMenu(tasteful.New(), []MenuItem{
		ActionItem("File", func() { fired = "file" }),
	}, PopupMenuRowHeight(40))
	openAtOrigin(t, m, om)

	moveAt(m, 60, 24) // row 0 center
	if m.highlight != 0 {
		t.Fatalf("hover highlight = %d, want 0", m.highlight)
	}
	if !pressAt(m, ctx, 60, 24) {
		t.Fatal("click on an action should be consumed")
	}
	if fired != "file" {
		t.Fatalf("click fired %q, want file", fired)
	}
	if m.open {
		t.Fatal("click did not close the menu")
	}
	if om.removed == nil {
		t.Fatal("click did not remove the overlay")
	}
}

func TestPopupMenu_HeaderClickDoesNotDismiss(t *testing.T) {
	ctx, om := newPopupTestContext(geometry.Sz(400, 600))
	m := PopupMenu(tasteful.New(), []MenuItem{
		HeaderItem("Scope"),
		ActionItem("Close", nil),
	}, PopupMenuRowHeight(40))
	openAtOrigin(t, m, om)

	// Click on the header (row 0, padV 4 + half header height 12).
	if !pressAt(m, ctx, 60, 16) {
		t.Fatal("header click should be consumed (no dismissal)")
	}
	if !m.open {
		t.Fatal("header click must not close the menu")
	}
	if om.removed != nil {
		t.Fatal("header click must not remove the overlay")
	}
}

func TestPopupMenu_DisabledClickDoesNotActivate(t *testing.T) {
	ctx, om := newPopupTestContext(geometry.Sz(400, 600))
	fired := ""
	m := PopupMenu(tasteful.New(), []MenuItem{
		func() MenuItem {
			it := ActionItem("Read-only", func() { fired = "read" })
			it.Disabled = true
			return it
		}(),
	}, PopupMenuRowHeight(40))
	openAtOrigin(t, m, om)

	pressAt(m, ctx, 60, 24)
	if fired != "" {
		t.Fatalf("disabled item fired %q", fired)
	}
	if !m.open {
		t.Fatal("disabled click must not close the menu")
	}
	if om.removed != nil {
		t.Fatal("disabled click must not remove the overlay")
	}
}

func TestPopupMenu_EscapeClosesAndRemovesOverlay(t *testing.T) {
	ctx, om := newPopupTestContext(geometry.Sz(400, 600))
	closed := false
	m := PopupMenu(tasteful.New(), []MenuItem{
		ActionItem("First", nil),
		ActionItem("Second", nil),
	}, PopupMenuRowHeight(40), PopupMenuOnClose(func() { closed = true }))
	openAtOrigin(t, m, om)

	keyAt(ctx, m, event.KeyEscape)
	if m.open {
		t.Fatal("Escape did not close the menu")
	}
	if !closed {
		t.Fatal("PopupMenuOnClose was not called on Escape")
	}
	if om.removed == nil {
		t.Fatal("Escape did not remove the overlay")
	}
}

func TestPopupMenu_OpenPositionsBelowAnchorAndFocuses(t *testing.T) {
	ctx, om := newPopupTestContext(geometry.Sz(800, 600))
	m := PopupMenu(tasteful.New(), []MenuItem{
		ActionItem("New chat in project", nil),
		ActionItem("Add folder…", nil),
		HeaderItem("Scope"),
		ActionItem("Whole project", nil),
	}, PopupMenuWidth(200), PopupMenuRowHeight(40))

	anchor := &popupTestAnchor{}
	anchor.SetScreenOrigin(geometry.Pt(100, 100))
	anchor.SetBounds(geometry.FromPointSize(geometry.Pt(100, 100), geometry.Sz(200, 40)))

	if !m.Open(ctx, anchor) {
		t.Fatal("Open returned false")
	}
	if om.pushed == nil {
		t.Fatal("Open did not push an overlay")
	}
	if got := m.Bounds().Min.Y; got != 140+popupMenuDefaultGap {
		t.Fatalf("menu top = %v, want %v (anchor bottom + gap)", got, 140+popupMenuDefaultGap)
	}
	if got := m.Bounds().Min.X; got != 100 {
		t.Fatalf("menu left = %v, want 100", got)
	}
	if m.highlight != 0 {
		t.Fatalf("initial highlight = %d, want 0 (first enabled action)", m.highlight)
	}
	if !ctx.IsFocused(m) {
		t.Fatal("menu did not take focus on open")
	}
}

func TestPopupMenu_OpenHonorsConfiguredHighlight(t *testing.T) {
	ctx, om := newPopupTestContext(geometry.Sz(800, 600))
	m := PopupMenu(tasteful.New(), []MenuItem{
		ActionItem("Default", nil),
		ActionItem("Alpha", nil),
		ActionItem("Beta", nil),
	}, PopupMenuWidth(200), PopupMenuRowHeight(40), PopupMenuHighlight(2))

	anchor := &popupTestAnchor{}
	anchor.SetScreenOrigin(geometry.Pt(100, 100))
	anchor.SetBounds(geometry.FromPointSize(geometry.Pt(100, 100), geometry.Sz(200, 40)))

	if !m.Open(ctx, anchor) {
		t.Fatal("Open returned false")
	}
	if om.pushed == nil {
		t.Fatal("Open did not push an overlay")
	}
	if m.highlight != 2 {
		t.Fatalf("highlight = %d, want 2 (the configured row)", m.highlight)
	}
}

func TestPopupMenu_OpenFlipsAboveWhenBelowWouldOverflow(t *testing.T) {
	ctx, om := newPopupTestContext(geometry.Sz(800, 600))
	m := PopupMenu(tasteful.New(), []MenuItem{
		ActionItem("Item", nil),
	}, PopupMenuRowHeight(40), PopupMenuMaxHeight(2000))
	// Anchor near the bottom of the window.
	anchor := &popupTestAnchor{}
	anchor.SetScreenOrigin(geometry.Pt(100, 580))
	anchor.SetBounds(geometry.FromPointSize(geometry.Pt(100, 580), geometry.Sz(120, 20)))
	if !m.Open(ctx, anchor) {
		t.Fatal("Open returned false")
	}
	if om.pushed == nil {
		t.Fatal("Open did not push an overlay")
	}
	// The menu (48 high) must sit above the anchor, not spill past the window.
	if m.Bounds().Min.Y+m.Bounds().Height() > 600 {
		t.Fatalf("menu bottom = %v, window is 600 tall", m.Bounds().Min.Y+m.Bounds().Height())
	}
}

func TestPopupMenu_NaturalSizeCapsHeightAndScrolls(t *testing.T) {
	rows := make([]MenuItem, 0, 20)
	for i := 0; i < 20; i++ {
		rows = append(rows, ActionItem("Item", nil))
	}
	m := PopupMenu(tasteful.New(), rows, PopupMenuRowHeight(40), PopupMenuMaxVisible(5))
	size := m.naturalSize()
	if size.Height > 5*40+2*popupMenuPadV {
		t.Fatalf("menu height = %.0f, want capped near %d rows", size.Height, 5)
	}
	// The scroll offset reveals later rows only within the viewport.
	m.open = true
	m.scroll = 10
	start, end := m.visibleRange()
	if start != 10 {
		t.Fatalf("visibleRange start = %d, want 10", start)
	}
	if end < start || end >= len(m.rows) {
		t.Fatalf("visibleRange end = %d, out of range", end)
	}
}

func TestPopupMenu_WheelScrolls(t *testing.T) {
	rows := make([]MenuItem, 0, 20)
	for i := 0; i < 20; i++ {
		rows = append(rows, ActionItem("Item", nil))
	}
	m := PopupMenu(tasteful.New(), rows, PopupMenuRowHeight(40), PopupMenuMaxVisible(5))
	openAtOrigin(t, m, &popupOverlayRecorder{})
	m.scroll = 0
	if m.scroll != 0 {
		t.Fatalf("initial scroll = %d, want 0", m.scroll)
	}
	down := event.NewWheelEvent(geometry.Pt(0, -1), geometry.Pt(100, 60), geometry.Pt(100, 60), event.ModNone)
	if !m.handleWheel(down) {
		t.Fatal("wheel within bounds should be consumed")
	}
	if m.scroll != 1 {
		t.Fatalf("scroll after down = %d, want 1", m.scroll)
	}
	up := event.NewWheelEvent(geometry.Pt(0, 1), geometry.Pt(100, 60), geometry.Pt(100, 60), event.ModNone)
	m.handleWheel(up)
	if m.scroll != 0 {
		t.Fatalf("scroll after up = %d, want 0", m.scroll)
	}
}

func TestPopupMenu_A11yRoles(t *testing.T) {
	menu := PopupMenu(tasteful.New(), []MenuItem{
		ActionItem("Open", nil),
		CheckItem("Whole project", true, nil),
		func() MenuItem { it := ActionItem("Disabled", nil); it.Disabled = true; return it }(),
		HeaderItem("Scope"),
	})

	if got := menu.AccessibilityRole(); got != a11y.RoleMenu {
		t.Fatalf("menu role = %v, want RoleMenu", got)
	}

	// Each item is a child carrier with a menu role; the header is not.
	children := menu.Children()
	if len(children) != 3 {
		t.Fatalf("a11y children = %d, want 3 (header skipped)", len(children))
	}
	assertPopupItem(t, children[0], a11y.RoleMenuItem, "Open", false, false)
	assertPopupItem(t, children[1], a11y.RoleMenuItemCheckbox, "Whole project", true, false)
	assertPopupItem(t, children[2], a11y.RoleMenuItem, "Disabled", false, true)
}

func assertPopupItem(t *testing.T, w widget.Widget, role a11y.Role, label string, checked, disabled bool) {
	t.Helper()
	acc, ok := w.(a11y.Accessible)
	if !ok {
		t.Fatalf("child %T is not an a11y.Accessible", w)
	}
	if got := acc.AccessibilityRole(); got != role {
		t.Fatalf("role = %v, want %v", got, role)
	}
	if got := acc.AccessibilityLabel(); got != label {
		t.Fatalf("label = %q, want %q", got, label)
	}
	st := acc.AccessibilityState()
	if st.Disabled != disabled {
		t.Fatalf("disabled = %v, want %v", st.Disabled, disabled)
	}
	if checked && st.Checked != a11y.CheckedTrue {
		t.Fatalf("checked = %v, want CheckedTrue", st.Checked)
	}
}

// popupTestAnchor is a focusable widget that reports a window-space rect so the
// positioning tests have an anchor to open below.
type popupTestAnchor struct {
	widget.WidgetBase
}

// Layout reports a nominal size.
func (a *popupTestAnchor) Layout(_ widget.Context, _ geometry.Constraints) geometry.Size {
	return a.Bounds().Size()
}

// Draw is a no-op.
func (a *popupTestAnchor) Draw(_ widget.Context, _ widget.Canvas) {}

// Event never handles input.
func (a *popupTestAnchor) Event(_ widget.Context, _ event.Event) bool { return false }

// IsFocusable lets focus be returned to the anchor.
func (a *popupTestAnchor) IsFocusable() bool { return true }
