package component

import (
	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/core/chip"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// chipGroupConfig holds the resolved options for a [ChipGroup].
type chipGroupConfig struct {
	items     []string
	selected  int
	onChange  func(int)
	disabled  bool
	a11yLabel string
}

// ChipGroupOption configures a [ChipGroup].
type ChipGroupOption func(*chipGroupConfig)

// ChipGroupItems sets the chip labels.
func ChipGroupItems(items ...string) ChipGroupOption {
	return func(c *chipGroupConfig) { c.items = items }
}

// ChipGroupSelected sets the initially selected index.
func ChipGroupSelected(i int) ChipGroupOption {
	return func(c *chipGroupConfig) { c.selected = i }
}

// ChipGroupOnChange sets the callback invoked with the new index when the user
// picks a different chip.
func ChipGroupOnChange(fn func(int)) ChipGroupOption {
	return func(c *chipGroupConfig) { c.onChange = fn }
}

// ChipGroupDisabled disables every chip in the group.
func ChipGroupDisabled(v bool) ChipGroupOption {
	return func(c *chipGroupConfig) { c.disabled = v }
}

// ChipGroupLabel sets the accessibility label for the group.
func ChipGroupLabel(s string) ChipGroupOption {
	return func(c *chipGroupConfig) { c.a11yLabel = s }
}

// ChipGroup renders a single-choice set of chips that wraps onto further lines
// when it runs out of width. It is the switcher for filters and for section
// lists too long for a [Segmented] control: the selected chip carries the
// selected chip styling, and picking another chip moves the selection.
//
//	component.ChipGroup(theme,
//		component.ChipGroupItems("All", "Running", "Failed"),
//		component.ChipGroupSelected(0),
//		component.ChipGroupOnChange(func(i int) { /* ... */ }),
//	)
//
// Chips respond to the pointer and to Enter/Space; the group reports itself
// as a radio group to assistive technology.
func ChipGroup(theme *tasteful.Theme, opts ...ChipGroupOption) widget.Widget {
	var cfg chipGroupConfig
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.selected < 0 || cfg.selected >= len(cfg.items) {
		cfg.selected = 0
	}

	g := &chipGroupWidget{cfg: cfg}
	g.SetVisible(true)
	g.SetEnabled(true)
	chips := make([]widget.Widget, len(cfg.items))
	g.selected = make([]state.Signal[bool], len(cfg.items))
	for i, label := range cfg.items {
		i := i
		g.selected[i] = state.NewSignal(i == cfg.selected)
		chips[i] = Chip(theme,
			chip.Label(label),
			chip.SelectedSignal(g.selected[i]),
			chip.Disabled(cfg.disabled),
			chip.OnClick(func() { g.selectIndex(i) }),
		)
	}
	g.flow = Flow(FlowItems(chips...), FlowGap(tasteful.SpaceXS+tasteful.SpaceXXS))
	g.AddChild(g.flow)
	return g
}

// chipGroupWidget is the [ChipGroup] implementation: a [Flow] of chips plus
// the shared selection.
type chipGroupWidget struct {
	widget.WidgetBase
	cfg      chipGroupConfig
	flow     widget.Widget
	selected []state.Signal[bool]
}

var _ a11y.Accessible = (*chipGroupWidget)(nil)

// selectIndex moves the selection to chip i and notifies the listener.
func (g *chipGroupWidget) selectIndex(i int) {
	if g.cfg.disabled || i < 0 || i >= len(g.cfg.items) {
		return
	}
	if i == g.cfg.selected {
		// Keep the current chip selected; a single-choice group cannot be
		// emptied by clicking its selection again.
		g.selected[i].Set(true)
		return
	}
	g.selected[g.cfg.selected].Set(false)
	g.selected[i].Set(true)
	g.cfg.selected = i
	if g.cfg.onChange != nil {
		g.cfg.onChange(i)
	}
}

// Layout lays out the wrapped chips.
func (g *chipGroupWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := widget.LayoutChild(g.flow, ctx, c)
	if setter, ok := g.flow.(interface{ SetBounds(geometry.Rect) }); ok {
		setter.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	}
	return size
}

// Draw paints the chips.
func (g *chipGroupWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	canvas.PushTransform(g.Bounds().Min)
	widget.StampScreenOrigin(g.flow, canvas)
	widget.DrawChild(g.flow, ctx, canvas)
	canvas.PopTransform()
}

// Event forwards input to the chips.
func (g *chipGroupWidget) Event(ctx widget.Context, e event.Event) bool {
	if !g.IsVisible() || !g.IsEnabled() {
		return false
	}
	return dispatchLocal(g.Bounds(), []widget.Widget{g.flow}, ctx, e)
}

// AccessibilityRole reports the radio-group role.
func (g *chipGroupWidget) AccessibilityRole() a11y.Role { return a11y.RoleRadioGroup }

// AccessibilityLabel returns the group label.
func (g *chipGroupWidget) AccessibilityLabel() string {
	if g.cfg.a11yLabel != "" {
		return g.cfg.a11yLabel
	}
	return "Chip group"
}

// AccessibilityHint describes the interaction.
func (g *chipGroupWidget) AccessibilityHint() string { return "Activate a chip to select it" }

// AccessibilityValue returns the selected label.
func (g *chipGroupWidget) AccessibilityValue() string {
	if g.cfg.selected >= 0 && g.cfg.selected < len(g.cfg.items) {
		return g.cfg.items[g.cfg.selected]
	}
	return ""
}

// AccessibilityState exposes the disabled state.
func (g *chipGroupWidget) AccessibilityState() a11y.State {
	return a11y.State{Disabled: g.cfg.disabled}
}

// AccessibilityActions lists the supported action.
func (g *chipGroupWidget) AccessibilityActions() []a11y.Action {
	return []a11y.Action{a11y.ActionClick}
}
