package component

import (
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// newTestPagination builds a laid-out pagination widget and returns it with a
// fresh context and its laid-out bounds.
func newTestPagination(t *testing.T, opts ...PaginationOption) (*paginationWidget, widget.Context) {
	t.Helper()
	ctx := widget.NewContext()
	p, ok := Pagination(tasteful.New(), opts...).(*paginationWidget)
	if !ok {
		t.Fatal("Pagination did not return a *paginationWidget")
	}
	size := p.Layout(ctx, geometry.Loose(geometry.Sz(400, 40)))
	p.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return p, ctx
}

// paginationCellCenter returns the centre point of the cell showing number n.
func paginationCellCenter(p *paginationWidget, n int) (geometry.Point, bool) {
	b := p.Bounds()
	for _, c := range p.cells {
		if c.ellipsis || c.number != n {
			continue
		}
		return geometry.Pt(b.Min.X+c.x+c.width/2, b.Min.Y+b.Height()/2), true
	}
	return geometry.Point{}, false
}

func TestPaginationNumbers(t *testing.T) {
	cases := []struct {
		page, count int
		want        []int
	}{
		{1, 1, []int{1}},
		{1, 5, []int{1, 2, 5}},
		{3, 12, []int{1, 2, 3, 4, 12}},
		{6, 12, []int{1, 5, 6, 7, 12}},
		{12, 12, []int{1, 11, 12}},
	}
	for _, tc := range cases {
		got := paginationNumbers(tc.page, tc.count)
		if len(got) != len(tc.want) {
			t.Errorf("paginationNumbers(%d,%d) = %v, want %v", tc.page, tc.count, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("paginationNumbers(%d,%d) = %v, want %v", tc.page, tc.count, got, tc.want)
				break
			}
		}
	}
}

func TestPaginationLayoutPositive(t *testing.T) {
	p, _ := newTestPagination(t, PaginationPage(3), PaginationCount(12))
	b := p.Bounds()
	if b.Width() <= 0 || b.Height() != paginationCellSize {
		t.Errorf("bounds = %v, want positive width and height %v", b, paginationCellSize)
	}
	// The current page must be among the laid-out cells.
	if _, ok := paginationCellCenter(p, 3); !ok {
		t.Errorf("current page 3 not found in laid-out cells")
	}
}

func TestPaginationClickSelectsPage(t *testing.T) {
	var got []int
	p, ctx := newTestPagination(t,
		PaginationPage(3),
		PaginationCount(12),
		PaginationOnChange(func(n int) { got = append(got, n) }),
	)
	pt, ok := paginationCellCenter(p, 12)
	if !ok {
		t.Fatal("page 12 cell not found")
	}
	if !p.Event(ctx, &event.MouseEvent{
		MouseType: event.MousePress,
		Button:    event.ButtonLeft,
		Buttons:   event.ButtonStateLeft,
		Position:  pt,
	}) {
		t.Fatal("click on page 12 was not consumed")
	}
	if len(got) != 1 || got[0] != 12 {
		t.Fatalf("onChange calls = %v, want [12]", got)
	}
	if p.cfg.page != 12 {
		t.Errorf("page = %v, want 12", p.cfg.page)
	}
}

func TestPaginationClickCurrentPageNoChange(t *testing.T) {
	var got []int
	p, ctx := newTestPagination(t,
		PaginationPage(3),
		PaginationCount(12),
		PaginationOnChange(func(n int) { got = append(got, n) }),
	)
	pt, ok := paginationCellCenter(p, 3)
	if !ok {
		t.Fatal("current page cell not found")
	}
	p.Event(ctx, &event.MouseEvent{
		MouseType: event.MousePress,
		Button:    event.ButtonLeft,
		Buttons:   event.ButtonStateLeft,
		Position:  pt,
	})
	if len(got) != 0 {
		t.Errorf("onChange fired for the current page: %v", got)
	}
}

func TestPaginationKeyboardNav(t *testing.T) {
	cases := []struct {
		name string
		key  event.Key
		want int
	}{
		{"right", event.KeyRight, 4},
		{"left", event.KeyLeft, 2},
		{"home", event.KeyHome, 1},
		{"end", event.KeyEnd, 12},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got []int
			p, ctx := newTestPagination(t,
				PaginationPage(3),
				PaginationCount(12),
				PaginationOnChange(func(n int) { got = append(got, n) }),
			)
			ctx.RequestFocus(p)
			if !p.IsFocused() {
				t.Fatal("pagination did not take focus")
			}
			if !p.Event(ctx, event.NewKeyEvent(event.KeyPress, tc.key, 0, event.ModNone)) {
				t.Fatal("key event was not consumed")
			}
			if p.cfg.page != tc.want {
				t.Errorf("page = %v, want %v", p.cfg.page, tc.want)
			}
			if len(got) != 1 || got[0] != tc.want {
				t.Errorf("onChange = %v, want [%v]", got, tc.want)
			}
		})
	}
}

func TestPaginationKeyboardIgnoredWhenUnfocused(t *testing.T) {
	var got []int
	p, ctx := newTestPagination(t,
		PaginationPage(3),
		PaginationCount(12),
		PaginationOnChange(func(n int) { got = append(got, n) }),
	)
	if p.Event(ctx, event.NewKeyEvent(event.KeyPress, event.KeyRight, 0, event.ModNone)) {
		t.Error("key event consumed while unfocused")
	}
	if p.cfg.page != 3 || len(got) != 0 {
		t.Errorf("page changed while unfocused: page=%v calls=%v", p.cfg.page, got)
	}
}

func TestPaginationDisabledIgnoresInput(t *testing.T) {
	var got []int
	p, ctx := newTestPagination(t,
		PaginationPage(3),
		PaginationCount(12),
		PaginationDisabled(true),
		PaginationOnChange(func(n int) { got = append(got, n) }),
	)
	pt, _ := paginationCellCenter(p, 12)
	if p.Event(ctx, &event.MouseEvent{
		MouseType: event.MousePress,
		Button:    event.ButtonLeft,
		Buttons:   event.ButtonStateLeft,
		Position:  pt,
	}) {
		t.Error("disabled pagination consumed a press")
	}
	if p.Event(ctx, event.NewKeyEvent(event.KeyPress, event.KeyRight, 0, event.ModNone)) {
		t.Error("disabled pagination consumed a key")
	}
	if p.cfg.page != 3 || len(got) != 0 {
		t.Errorf("disabled pagination changed: page=%v calls=%v", p.cfg.page, got)
	}
	if st := p.AccessibilityState(); !st.Disabled {
		t.Error("disabled pagination did not report Disabled")
	}
}

func TestPaginationAccessibility(t *testing.T) {
	p, _ := newTestPagination(t, PaginationPage(3), PaginationCount(12), PaginationLabel("Pages"))
	var acc a11y.Accessible = p
	if acc.AccessibilityRole() != a11y.RoleGroup {
		t.Errorf("role = %v, want RoleGroup", acc.AccessibilityRole())
	}
	if got := acc.AccessibilityLabel(); got != "Pages" {
		t.Errorf("label = %q, want %q", got, "Pages")
	}
	if got := acc.AccessibilityValue(); got != "Page 3 of 12" {
		t.Errorf("value = %q, want %q", got, "Page 3 of 12")
	}
	if acts := acc.AccessibilityActions(); len(acts) != 1 || acts[0] != a11y.ActionClick {
		t.Errorf("actions = %v, want [ActionClick]", acts)
	}
}

func TestPaginationRendersNotBlank(t *testing.T) {
	themes := []struct {
		name string
		th   *tasteful.Theme
	}{
		{"light", tasteful.New()},
		{"dark", tasteful.NewDark()},
	}
	for _, tc := range themes {
		t.Run(tc.name, func(t *testing.T) {
			p := Pagination(tc.th, PaginationPage(3), PaginationCount(12))
			r := offscreen.NewRenderer(300, 40, offscreen.WithTheme(tc.th.AsTheme()))
			r.Render(primitives.Box(p))
			if isBlankImage(r.Image()) {
				t.Error("pagination render is blank")
			}
		})
	}
}
