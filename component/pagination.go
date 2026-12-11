package component

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

const (
	paginationCellSize float32 = 28
	paginationCellGap  float32 = 6
	paginationFontSize float32 = tasteful.SizeSecondary
	paginationEllipsis float32 = 18
)

// PaginationOption configures a [Pagination].
type PaginationOption func(*paginationConfig)

type paginationConfig struct {
	page     int
	count    int
	onChange func(int)
	disabled bool
	label    string
}

type paginationCell struct {
	number   int
	ellipsis bool
	x        float32
	width    float32
}

// PaginationPage sets the current page (1-based).
func PaginationPage(p int) PaginationOption {
	return func(c *paginationConfig) { c.page = p }
}

// PaginationCount sets the total number of pages.
func PaginationCount(n int) PaginationOption {
	return func(c *paginationConfig) { c.count = n }
}

// PaginationOnChange is called with the requested page.
func PaginationOnChange(fn func(int)) PaginationOption {
	return func(c *paginationConfig) { c.onChange = fn }
}

// PaginationDisabled disables interaction and dims the control.
func PaginationDisabled(v bool) PaginationOption {
	return func(c *paginationConfig) { c.disabled = v }
}

// PaginationLabel sets the accessibility label.
func PaginationLabel(s string) PaginationOption {
	return func(c *paginationConfig) { c.label = s }
}

// Pagination renders a page selector: first, last, the current page and its
// neighbours, with ellipses across the gaps.
func Pagination(theme *tasteful.Theme, opts ...PaginationOption) widget.Widget {
	cfg := paginationConfig{page: 1, count: 1, label: "Pagination"}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.count < 1 {
		cfg.count = 1
	}
	if cfg.page < 1 {
		cfg.page = 1
	}
	if cfg.page > cfg.count {
		cfg.page = cfg.count
	}
	return &paginationWidget{theme: theme, cfg: cfg}
}

type paginationWidget struct {
	widget.WidgetBase
	theme *tasteful.Theme
	cfg   paginationConfig
	cells []paginationCell
}

// paginationNumbers picks the pages to show around the current one.
func paginationNumbers(page, count int) []int {
	seen := make(map[int]bool, 5)
	numbers := make([]int, 0, 5)
	add := func(n int) {
		if n < 1 || n > count || seen[n] {
			return
		}
		seen[n] = true
		numbers = append(numbers, n)
	}
	add(1)
	add(page - 1)
	add(page)
	add(page + 1)
	add(count)
	sort.Ints(numbers)
	return numbers
}

func (p *paginationWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	numbers := paginationNumbers(p.cfg.page, p.cfg.count)
	p.cells = p.cells[:0]
	var total float32
	for i, n := range numbers {
		if i > 0 && n-numbers[i-1] > 1 {
			p.cells = append(p.cells, paginationCell{ellipsis: true, x: total, width: paginationEllipsis})
			total += paginationEllipsis + paginationCellGap
		}
		p.cells = append(p.cells, paginationCell{number: n, x: total, width: paginationCellSize})
		total += paginationCellSize + paginationCellGap
	}
	if len(p.cells) > 0 {
		total -= paginationCellGap
	}
	return c.Constrain(geometry.Sz(total, paginationCellSize))
}

func (p *paginationWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	cs := colorsOf(p.theme)
	b := p.Bounds()
	alpha := float32(1)
	if p.cfg.disabled {
		alpha = tasteful.DisabledOpacity
	}
	for _, cell := range p.cells {
		rect := geometry.NewRect(b.Min.X+cell.x, b.Min.Y, cell.width, b.Height())
		if cell.ellipsis {
			canvas.DrawText("…", rect, paginationFontSize, cs.TextSecondary.WithAlpha(alpha), false, widget.TextAlignCenter)
			continue
		}
		selected := cell.number == p.cfg.page
		if selected {
			canvas.DrawRoundRect(rect, cs.Accent.WithAlpha(alpha), cardRadius(p.theme)*0.75)
			canvas.DrawText(strconv.Itoa(cell.number), rect, paginationFontSize, cs.AccentText.WithAlpha(alpha), true, widget.TextAlignCenter)
			continue
		}
		canvas.DrawText(strconv.Itoa(cell.number), rect, paginationFontSize, cs.TextSecondary.WithAlpha(alpha), false, widget.TextAlignCenter)
	}
	if p.IsFocused() && !p.cfg.disabled {
		canvas.StrokeRoundRect(b.Expand(2), cs.Accent.WithAlpha(0.6), cardRadius(p.theme), 2)
	}
}

func (p *paginationWidget) Event(ctx widget.Context, e event.Event) bool {
	if p.cfg.disabled {
		return false
	}
	switch ev := e.(type) {
	case *event.MouseEvent:
		switch ev.MouseType {
		case event.MousePress:
			if ev.Button != event.ButtonLeft {
				return false
			}
			if page, ok := p.pageAt(ev.Position); ok {
				ctx.RequestFocus(p)
				p.selectPage(ctx, page)
				return true
			}
		}
	case *event.KeyEvent:
		if !p.IsFocused() || !ev.IsPress() {
			return false
		}
		switch ev.Key {
		case event.KeyLeft:
			p.selectPage(ctx, p.cfg.page-1)
			return true
		case event.KeyRight:
			p.selectPage(ctx, p.cfg.page+1)
			return true
		case event.KeyHome:
			p.selectPage(ctx, 1)
			return true
		case event.KeyEnd:
			p.selectPage(ctx, p.cfg.count)
			return true
		}
	}
	return false
}

func (p *paginationWidget) pageAt(pos geometry.Point) (int, bool) {
	b := p.Bounds()
	if !b.Contains(pos) {
		return 0, false
	}
	for _, cell := range p.cells {
		if cell.ellipsis {
			continue
		}
		rect := geometry.NewRect(b.Min.X+cell.x, b.Min.Y, cell.width, b.Height())
		if rect.Contains(pos) {
			return cell.number, true
		}
	}
	return 0, false
}

func (p *paginationWidget) selectPage(ctx widget.Context, page int) {
	if page < 1 || page > p.cfg.count || page == p.cfg.page {
		return
	}
	p.cfg.page = page
	p.SetNeedsRedraw(true)
	ctx.InvalidateRect(p.Bounds())
	if p.cfg.onChange != nil {
		p.cfg.onChange(page)
	}
}

func (p *paginationWidget) AccessibilityRole() a11y.Role { return a11y.RoleGroup }
func (p *paginationWidget) AccessibilityLabel() string   { return p.cfg.label }
func (p *paginationWidget) AccessibilityHint() string {
	return "Use left and right arrow keys to change page"
}
func (p *paginationWidget) AccessibilityValue() string {
	return fmt.Sprintf("Page %d of %d", p.cfg.page, p.cfg.count)
}
func (p *paginationWidget) AccessibilityState() a11y.State {
	return a11y.State{Disabled: p.cfg.disabled}
}
func (p *paginationWidget) AccessibilityActions() []a11y.Action {
	return []a11y.Action{a11y.ActionClick}
}

var _ a11y.Accessible = (*paginationWidget)(nil)
