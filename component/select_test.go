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

// selectTestGroups mirrors the Dramallama model-picker shape: a leading
// "Default" option, then options grouped by provider, with a disabled one.
var selectTestGroups = []SelectGroup{
	{Label: "Default", Items: []SelectItem{{Value: "default", Label: "Default"}}},
	{Label: "Drama", Items: []SelectItem{
		{Value: "drama-auto", Label: "Drama-Auto", Secondary: "auto"},
		{Value: "drama-turbo", Label: "Drama-Turbo"},
		{Value: "disabled", Label: "Disabled", Disabled: true},
	}},
}

// selectFlat layout: 0 header "Default", 1 default, 2 header "Drama",
// 3 drama-auto, 4 drama-turbo, 5 disabled.

// newTestSelect builds a laid-out select with a context and a recording overlay
// manager so its open/close paths can be exercised without a window.
func newTestSelect(opts ...SelectOption) (*SelectWidget, widget.Context, *popupOverlayRecorder) {
	ctx, om := newPopupTestContext(geometry.Sz(800, 600))
	s := Select(tasteful.New(), opts...)
	size := s.Layout(ctx, geometry.Loose(geometry.Sz(300, 100)))
	s.SetBounds(geometry.FromPointSize(geometry.Pt(0, 0), size))
	// Keyboard tests act on the focused trigger, as in a real window.
	s.SetFocused(true)
	return s, ctx, om
}

// openFromTrigger opens the select via a left mouse press then release at the
// trigger's centre, the click activation path.
func openFromTrigger(t *testing.T, s *SelectWidget, ctx widget.Context) {
	t.Helper()
	at := geometry.Pt(s.Bounds().Center().X, s.Bounds().Center().Y)
	if !s.handleMouse(ctx, event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, at, at, event.ModNone)) {
		t.Fatal("trigger press not consumed")
	}
	if !s.handleMouse(ctx, event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, at, at, event.ModNone)) {
		t.Fatal("trigger release not consumed")
	}
}

func TestSelectOpensOnClick(t *testing.T) {
	s, ctx, om := newTestSelect(SelectGroups(selectTestGroups...))
	openFromTrigger(t, s, ctx)

	if !s.open {
		t.Fatal("select did not open on click")
	}
	if om.pushed == nil {
		t.Fatal("click did not push the menu overlay")
	}
	if !ctx.IsFocused(s.menu) {
		t.Fatal("menu did not take focus on open")
	}
}

func TestSelectOpensOnKeys(t *testing.T) {
	for _, key := range []event.Key{event.KeyEnter, event.KeySpace, event.KeyDown, event.KeyUp} {
		t.Run(key.String(), func(t *testing.T) {
			s, ctx, _ := newTestSelect(SelectGroups(selectTestGroups...))
			if !s.handleKey(ctx, event.NewKeyEvent(event.KeyPress, key, 0, event.ModNone)) {
				t.Fatalf("key %v not consumed", key)
			}
			if !s.open {
				t.Fatalf("key %v did not open the select", key)
			}
		})
	}
}

func TestSelectDisabledDoesNotOpen(t *testing.T) {
	s, ctx, _ := newTestSelect(SelectGroups(selectTestGroups...), SelectDisabled(true))
	if s.open {
		t.Fatal("disabled select starts open")
	}
	if s.Event(ctx, event.NewKeyEvent(event.KeyPress, event.KeyEnter, 0, event.ModNone)) {
		t.Fatal("disabled select consumed Enter")
	}
	if s.open {
		t.Fatal("disabled select opened on Enter")
	}
	if s.IsFocusable() {
		t.Fatal("disabled select must not be focusable")
	}
}

func TestSelectSelectingCallsOnChangeAndCloses(t *testing.T) {
	var got string
	s, ctx, om := newTestSelect(
		SelectGroups(selectTestGroups...),
		SelectSelected("drama-auto"),
		SelectOnChange(func(v string) { got = v }),
	)
	if !s.openMenu(ctx) {
		t.Fatal("openMenu failed")
	}
	if !s.open {
		t.Fatal("select not open")
	}
	// Move the highlight to the drama-turbo row and activate it.
	s.menu.setHighlight(4)
	s.menu.handleKey(ctx, event.NewKeyEvent(event.KeyPress, event.KeyEnter, 0, event.ModNone))

	if got != "drama-turbo" {
		t.Fatalf("OnChange = %q, want drama-turbo", got)
	}
	if s.open {
		t.Fatal("menu still open after selecting")
	}
	if om.removed == nil {
		t.Fatal("selection did not remove the overlay")
	}
	if s.SelectedValue() != "drama-turbo" {
		t.Fatalf("SelectedValue = %q, want drama-turbo", s.SelectedValue())
	}
}

func TestSelectDisabledItemNotSelectable(t *testing.T) {
	s, ctx, om := newTestSelect(
		SelectGroups(selectTestGroups...),
		SelectOnChange(func(string) { t.Fatal("OnChange fired for a disabled item") }),
	)

	items := s.MenuItems()
	if !items[5].Disabled {
		t.Fatal("disabled option is not marked disabled in the menu")
	}

	if !s.openMenu(ctx) {
		t.Fatal("openMenu failed")
	}
	m := s.menu

	// A disabled option can never carry the highlight (it clears to -1), so
	// Enter has nothing to activate and the menu stays open.
	m.setHighlight(5)
	if m.highlight != -1 {
		t.Fatalf("highlight = %d, want -1 (disabled never highlights)", m.highlight)
	}
	m.handleKey(ctx, event.NewKeyEvent(event.KeyPress, event.KeyEnter, 0, event.ModNone))
	if !s.open {
		t.Fatal("disabled item selection closed the menu")
	}
	if om.removed != nil {
		t.Fatal("disabled item selection removed the overlay")
	}
}

func TestSelectSelectedItemChecked(t *testing.T) {
	s, _, _ := newTestSelect(SelectGroups(selectTestGroups...), SelectSelected("drama-auto"))
	items := s.MenuItems()
	if !items[3].Checked {
		t.Fatal("selected option is not checked")
	}
	if items[1].Checked {
		t.Fatal("unselected option is checked")
	}
}

func TestSelectOpensWithSelectedHighlightedAndInView(t *testing.T) {
	// A long flat list where the selected option sits far past the visible rows.
	items := make([]SelectItem, 0, 20)
	for i := 0; i < 20; i++ {
		items = append(items, SelectItem{Value: "v" + string(rune('a'+i)), Label: "Option " + string(rune('a'+i))})
	}
	ctx, om := newPopupTestContext(geometry.Sz(400, 600))
	s := Select(tasteful.New(), SelectItems(items...), SelectSelected("v"+string(rune('a'+18))), SelectMaxVisible(5))
	s.SetBounds(geometry.FromPointSize(geometry.Pt(0, 0), geometry.Sz(200, 48)))
	if !s.openMenu(ctx) {
		t.Fatal("openMenu failed")
	}
	if om.pushed == nil {
		t.Fatal("menu not pushed")
	}
	m := s.menu
	if m.highlight != 18 {
		t.Fatalf("highlight = %d, want 18 (selected)", m.highlight)
	}
	start, end := m.visibleRange()
	if start > 18 || 18 > end {
		t.Fatalf("selected row 18 not visible: visible range [%d,%d]", start, end)
	}
	if m.scroll <= 0 {
		t.Fatalf("menu did not scroll to the selected row (scroll=%d)", m.scroll)
	}
}

func TestSelectEscapeReturnsFocusToTrigger(t *testing.T) {
	s, ctx, _ := newTestSelect(SelectGroups(selectTestGroups...), SelectSelected("drama-auto"))
	if !s.openMenu(ctx) {
		t.Fatal("openMenu failed")
	}
	if ctx.IsFocused(s) {
		t.Fatal("trigger should not hold focus while the menu is open")
	}
	s.menu.handleKey(ctx, event.NewKeyEvent(event.KeyPress, event.KeyEscape, 0, event.ModNone))
	if s.open {
		t.Fatal("Escape did not close the menu")
	}
	if !ctx.IsFocused(s) {
		t.Fatal("Escape did not return focus to the trigger")
	}
}

func TestSelectUpOpensAndDoesNotChangeValue(t *testing.T) {
	// Focused and closed, ArrowUp opens the menu (WAI-ARIA select-only combobox)
	// without changing the value — the value changes only by choosing in the menu.
	var got string
	s, ctx, _ := newTestSelect(
		SelectGroups(selectTestGroups...),
		SelectSelected("drama-auto"),
		SelectOnChange(func(v string) { got = v }),
	)
	if !s.handleKey(ctx, event.NewKeyEvent(event.KeyPress, event.KeyUp, 0, event.ModNone)) {
		t.Fatal("Up not consumed")
	}
	if got != "" {
		t.Fatalf("Up fired OnChange with %q, want no change", got)
	}
	if !s.open {
		t.Fatal("closed Up did not open the menu")
	}
	if s.SelectedValue() != "drama-auto" {
		t.Fatalf("SelectedValue = %q, want drama-auto (unchanged)", s.SelectedValue())
	}
}

func TestSelectA11yRoleLabelValue(t *testing.T) {
	s, _, _ := newTestSelect(
		SelectGroups(selectTestGroups...),
		SelectSelected("drama-auto"),
		SelectLabel("Model"),
	)
	var acc a11y.Accessible = s
	if got := acc.AccessibilityRole(); got != a11y.RoleComboBox {
		t.Fatalf("role = %v, want RoleComboBox", got)
	}
	if got := acc.AccessibilityLabel(); got != "Model" {
		t.Fatalf("label = %q, want Model", got)
	}
	if got := acc.AccessibilityValue(); got != "Drama-Auto" {
		t.Fatalf("value = %q, want Drama-Auto", got)
	}
	st := acc.AccessibilityState()
	if !st.Selected {
		t.Fatal("state not selected")
	}
	if !st.IsExpandable() || st.IsExpanded() {
		t.Fatalf("closed combobox expandable=%v expanded=%v, want expandable+collapsed", st.IsExpandable(), st.IsExpanded())
	}
}

func TestSelectA11yLabelFallsBackToPlaceholder(t *testing.T) {
	s, _, _ := newTestSelect(SelectGroups(selectTestGroups...), SelectPlaceholder("Choose a model"))
	var acc a11y.Accessible = s
	if got := acc.AccessibilityLabel(); got != "Choose a model" {
		t.Fatalf("label = %q, want the placeholder", got)
	}
}

func TestSelectLayoutHeightMatchesControl(t *testing.T) {
	s, ctx, _ := newTestSelect(SelectGroups(selectTestGroups...))
	size := s.Layout(ctx, geometry.Loose(geometry.Sz(300, 200)))
	if size.Height != 48 {
		t.Fatalf("height = %v, want 48 (ControlHeight of Dropdown/TextField)", size.Height)
	}
}

// TestSelectFillsColumnByDefault verifies a Select fills the available width when
// it sits in a tight column (like a Field), so it aligns with the surrounding
// TextFields; SelectWidth pins a fixed width instead.
func TestSelectFillsColumnByDefault(t *testing.T) {
	s := Select(tasteful.New())
	// A tight column: MinWidth = MaxWidth = 288.
	size := s.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(288, 200)))
	if size.Width != 288 {
		t.Fatalf("width = %v, want 288 (fills the tight column)", size.Width)
	}
	// With an explicit SelectWidth the trigger keeps that fixed width when the
	// parent does not force a minimum (a loose column).
	pinned := Select(tasteful.New(), SelectWidth(200))
	size = pinned.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(800, 200)))
	if size.Width != 200 {
		t.Fatalf("pinned width = %v, want 200", size.Width)
	}
	// In an unbounded (content-sized) context it falls back to the default width,
	// matching how an unstretched field sizes itself.
	loose := Select(tasteful.New())
	size = loose.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(geometry.Infinity, 200)))
	if size.Width != selectDefaultWidth {
		t.Fatalf("unbounded width = %v, want %v", size.Width, selectDefaultWidth)
	}
	// A bounded loose column still fills the available width (like TextField).
	size = loose.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(800, 200)))
	if size.Width != 800 {
		t.Fatalf("loose bounded width = %v, want 800", size.Width)
	}
}

// TestSelectIgnoresKeysWhenUnfocused: key events are broadcast through the
// widget tree, so an unfocused Select must neither open on Space/Enter/arrows
// typed elsewhere (for example in a text field) nor swallow key releases.
func TestSelectIgnoresKeysWhenUnfocused(t *testing.T) {
	s, ctx, om := newTestSelect(SelectGroups(selectTestGroups...))
	s.SetFocused(false)
	for _, key := range []event.Key{event.KeySpace, event.KeyEnter, event.KeyDown, event.KeyUp} {
		if s.Event(ctx, event.NewKeyEvent(event.KeyPress, key, 0, event.ModNone)) {
			t.Fatalf("unfocused select consumed %v", key)
		}
		if s.Event(ctx, event.NewKeyEvent(event.KeyRelease, key, 0, event.ModNone)) {
			t.Fatalf("unfocused select consumed the %v release", key)
		}
	}
	if s.open || om.pushed != nil {
		t.Fatal("unfocused select opened its menu")
	}
}

// TestSelectEmptyValueOptionShowsItsLabel: an option whose value is empty (a
// default choice such as "Chat") shows its label, not the placeholder.
func TestSelectEmptyValueOptionShowsItsLabel(t *testing.T) {
	s := Select(tasteful.New(), SelectItems(SelectItem{Value: "", Label: "Chat"}, SelectItem{Value: "review", Label: "Review"}))
	if got := s.displayText(); got != "Chat" {
		t.Fatalf("displayText = %q, want Chat", got)
	}
	none := Select(tasteful.New(), SelectItems(SelectItem{Value: "a", Label: "A"}), SelectPlaceholder("Pick"))
	if got := none.displayText(); got != "Pick" {
		t.Fatalf("without an empty-value option displayText = %q, want the placeholder", got)
	}
}

// TestSelectCompactAndQuietSizeToLabel: compact and quiet triggers are 36px
// tall and as wide as their label plus chevron, and SelectMaxWidth caps them.
func TestSelectCompactAndQuietSizeToLabel(t *testing.T) {
	items := SelectItems(SelectItem{Value: "", Label: "Chat"}, SelectItem{Value: "long", Label: "A much longer option label"})
	loose := geometry.Loose(geometry.Sz(1000, 1000))
	for _, style := range []SelectOption{SelectCompact(), SelectQuiet()} {
		short := Select(tasteful.New(), items, style).Layout(nil, loose)
		long := Select(tasteful.New(), items, style, SelectSelected("long")).Layout(nil, loose)
		if short.Height != selectCompactHeight || long.Height != selectCompactHeight {
			t.Fatalf("heights = %v, %v; want %v", short.Height, long.Height, selectCompactHeight)
		}
		if short.Width >= long.Width || short.Width > 120 {
			t.Fatalf("widths short=%v long=%v: want a narrow trigger that grows with its label", short.Width, long.Width)
		}
		capped := Select(tasteful.New(), items, style, SelectSelected("long"), SelectMaxWidth(100))
		if got := capped.Layout(nil, loose); got.Width != 100 {
			t.Fatalf("capped width = %v, want 100", got.Width)
		}
		if label := capped.fitLabel(capped.displayText(), 40); !strings.HasSuffix(label, "…") {
			t.Fatalf("fitLabel = %q, want an ellipsis", label)
		}
	}
	field := Select(tasteful.New(), items).Layout(nil, loose)
	if field.Height != selectHeight {
		t.Fatalf("field style height = %v, want %v", field.Height, selectHeight)
	}
}
