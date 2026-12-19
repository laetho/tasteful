package component

import (
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

func TestNavItemLayoutAndSelection(t *testing.T) {
	item := NavItem(tasteful.New(), "Models",
		NavItemOnClick(func() {}),
		NavItemSelected(true),
	)
	size := item.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(300, 500)))
	if size.Height != navItemHeight {
		t.Fatalf("nav item height = %v, want %v", size.Height, navItemHeight)
	}

	var w widget.Widget = item
	if _, ok := w.(widget.Focusable); !ok {
		t.Fatal("NavItem does not implement widget.Focusable")
	}
	acc, ok := w.(a11y.Accessible)
	if !ok {
		t.Fatal("NavItem does not implement a11y.Accessible")
	}
	if acc.AccessibilityRole() != a11y.RoleButton || acc.AccessibilityLabel() != "Models" {
		t.Fatalf("a11y = %v %q", acc.AccessibilityRole(), acc.AccessibilityLabel())
	}
	if st := acc.AccessibilityState(); !st.Selected {
		t.Fatal("selected item should report Selected state")
	}
}

func TestNavItemIconOnlyHidesLabel(t *testing.T) {
	item := NavItem(tasteful.New(), "Models", NavItemIcon(nil, "cube"))
	item.SetIconOnly(true)
	item.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(300, 500)))
	if !item.cfg.iconOnly {
		t.Fatal("SetIconOnly did not reach the item")
	}
}

func TestSideNavCollapsedForwardsToItems(t *testing.T) {
	item := NavItem(tasteful.New(), "Models", NavItemIcon(nil, "cube"))
	sn := SideNav(tasteful.New(), SideNavCollapsed(true), SideNavItems(item))
	if !item.cfg.iconOnly {
		t.Fatal("collapsed mode did not reach the NavItem")
	}
	// The box was rebuilt to the rail width, so a tight layout honours it.
	size := sn.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(300, 600)))
	if size.Width != navCollapsedWidth {
		t.Fatalf("collapsed rail width = %v, want %v", size.Width, navCollapsedWidth)
	}
}

func TestNavItemActivation(t *testing.T) {
	var picked bool
	item := NavItem(tasteful.New(), "Settings", NavItemOnClick(func() { picked = true }))
	root := primitives.VBox(item)
	a := runApp(t, root, 300, 400)
	click(a, item.Bounds().Center().Add(item.Bounds().Min))
	if !picked {
		t.Fatal("click did not activate the NavItem")
	}
}

func TestNavGroupAccessibility(t *testing.T) {
	g := NavGroup(tasteful.New(),
		NavGroupHeading("Library"),
		NavGroupItems(NavItem(tasteful.New(), "Models"), NavItem(tasteful.New(), "Agents")),
	)
	acc, ok := any(g).(a11y.Accessible)
	if !ok {
		t.Fatal("NavGroup does not implement a11y.Accessible")
	}
	if acc.AccessibilityRole() != a11y.RoleGroup || acc.AccessibilityLabel() != "Library" {
		t.Fatalf("a11y = %v %q, want Group %q", acc.AccessibilityRole(), acc.AccessibilityLabel(), "Library")
	}

	// Without a heading, a fallback label keeps the group labelled.
	plain := NavGroup(tasteful.New(), NavGroupItems(NavItem(tasteful.New(), "Models")))
	pacc, ok := any(plain).(a11y.Accessible)
	if !ok || pacc.AccessibilityLabel() != "Navigation group" {
		t.Fatalf("plain a11y label = %q, want Navigation group", pacc.AccessibilityLabel())
	}
}

func TestSectionListHover(t *testing.T) {
	sl := SectionList(tasteful.New(),
		SectionListItems(SectionItem{Label: "A"}, SectionItem{Label: "B"}, SectionItem{Label: "C"}),
		SectionListSelected(0),
	)
	ctx := widget.NewContext()
	sl.Layout(ctx, geometry.Loose(geometry.Sz(300, 500)))
	if len(sl.rowRects) != 3 {
		t.Fatalf("rowRects = %d, want 3", len(sl.rowRects))
	}

	// Entering an unselected row marks it hovered; the hover background is the
	// theme SurfaceHover, drawn for the row that is neither disabled nor selected.
	rowOne := sl.rowRects[1].Center()
	sl.Event(ctx, event.NewMouseEvent(event.MouseEnter, event.ButtonNone, 0, rowOne, rowOne, event.ModNone))
	if sl.hovered != 1 {
		t.Fatalf("entered hovered %d, want 1", sl.hovered)
	}

	// Entering the selected row keeps the selection highlight, not the hover one.
	selCenter := sl.rowRects[0].Center()
	sl.Event(ctx, event.NewMouseEvent(event.MouseEnter, event.ButtonNone, 0, selCenter, selCenter, event.ModNone))
	if sl.hovered != 1 {
		t.Fatalf("entered selected row set hovered %d, want 1 (unchanged)", sl.hovered)
	}

	// Leaving clears the hover state.
	sl.Event(ctx, event.NewMouseEvent(event.MouseLeave, event.ButtonNone, 0, selCenter, selCenter, event.ModNone))
	if sl.hovered != -1 {
		t.Fatalf("hovered = %d, want -1 after leave", sl.hovered)
	}
}

func TestSectionListSingleChoice(t *testing.T) {
	items := []SectionItem{
		{Label: "General", Group: "Appearance"},
		{Label: "Appearance"},
		{Label: "Catalog", Group: "Data"},
		{Label: "Models"},
	}
	sl := SectionList(tasteful.New(),
		SectionListItems(items...),
		SectionListSelected(0),
		SectionListOnChange(func(i int) {}),
	)
	size := sl.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(300, 500)))
	if size.Height <= 0 {
		t.Fatalf("section list size = %v, want positive", size)
	}

	var w widget.Widget = sl
	if _, ok := w.(widget.Focusable); !ok {
		t.Fatal("SectionList does not implement widget.Focusable")
	}
	acc, ok := w.(a11y.Accessible)
	if !ok {
		t.Fatal("SectionList does not implement a11y.Accessible")
	}
	if acc.AccessibilityRole() != a11y.RoleRadioGroup {
		t.Fatalf("role = %v, want radio group", acc.AccessibilityRole())
	}
	if acc.AccessibilityValue() != "General" {
		t.Fatalf("value = %q, want General", acc.AccessibilityValue())
	}
}

func TestSectionListKeyboardNavigation(t *testing.T) {
	var onChange = -1
	sl := SectionList(tasteful.New(),
		SectionListItems(SectionItem{Label: "A"}, SectionItem{Label: "B"}, SectionItem{Label: "C"}),
		SectionListSelected(1),
		SectionListOnChange(func(i int) { onChange = i }),
	)
	_ = onChange
	a := runApp(t, primitives.VBox(sl), 300, 500)
	sl.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(300, 500)))

	down := event.NewKeyEvent(event.KeyPress, event.KeyDown, 0, event.ModNone)
	up := event.NewKeyEvent(event.KeyPress, event.KeyUp, 0, event.ModNone)
	home := event.NewKeyEvent(event.KeyPress, event.KeyHome, 0, event.ModNone)
	end := event.NewKeyEvent(event.KeyPress, event.KeyEnd, 0, event.ModNone)

	center := sl.Bounds().Center()
	a.HandleEvent(event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, center, center, event.ModNone))
	a.HandleEvent(event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, center, center, event.ModNone))

	a.HandleEvent(down)
	if onChange != 2 {
		t.Fatalf("Down from index 1 -> onChange %d, want 2", onChange)
	}
	a.HandleEvent(up)
	if onChange != 1 {
		t.Fatalf("Up from index 2 -> onChange %d, want 1", onChange)
	}
	a.HandleEvent(home)
	if onChange != 0 {
		t.Fatalf("Home -> onChange %d, want 0", onChange)
	}
	a.HandleEvent(end)
	if onChange != 2 {
		t.Fatalf("End -> onChange %d, want 2", onChange)
	}
}

func TestNavItemTextSizeGrowsRowAndPlacesHint(t *testing.T) {
	item := NavItem(tasteful.New(), "Search",
		NavItemTextSize(tasteful.SizePanelTitle+8),
		NavItemIconSize(IconSizeLG),
		NavItemHint("Ctrl K"),
	)
	size := item.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(240, 500)))
	if size.Height <= navItemHeight {
		t.Fatalf("height %v did not grow for a large label", size.Height)
	}
	if item.hintR.Width() <= 0 || item.hintR.Max.X > size.Width-navItemPadX+0.5 || item.hintR.Min.X <= item.labelR.Max.X {
		t.Fatalf("hint %v not trailing after label %v in width %v", item.hintR, item.labelR, size.Width)
	}
	if item.AccessibilityLabel() != "Search" {
		t.Fatalf("hint leaked into the label: %q", item.AccessibilityLabel())
	}
}
