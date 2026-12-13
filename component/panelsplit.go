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
	maxSize       float32
	divider       float32
	collapsed     state.Signal[bool]
	motion        *MotionState
	key           string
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

// PanelSplitMaxSize sets the maximum size of the sized panel, in logical px
// (0 = unlimited). A size larger than max (from a persisted value, an explicit
// resize, or a drag) is clamped to max on display, and a drag or the arrow keys
// cannot grow the sized panel past it. A collapsed sized panel is unaffected:
// the collapse signal takes it to zero under its own minimum.
func PanelSplitMaxSize(px float32) PanelSplitOption {
	return func(c *panelSplitConfig) { c.maxSize = px }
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

// PanelSplitMotion gives the split an app-owned [MotionState] that outlives
// widget rebuilds, so a collapse/expand (via [PanelSplitCollapsed] or the sized
// panel's width signal) continues its animation instead of starting settled.
// The state is keyed by the [PanelSplitKey]; pass a distinct key per split so
// the rail and a side panel do not share an entry. Pass the same state to the
// [SideNavMotion] and [SectionListMotion] options so all of the app's
// transitions share one state.
func PanelSplitMotion(state *MotionState) PanelSplitOption {
	return func(c *panelSplitConfig) { c.motion = state }
}

// PanelSplitKey sets the stable key the split's motion entry is stored under
// when [PanelSplitMotion] is used. It defaults to "panel"; an app with more than
// one split must give each a distinct key (for example "rail" and "panel").
func PanelSplitKey(key string) PanelSplitOption {
	return func(c *panelSplitConfig) { c.key = key }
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
	cfg := panelSplitConfig{divider: panelSplitDivider, key: "panel"}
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
	if p.cfg.motion != nil {
		// Mark the panel key as part of this build so the collapse/expand entry
		// is pruned only once the split is removed from the tree.
		p.cfg.motion.Entry(p.cfg.key)
	}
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

	// displayRatio eases toward the resolved target over the theme's Medium
	// duration so a collapse/expand animates the sized pane between widths,
	// while the underlying size signal is left untouched so it still ends at
	// the right value. A collapse/expand (a toggle of the collapse signal, or a
	// change to the sized panel's pixel size) animates; window-resize (the size
	// signal unchanged, only the total extent changing) and reduced motion snap,
	// and a divider drag sets noAnimate so it tracks the cursor instead of
	// easing. The animation state is stored in a [ratioState] that lives either
	// widget-locally or in a [MotionState] ([PanelSplitMotion]), so it survives
	// tree rebuilds.
	noAnimate bool       // set while the user is dragging the divider
	local     ratioState // holds the animation state when motion == nil
}

// ratioState returns the animation state this split uses, reading (and marking)
// the entry in the shared motion state when one is configured, else the local
// one.
func (p *PanelSplitWidget) ratioState() *ratioState {
	if p.cfg.motion != nil {
		e := p.cfg.motion.Entry(p.cfg.key)
		e.kind = motionRatio
		return &e.ratio
	}
	return &p.local
}

// Split returns the underlying core split view.
func (p *PanelSplitWidget) Split() *splitview.Widget { return p.split }

// adoptRatio stores a dragged ratio as the sized panel's new pixel size. The
// written size is clamped to the sized panel's minimum and, when the panel can
// run right up to the window edge, to the fitted range so it never exceeds the
// space left after the unsized panel's minimum (and any max size).
func (p *PanelSplitWidget) adoptRatio(r float32) {
	if p.total <= 0 {
		return
	}
	px := r * p.total
	if p.cfg.sizeSecond {
		px = p.total - px
	}
	px = p.clampSized(p.total, px)
	p.cfg.size.Set(px)
}

// resolveRatio converts the pixel size to a ratio of total, honouring both
// minimum sizes and the optional max size. When collapsed, the sized panel
// takes 0 width and the minimums are not applied for it.
func (p *PanelSplitWidget) resolveRatio(total float32) float32 {
	if p.collapsed() {
		if p.cfg.sizeSecond {
			return 1
		}
		return 0
	}
	first := p.clampSized(total, p.cfg.size.Get())
	if p.cfg.sizeSecond {
		first = total - first
	}
	r := first / total
	return float32(math.Max(0, math.Min(1, float64(r))))
}

// clampSized clamps a sized-panel width into its allowed range: at least its
// own minimum, at most the space left over after the unsized panel's minimum
// (so it never crowds out the other pane), and at most the configured max size.
// When the space cannot fit both minimums, the first panel's minimum wins (the
// documented [PanelSplit] rule), whichever panel is the sized one.
func (p *PanelSplitWidget) clampSized(total, size float32) float32 {
	if p.cfg.maxSize > 0 && size > p.cfg.maxSize {
		size = p.cfg.maxSize
	}
	lo := p.sizedMin()
	hi := float32(-1) // No upper bound from the other panel when total is unknown.
	if total > 0 {
		hi = total - p.otherMin()
	}
	if p.cfg.sizeSecond {
		// Sized panel is second: apply its own minimum, then leave room for
		// the first panel's minimum, which wins.
		if size < lo {
			size = lo
		}
		if hi >= 0 && size > hi {
			size = hi
		}
	} else {
		// Sized panel is first: leave room for the second panel, then apply
		// the first panel's own minimum, which wins.
		if hi >= 0 && size > hi {
			size = hi
		}
		if size < lo {
			size = lo
		}
	}
	if size < 0 {
		size = 0
	}
	return size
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
		rs := p.ratioState()
		curCollapsed := p.collapsed()
		curSize := p.cfg.size.Get()
		target := p.resolveRatio(total)

		switch {
		case !rs.init:
			// A freshly built widget must land on its final state.
			rs.display = target
			rs.init = true
			rs.animating = false
		case p.noAnimate || reducedMotion(p.theme):
			// An active drag and reduced motion both jump straight to target.
			rs.display = target
			rs.animating = false
		case curCollapsed != rs.lastCollapsed:
			// A collapse/expand toggle animates the pane between widths.
			rs.animating = true
			rs.from = rs.display
			rs.to = target
			rs.t = 0
		case curSize != rs.lastSize:
			// A change to the sized panel's pixel size (a rail/panel collapse
			// or an explicit resize) animates too; only a window resize (the
			// size unchanged but the total extent changing) snaps, so the sized
			// panel keeps its pixel size.
			rs.animating = true
			rs.from = rs.display
			rs.to = target
			rs.t = 0
		}

		if rs.animating {
			rs.animating = p.easeRatio(rs, ctx)
		} else if rs.display != target {
			rs.display = target
		}
		rs.lastCollapsed = curCollapsed
		rs.lastSize = curSize

		if p.ratio.Get() != rs.display {
			p.ratio.Set(rs.display)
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
func (p *PanelSplitWidget) easeRatio(rs *ratioState, ctx widget.Context) bool {
	m := motionOf(p.theme)
	dt := float32(ctx.DeltaTime().Seconds())
	if dt <= 0 {
		dt = 1.0 / 60.0
	}
	rs.t += dt / float32(m.Medium.Seconds())
	if rs.t >= 1 {
		rs.display = rs.to
		return false
	}
	rs.display = rs.from + (rs.to-rs.from)*m.Standard(rs.t)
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
//
// Clicks on the divider never move keyboard focus: the app's design rule is
// that a click does not steal focus (so a drag, or a click elsewhere to type in
// the composer, leaves the keyboard where it was). The divider remains reachable
// with Tab and resizes with the arrow keys once it is focused.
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

// IsFocusable implements [widget.Focusable]; the divider is focusable (via
// Tab) so arrow keys can resize the sized panel. A mouse press on the divider
// does not move focus to it — see [PanelSplitWidget.Event].
func (p *PanelSplitWidget) IsFocusable() bool { return p.IsVisible() && p.IsEnabled() }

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

// adjustSize moves the sized panel by delta, clamped to both minimum sizes and
// the optional max size.
func (p *PanelSplitWidget) adjustSize(delta float32) {
	size := p.cfg.size.Get() + delta
	p.cfg.size.Set(p.clampSized(p.total, size))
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
