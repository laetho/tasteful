package component

import (
	"strconv"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

const (
	sectionRowHeight float32 = 32
	sectionGroupH    float32 = 26
	sectionItemPadX  float32 = 12
	sectionRowGap    float32 = 2
	sectionGroupGap  float32 = 10
	sectionRadioSize float32 = 14
)

// SectionItem is one entry in a [SectionList].
type SectionItem struct {
	// Label is the row text.
	Label string
	// Group, when non-empty, draws an uppercase heading above this row and
	// starts a new group.
	Group string
}

// sectionListConfig holds the resolved options for a [SectionList].
type sectionListConfig struct {
	items     []SectionItem
	selected  int
	onChange  func(int)
	disabled  bool
	a11yLabel string
	motion    *MotionState
}

// SectionListOption configures a [SectionList].
type SectionListOption func(*sectionListConfig)

// SectionListItems sets the rows, with optional group headings.
func SectionListItems(items ...SectionItem) SectionListOption {
	return func(c *sectionListConfig) { c.items = append(c.items, items...) }
}

// SectionListSelected sets the initially selected row index.
func SectionListSelected(i int) SectionListOption {
	return func(c *sectionListConfig) { c.selected = i }
}

// SectionListOnChange sets the callback invoked with the new index when the
// user picks a different row.
func SectionListOnChange(fn func(int)) SectionListOption {
	return func(c *sectionListConfig) { c.onChange = fn }
}

// SectionListDisabled disables the list.
func SectionListDisabled(v bool) SectionListOption {
	return func(c *sectionListConfig) { c.disabled = v }
}

// SectionListLabel sets the accessibility label for the group.
func SectionListLabel(s string) SectionListOption {
	return func(c *sectionListConfig) { c.a11yLabel = s }
}

// SectionListMotion gives the list an app-owned [MotionState] that outlives
// widget rebuilds. Each row then keys its selection fade by its label, so an app
// that rebuilds the whole tree on every state change continues the fade instead
// of restarting it settled. Pass the same state to the [SideNavMotion] and
// [PanelSplitMotion] options so all of the app's transitions share one state.
func SectionListMotion(state *MotionState) SectionListOption {
	return func(c *sectionListConfig) { c.motion = state }
}

// SectionList is a vertical single-choice list for settings-style screens with
// many sections. Each row can carry an optional group heading; the selected row
// is highlighted and the list reports itself as a radio group to assistive
// technology. Use it in place of a [ChipGroup] that has grown past ~7 items.
//
//	items := []component.SectionItem{
//		{Label: "General", Group: "Appearance"},
//		{Label: "Appearance"},
//		{Label: "Catalog", Group: "Data"},
//	}
//	component.SectionList(theme,
//		component.SectionListItems(items...),
//		component.SectionListSelected(0),
//		component.SectionListOnChange(func(i int) { /* ... */ }),
//	)
func SectionList(theme *tasteful.Theme, opts ...SectionListOption) *SectionListWidget {
	var cfg sectionListConfig
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.selected < 0 || cfg.selected >= len(cfg.items) {
		cfg.selected = 0
	}
	s := &SectionListWidget{theme: theme, cfg: cfg, cs: colorsOf(theme), hovered: -1}
	s.rowFades = make([]colorFade, len(cfg.items))
	for i := range s.rowFades {
		s.rowFades[i].theme = theme
		if cfg.motion != nil {
			s.rowFades[i].state = cfg.motion
			s.rowFades[i].key = sectionRowKey(cfg.items[i], i)
			// Mark the key as part of this build so the entry is pruned only
			// once the row is removed from the tree, not when it stops redrawing.
			cfg.motion.Entry(s.rowFades[i].key)
		}
	}
	s.SetVisible(true)
	s.SetEnabled(true)
	return s
}

// sectionRowKey returns a stable key for a section row's selection fade: the
// row label, falling back to its index when the label is empty. The label keeps
// the fade keyed across rebuilds even when rows are reordered.
func sectionRowKey(item SectionItem, index int) string {
	if item.Label != "" {
		return "sec:" + item.Label
	}
	return "sec:" + strconv.Itoa(index)
}

// SectionListWidget is the [SectionList] implementation.
type SectionListWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   sectionListConfig
	cs    tasteful.ColorScheme

	rowRects      []geometry.Rect
	groupRects    []geometry.Rect
	groupHeadings []*primitives.TextWidget
	hovered       int

	// rowFades fade each row's selected/hover background over
	// [tasteful.MotionFast].
	rowFades []colorFade
}

var _ a11y.Accessible = (*SectionListWidget)(nil)

var _ widget.Focusable = (*SectionListWidget)(nil)

// IsFocusable implements [widget.Focusable].
func (s *SectionListWidget) IsFocusable() bool {
	return s.IsVisible() && s.IsEnabled() && !s.cfg.disabled
}

// selectRow moves the selection and notifies.
func (s *SectionListWidget) selectRow(i int) {
	if s.cfg.disabled || i < 0 || i >= len(s.cfg.items) {
		return
	}
	if i == s.cfg.selected {
		return
	}
	s.cfg.selected = i
	if s.cfg.onChange != nil {
		s.cfg.onChange(i)
	}
	s.MarkNeedsLayout()
	s.SetNeedsRedraw(true)
}

// Layout measures the rows and group headings and returns the stacked size.
func (s *SectionListWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	maxW := c.MaxWidth
	if maxW >= geometry.Infinity {
		maxW = bounded(maxW, 640)
	}
	s.rowRects = s.rowRects[:0]
	s.groupRects = s.groupRects[:0]
	s.groupHeadings = s.groupHeadings[:0]

	var y float32
	var lastGroup string
	for _, item := range s.cfg.items {
		if item.Group != "" && item.Group != lastGroup {
			heading := primitives.Text(item.Group).FontSize(s.theme.FontSize(tasteful.SizeEyebrow)).Bold().Color(s.cs.TextSecondary)
			size := widget.LayoutChild(heading, ctx, geometry.Loose(geometry.Sz(maxW, geometry.Infinity)))
			gr := geometry.NewRect(sectionItemPadX, y, size.Width, size.Height)
			heading.SetBounds(gr)
			s.groupRects = append(s.groupRects, gr)
			s.groupHeadings = append(s.groupHeadings, heading)
			y += size.Height + sectionGroupGap
			lastGroup = item.Group
		}
		s.rowRects = append(s.rowRects, geometry.NewRect(sectionItemPadX, y, maxW-2*sectionItemPadX, sectionRowHeight))
		y += sectionRowHeight + sectionRowGap
	}
	if len(s.rowRects) > 0 {
		y -= sectionRowGap
	}
	return c.Constrain(geometry.Sz(maxW, y))
}

// Draw paints the group headings, rows and the selected highlight.
func (s *SectionListWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !s.IsVisible() {
		return
	}
	b := s.Bounds()
	canvas.PushTransform(b.Min)
	defer canvas.PopTransform()

	for _, g := range s.groupHeadings {
		g.Draw(ctx, canvas)
	}
	for i, rr := range s.rowRects {
		rowCol := widget.Color{}
		switch {
		case i == s.cfg.selected:
			rowCol = s.cs.RowSelected
		case i == s.hovered && !s.cfg.disabled:
			rowCol = s.cs.SurfaceHover
		}
		if i < len(s.rowFades) {
			if s.rowFades[i].resolve(ctx, rowCol) {
				s.schedule(ctx)
				s.SetNeedsRedraw(true)
			}
			if !s.rowFades[i].current().IsTransparent() {
				canvas.DrawRoundRect(rr, s.rowFades[i].current(), s.theme.Radii().M)
			}
		}
		// Radio indicator.
		radioX := rr.Min.X + sectionItemPadX
		radioY := rr.Min.Y + (rr.Height()-sectionRadioSize)/2
		ring := geometry.NewRect(radioX, radioY, sectionRadioSize, sectionRadioSize)
		selected := i == s.cfg.selected
		if selected {
			canvas.DrawCircle(geometry.Pt(ring.Min.X+sectionRadioSize/2, ring.Min.Y+sectionRadioSize/2), sectionRadioSize/2, s.cs.Accent)
			canvas.DrawCircle(geometry.Pt(ring.Min.X+sectionRadioSize/2, ring.Min.Y+sectionRadioSize/2), sectionRadioSize/2-4, s.cs.AccentText)
		} else {
			canvas.StrokeCircle(geometry.Pt(ring.Min.X+sectionRadioSize/2, ring.Min.Y+sectionRadioSize/2), sectionRadioSize/2-1, s.cs.Divider, 1)
		}
		// Label.
		colour := s.cs.Text
		if selected {
			colour = s.cs.RowSelectedText
		}
		label := primitives.Text(s.cfg.items[i].Label).
			FontSize(s.theme.FontSize(tasteful.SizeSecondary)).Color(colour)
		labelX := ring.Max.X + sectionItemPadX
		labelR := geometry.NewRect(labelX, rr.Min.Y, rr.Max.X-labelX, rr.Height())
		label.SetBounds(labelR)
		label.Draw(ctx, canvas)
	}
}

// Event handles pointer and keyboard selection.
func (s *SectionListWidget) Event(ctx widget.Context, e event.Event) bool {
	if s.cfg.disabled || len(s.cfg.items) == 0 {
		return false
	}
	switch ev := e.(type) {
	case *event.MouseEvent:
		return s.handleMouse(ctx, ev)
	case *event.KeyEvent:
		if !s.IsFocused() || !ev.IsPress() {
			return false
		}
		switch ev.Key {
		case event.KeyUp:
			s.selectRow(s.cfg.selected - 1)
			return true
		case event.KeyDown:
			s.selectRow(s.cfg.selected + 1)
			return true
		case event.KeyHome:
			s.selectRow(0)
			return true
		case event.KeyEnd:
			s.selectRow(len(s.cfg.items) - 1)
			return true
		}
	}
	return false
}

func (s *SectionListWidget) handleMouse(ctx widget.Context, e *event.MouseEvent) bool {
	switch e.MouseType {
	case event.MouseEnter:
		if i := s.rowAt(e.Position); i >= 0 && i != s.cfg.selected {
			s.hovered = i
			s.SetNeedsRedraw(true)
			ctx.InvalidateRect(s.Bounds())
		}
		return true
	case event.MouseLeave:
		if s.hovered >= 0 {
			s.hovered = -1
			s.SetNeedsRedraw(true)
			ctx.InvalidateRect(s.Bounds())
		}
		return true
	case event.MousePress:
		if e.Button != event.ButtonLeft {
			return false
		}
		if i := s.rowAt(e.Position); i >= 0 {
			ctx.RequestFocus(s)
			s.selectRow(i)
			return true
		}
	}
	return false
}

// rowAt maps a local position to a row index, or -1.
func (s *SectionListWidget) rowAt(p geometry.Point) int {
	for i, rr := range s.rowRects {
		if rr.Contains(p) {
			return i
		}
	}
	return -1
}

// schedule asks for another frame while a row is fading.
func (s *SectionListWidget) schedule(ctx widget.Context) {
	if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		ctx.InvalidateRect(s.Bounds())
	}
}

// AccessibilityRole reports the radio-group role.
func (s *SectionListWidget) AccessibilityRole() a11y.Role { return a11y.RoleRadioGroup }

// AccessibilityLabel returns the group label.
func (s *SectionListWidget) AccessibilityLabel() string {
	if s.cfg.a11yLabel != "" {
		return s.cfg.a11yLabel
	}
	return "Section list"
}

// AccessibilityHint describes the interaction.
func (s *SectionListWidget) AccessibilityHint() string {
	return "Use arrow keys to change the selection"
}

// AccessibilityValue returns the selected label.
func (s *SectionListWidget) AccessibilityValue() string {
	if s.cfg.selected >= 0 && s.cfg.selected < len(s.cfg.items) {
		return s.cfg.items[s.cfg.selected].Label
	}
	return ""
}

// AccessibilityState exposes the disabled state.
func (s *SectionListWidget) AccessibilityState() a11y.State {
	return a11y.State{Disabled: s.cfg.disabled}
}

// AccessibilityActions lists the supported action.
func (s *SectionListWidget) AccessibilityActions() []a11y.Action {
	return []a11y.Action{a11y.ActionClick}
}
