package component

import (
	"fmt"
	"math"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/core/splitview"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// panelSplitDivider is the default divider (drag handle) thickness.
const panelSplitDivider float32 = 6

// panelSplitKeyStep is the size delta per arrow key on the focused divider;
// holding Shift multiplies it by [panelSplitKeyStepShift].
const (
	panelSplitKeyStep      float32 = 16
	panelSplitKeyStepShift float32 = 64
)

// panelSplitConfig holds the resolved options for a [PanelSplit].
type panelSplitConfig struct {
	first, second widget.Widget
	size          state.Signal[float32]
	sizeSecond    bool
	vertical      bool
	minFirst      float32
	minSecond     float32
	divider       float32
	collapsed     state.Signal[bool]
}

// PanelSplitOption configures a [PanelSplit].
type PanelSplitOption func(*panelSplitConfig)

// PanelSplitFirst sets the first (left or top) panel.
func PanelSplitFirst(w widget.Widget) PanelSplitOption {
	return func(c *panelSplitConfig) { c.first = w }
}

// PanelSplitSecond sets the second (right or bottom) panel.
func PanelSplitSecond(w widget.Widget) PanelSplitOption {
	return func(c *panelSplitConfig) { c.second = w }
}

// PanelSplitSize binds the sized panel's width (height when vertical), in
// logical pixels, to sig. The panel keeps this size when the window is
// resized, and a divider drag writes the new size back. Keep the signal
// outside the widget tree so the size survives rebuilding the tree.
func PanelSplitSize(sig state.Signal[float32]) PanelSplitOption {
	return func(c *panelSplitConfig) { c.size = sig }
}

// PanelSplitSizeSecond makes the second panel the sized one (an inspector or
// side panel on the right); by default the first panel (a sidebar) is sized.
func PanelSplitSizeSecond() PanelSplitOption {
	return func(c *panelSplitConfig) { c.sizeSecond = true }
}

// PanelSplitVertical stacks the panels top to bottom.
func PanelSplitVertical() PanelSplitOption {
	return func(c *panelSplitConfig) { c.vertical = true }
}

// PanelSplitMinFirst sets the minimum size of the first panel.
func PanelSplitMinFirst(px float32) PanelSplitOption {
	return func(c *panelSplitConfig) { c.minFirst = px }
}

// PanelSplitMinSecond sets the minimum size of the second panel.
func PanelSplitMinSecond(px float32) PanelSplitOption {
	return func(c *panelSplitConfig) { c.minSecond = px }
}

// PanelSplitDividerWidth sets the divider thickness (default 6).
func PanelSplitDividerWidth(px float32) PanelSplitOption {
	return func(c *panelSplitConfig) { c.divider = px }
}

// PanelSplitCollapsed drives the collapsed state of the sized panel from an
// external signal. When sig is true the sized panel takes 0 width (the divider
// collapses with it) and its minimum size is not applied — use it to replace
// the core split view's widget-local double-click collapse, whose state is lost
// when the tree is rebuilt.
func PanelSplitCollapsed(sig state.Signal[bool]) PanelSplitOption {
	return func(c *panelSplitConfig) { c.collapsed = sig }
}

// PanelSplit divides its space between two panels with a draggable divider,
// keeping one panel at a fixed pixel size — the app-shell layout for a sidebar
// beside content, or content beside an inspector. Unlike a ratio-based
// [SplitView], the sized panel does not grow and shrink with the window, and
// both minimum sizes hold at every window size, not only while dragging. When
// the space cannot fit both minimums, the first panel's minimum wins.
//
//	component.PanelSplit(theme,
//		component.PanelSplitFirst(sidebar),
//		component.PanelSplitSecond(content),
//		component.PanelSplitSize(sidebarWidth), // state.Signal[float32], e.g. 254
//		component.PanelSplitMinFirst(220),
//		component.PanelSplitMinSecond(480),
//	)
func PanelSplit(theme *tasteful.Theme, opts ...PanelSplitOption) *PanelSplitWidget {
	cfg := panelSplitConfig{divider: panelSplitDivider}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.size == nil {
		cfg.size = state.NewSignal[float32](240)
	}
	p := &PanelSplitWidget{cfg: cfg, ratio: state.NewSignal[float32](0.5), theme: theme}
	orient := splitview.Horizontal
	if cfg.vertical {
		orient = splitview.Vertical
	}
	p.split = SplitView(theme,
		splitview.First(cfg.first),
		splitview.Second(cfg.second),
		splitview.OrientationOpt(orient),
		splitview.RatioSignal(p.ratio),
		splitview.MinFirst(cfg.minFirst),
		splitview.MinSecond(cfg.minSecond),
		splitview.DividerWidth(cfg.divider),
		splitview.OnRatioChange(p.adoptRatio),
	)
	p.SetVisible(true)
	p.SetEnabled(true)
	p.AddChild(p.split)
	return p
}

// PanelSplitWidget is the [PanelSplit] implementation. It derives the core
// split view's ratio from the pixel size on every layout.
type PanelSplitWidget struct {
	widget.WidgetBase
	cfg   panelSplitConfig
	split *splitview.Widget
	ratio state.Signal[float32]
	total float32 // panel space (extent minus divider) at the last layout
	theme *tasteful.Theme

	// displayRatio is the ratio actually applied to the split. It eases toward
	// the resolved target over the theme's Medium duration so a collapse/expand
	// animates the sized pane between widths, while the underlying size signal
	// is left untouched so it still ends at the right value. Window-resize and
	// direct size-signal changes snap (keeping the sized pane at its pixel
	// size); divider drags set noAnimate and snap instead.
	displayRatio  float32
	ratioInit     bool // displayRatio has been seeded from the first layout
	noAnimate     bool // set while the user is dragging the divider
	lastCollapsed bool // the collapsed state displayRatio is settled toward
	animating     bool // a collapse/expand transition is still easing
	animFrom      float32
	animTo        float32
	animT         float32
}

// Split returns the underlying core split view.
func (p *PanelSplitWidget) Split() *splitview.Widget { return p.split }

// adoptRatio stores a dragged ratio as the sized panel's new pixel size.
func (p *PanelSplitWidget) adoptRatio(r float32) {
	if p.total <= 0 {
		return
	}
	px := r * p.total
	if p.cfg.sizeSecond {
		px = p.total - px
	}
	p.cfg.size.Set(px)
}

// resolveRatio converts the pixel size to a ratio of total, honouring both
// minimum sizes. When collapsed, the sized panel takes 0 width and the
// minimums are not applied for it.
func (p *PanelSplitWidget) resolveRatio(total float32) float32 {
	if p.collapsed() {
		if p.cfg.sizeSecond {
			return 1
		}
		return 0
	}
	first := p.cfg.size.Get()
	if p.cfg.sizeSecond {
		first = total - first
	}
	if total-first < p.cfg.minSecond {
		first = total - p.cfg.minSecond
	}
	if first < p.cfg.minFirst {
		first = p.cfg.minFirst
	}
	r := first / total
	return float32(math.Max(0, math.Min(1, float64(r))))
}

// collapsed reports whether the sized panel is collapsed by the external signal.
func (p *PanelSplitWidget) collapsed() bool {
	return p.cfg.collapsed != nil && p.cfg.collapsed.Get()
}

// Layout sets the split ratio for the available extent, then lays out the
// split view.
func (p *PanelSplitWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	extent := c.MaxWidth
	if p.cfg.vertical {
		extent = c.MaxHeight
	}
	if total := extent - p.cfg.divider; total > 0 && extent < geometry.Infinity {
		p.total = total
		curCollapsed := p.collapsed()
		target := p.resolveRatio(total)

		switch {
		case !p.ratioInit:
			// A freshly rebuilt widget must land on its final state.
			p.displayRatio = target
			p.ratioInit = true
			p.animating = false
		case p.noAnimate || reducedMotion(p.theme):
			// An active drag and reduced motion both jump straight to target.
			p.displayRatio = target
			p.animating = false
		case curCollapsed != p.lastCollapsed:
			// A collapse/expand toggle animates the pane between widths.
			p.animating = true
			p.animFrom = p.displayRatio
			p.animTo = target
			p.animT = 0
		}

		if p.animating {
			p.animating = p.easeRatio(ctx)
		} else if p.displayRatio != target {
			p.displayRatio = target
		}
		p.lastCollapsed = curCollapsed

		if p.ratio.Get() != p.displayRatio {
			p.ratio.Set(p.displayRatio)
		}
	}
	size := widget.LayoutChild(p.split, ctx, c)
	p.split.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return size
}

// easeRatio advances a collapse/expand transition by one Medium frame, easing
// the pane ratio with the theme's standard (ease-in-out) curve to the target
// set when the toggle began. It reports whether the transition is still
// running. Window-resize and drag changes snap instead (target == displayRatio
// is handled by the caller).
func (p *PanelSplitWidget) easeRatio(ctx widget.Context) bool {
	m := motionOf(p.theme)
	dt := float32(ctx.DeltaTime().Seconds())
	if dt <= 0 {
		dt = 1.0 / 60.0
	}
	p.animT += dt / float32(m.Medium.Seconds())
	if p.animT >= 1 {
		p.displayRatio = p.animTo
		return false
	}
	p.displayRatio = p.animFrom + (p.animTo-p.animFrom)*m.Standard(p.animT)
	p.schedule(ctx)
	p.MarkNeedsLayout()
	return true
}

// schedule asks for another frame while the pane is animating.
func (p *PanelSplitWidget) schedule(ctx widget.Context) {
	if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		ctx.InvalidateRect(p.Bounds())
	}
}

// Draw paints the split view in the widget's local space.
func (p *PanelSplitWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !p.IsVisible() {
		return
	}
	canvas.PushTransform(p.Bounds().Min)
	widget.StampScreenOrigin(p.split, canvas)
	widget.DrawChild(p.split, ctx, canvas)
	canvas.PopTransform()
}

// Event forwards input to the split view in the widget's local space, and
// resizes the sized panel from the arrow keys when the divider is focused.
func (p *PanelSplitWidget) Event(ctx widget.Context, e event.Event) bool {
	if !p.IsVisible() || !p.IsEnabled() {
		return false
	}
	switch ev := e.(type) {
	case *event.MouseEvent:
		l := *ev
		l.Position = ev.Position.Sub(p.Bounds().Min)
		consumed := p.split.Event(ctx, &l)
		// A left-button drag resizes the pane; suppress animation while the
		// pointer is down so the divider tracks the cursor instead of easing.
		switch ev.MouseType {
		case event.MousePress:
			if ev.Button == event.ButtonLeft {
				p.noAnimate = true
			}
			// Focusing the divider while dragging lets the arrow keys continue a
			// resize after the pointer is released.
			if p.isOnDivider(l.Position) {
				ctx.RequestFocus(p)
			}
		case event.MouseRelease:
			p.noAnimate = false
		}
		return consumed
	case *event.WheelEvent:
		l := *ev
		l.Position = ev.Position.Sub(p.Bounds().Min)
		return p.split.Event(ctx, &l)
	case *event.KeyEvent:
		if p.IsFocused() {
			return p.handleKey(ctx, ev)
		}
		return p.split.Event(ctx, e)
	}
	return p.split.Event(ctx, e)
}

// IsFocusable implements [widget.Focusable]; the divider is focusable so arrow
// keys can resize the sized panel.
func (p *PanelSplitWidget) IsFocusable() bool { return p.IsVisible() && p.IsEnabled() }

// isOnDivider reports whether a local point is within the divider region.
func (p *PanelSplitWidget) isOnDivider(pos geometry.Point) bool {
	dr := p.dividerRect()
	return dr.Contains(pos)
}

// dividerRect returns the current divider rectangle in local coordinates,
// derived from the last layout ratio.
func (p *PanelSplitWidget) dividerRect() geometry.Rect {
	b := p.split.Bounds()
	if b.IsEmpty() {
		return geometry.Rect{}
	}
	divW := p.cfg.divider
	total := b.Width() - divW
	if p.cfg.vertical {
		total = b.Height() - divW
	}
	ratio := p.ratio.Get()
	first := total * ratio
	if p.cfg.vertical {
		return geometry.NewRect(0, first, b.Width(), divW)
	}
	return geometry.NewRect(first, 0, divW, b.Height())
}

// handleKey resizes the sized panel by [panelSplitKeyStep] per arrow key
// (Shift: [panelSplitKeyStepShift]), clamped to the minimum sizes.
func (p *PanelSplitWidget) handleKey(ctx widget.Context, e *event.KeyEvent) bool {
	if e.KeyType != event.KeyPress && e.KeyType != event.KeyRepeat {
		return false
	}
	step := panelSplitKeyStep
	if e.IsShift() {
		step = panelSplitKeyStepShift
	}
	var delta float32
	switch e.Key {
	case event.KeyLeft:
		if p.cfg.vertical {
			return false
		}
		delta = -step
	case event.KeyRight:
		if p.cfg.vertical {
			return false
		}
		delta = step
	case event.KeyUp:
		if !p.cfg.vertical {
			return false
		}
		delta = -step
	case event.KeyDown:
		if !p.cfg.vertical {
			return false
		}
		delta = step
	default:
		return false
	}
	p.adjustSize(delta)
	return true
}

// adjustSize moves the sized panel by delta, clamped to both minimum sizes.
func (p *PanelSplitWidget) adjustSize(delta float32) {
	size := p.cfg.size.Get() + delta
	if size < p.sizedMin() {
		size = p.sizedMin()
	}
	if total := p.total; total > 0 {
		if size > total-p.otherMin() {
			size = total - p.otherMin()
		}
	}
	if size < 0 {
		size = 0
	}
	p.cfg.size.Set(size)
}

// sizedMin returns the minimum size of the sized panel.
func (p *PanelSplitWidget) sizedMin() float32 {
	if p.cfg.sizeSecond {
		return p.cfg.minSecond
	}
	return p.cfg.minFirst
}

// otherMin returns the minimum size of the unsized panel.
func (p *PanelSplitWidget) otherMin() float32 {
	if p.cfg.sizeSecond {
		return p.cfg.minFirst
	}
	return p.cfg.minSecond
}

// AccessibilityRole reports a slider-like role for the resizable divider.
func (p *PanelSplitWidget) AccessibilityRole() a11y.Role { return a11y.RoleSlider }

// AccessibilityLabel describes the divider.
func (p *PanelSplitWidget) AccessibilityLabel() string { return "Panel split divider" }

// AccessibilityHint describes the interaction.
func (p *PanelSplitWidget) AccessibilityHint() string { return "Use arrow keys to resize" }

// AccessibilityValue returns the current size in pixels.
func (p *PanelSplitWidget) AccessibilityValue() string {
	return fmt.Sprintf("%.0f", p.cfg.size.Get())
}

// AccessibilityState exposes the size range.
func (p *PanelSplitWidget) AccessibilityState() a11y.State {
	return a11y.State{
		ValueMin: a11y.Float64Ptr(float64(p.sizedMin())),
		ValueMax: a11y.Float64Ptr(float64(p.total)),
		ValueNow: a11y.Float64Ptr(float64(p.cfg.size.Get())),
	}
}

// AccessibilityActions lists the resize actions.
func (p *PanelSplitWidget) AccessibilityActions() []a11y.Action {
	return []a11y.Action{a11y.ActionIncrement, a11y.ActionDecrement}
}

var _ a11y.Accessible = (*PanelSplitWidget)(nil)

var _ widget.Focusable = (*PanelSplitWidget)(nil)

// Mount re-lays out the split when the size or collapse signal changes from
// outside.
func (p *PanelSplitWidget) Mount(ctx widget.Context) {
	if sched := ctx.Scheduler(); sched != nil {
		p.AddBinding(state.BindToSchedulerLayout(p.cfg.size, p, sched))
		if p.cfg.collapsed != nil {
			p.AddBinding(state.BindToSchedulerLayout(p.cfg.collapsed, p, sched))
		}
	}
}

// Unmount releases the bindings (handled by WidgetBase).
func (p *PanelSplitWidget) Unmount() {}
