package component

import (
	"math"
	"time"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// StatusVariant selects the status colour of a [StatusDot].
type StatusVariant int

const (
	// StatusNeutral is a muted dot for idle or unknown state.
	StatusNeutral StatusVariant = iota
	// StatusOK marks a healthy, completed or connected state.
	StatusOK
	// StatusBusy marks in-progress work; its dot pulses by default.
	StatusBusy
	// StatusError marks a failed or disconnected state.
	StatusError
	// StatusWarning marks an attention-required (not actively working) state —
	// for example a task blocked on input. It draws the amber warning colour but
	// does not pulse, so it reads as "needs attention" rather than "in progress".
	StatusWarning
)

const (
	statusDotSize float32 = 6
	statusDotGap  float32 = 7
	statusDotFont float32 = 12
)

// statusDotConfig holds the resolved options for a [StatusDot].
type statusDotConfig struct {
	variant StatusVariant
	size    float32
	label   string
	pulse   *bool
	onClick func()
	tooltip string
	motion  *MotionState
	key     string
}

// StatusDotOption configures a [StatusDot].
type StatusDotOption func(*statusDotConfig)

// StatusDotVariant sets the semantic colour of the dot.
func StatusDotVariant(v StatusVariant) StatusDotOption {
	return func(c *statusDotConfig) { c.variant = v }
}

// StatusDotSize overrides the dot diameter (default 6px).
func StatusDotSize(v float32) StatusDotOption {
	return func(c *statusDotConfig) { c.size = v }
}

// StatusDotLabel places text to the right of the dot.
func StatusDotLabel(s string) StatusDotOption {
	return func(c *statusDotConfig) { c.label = s }
}

// StatusDotPulse forces the pulse animation on or off. By default only
// [StatusBusy] pulses.
func StatusDotPulse(v bool) StatusDotOption {
	return func(c *statusDotConfig) { c.pulse = &v }
}

// StatusDotOnClick makes the status dot a button: it becomes focusable,
// activates with a left click or Enter/Space, and reports itself to assistive
// tech as a button (the status semantics stay on the label and the Busy state).
// A dot with no handler stays a plain indicator.
func StatusDotOnClick(fn func()) StatusDotOption {
	return func(c *statusDotConfig) { c.onClick = fn }
}

// StatusDotTooltip shows a small hover label above the dot (for example the
// state's long-form name). It is shown as an overlay while the pointer is over
// the indicator.
func StatusDotTooltip(s string) StatusDotOption {
	return func(c *statusDotConfig) { c.tooltip = s }
}

// StatusDotMotion keys a status dot's open tooltip overlay into the app-owned
// [MotionState] so a whole-tree rebuild replaces the overlay cleanly at the new
// bounds instead of leaving a stale overlay on the window's stack. key must be
// stable across rebuilds for the same indicator.
func StatusDotMotion(m *MotionState, key string) StatusDotOption {
	return func(c *statusDotConfig) {
		c.motion = m
		c.key = key
	}
}

// StatusDot renders the small status indicator the design language uses next to sync
// state: a 6px circle whose colour encodes the state, optionally followed by
// a label. Busy dots pulse on the [tasteful.MotionLoop] cadence.
//
//	component.StatusDot(theme, component.StatusDotVariant(component.StatusBusy), component.StatusDotLabel("Saving…"))
func StatusDot(theme *tasteful.Theme, opts ...StatusDotOption) widget.Widget {
	cfg := statusDotConfig{variant: StatusNeutral, size: statusDotSize}
	for _, opt := range opts {
		opt(&cfg)
	}
	d := &statusDotWidget{theme: theme, cfg: cfg}
	if cfg.motion != nil && cfg.key != "" {
		d.tipState = cfg.motion.Entry(cfg.key)
		d.tipState.kind = motionTooltip
	}
	d.SetVisible(true)
	d.SetEnabled(true)
	if cfg.label != "" {
		d.label = primitives.Text(cfg.label).FontSize(theme.FontSize(statusDotFont))
	}
	return d
}

// statusDotWidget paints a coloured circle and an optional label.
type statusDotWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   statusDotConfig
	label *primitives.TextWidget

	labelSize geometry.Size
	started   time.Time
	pressed   bool

	tip      widget.Widget
	tipOpen  bool
	tipState *motionEntry
}

var _ a11y.Accessible = (*statusDotWidget)(nil)

var _ widget.Focusable = (*statusDotWidget)(nil)

// pulses reports whether the dot animates.
func (d *statusDotWidget) pulses() bool {
	if d.cfg.pulse != nil {
		return *d.cfg.pulse
	}
	return d.cfg.variant == StatusBusy
}

// Layout returns the dot plus the optional label.
func (d *statusDotWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	d.dropStaleTip(ctx)
	w := d.cfg.size
	h := d.cfg.size
	if d.label != nil {
		d.labelSize = d.label.Layout(ctx, geometry.Loose(geometry.Sz(c.MaxWidth, c.MaxHeight)))
		w += statusDotGap + d.labelSize.Width
		if d.labelSize.Height > h {
			h = d.labelSize.Height
		}
	}
	return c.Constrain(geometry.Sz(w, h))
}

// Draw paints the dot and the label.
func (d *statusDotWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	cs := colorsOf(d.theme)
	b := d.Bounds()

	color := cs.TextSecondary
	switch d.cfg.variant {
	case StatusOK:
		color = cs.SyncOK
	case StatusBusy:
		color = cs.SyncBusy
	case StatusError:
		color = cs.SyncError
	case StatusWarning:
		// The palette's "warning" token is the amber sync-busy value; a warning
		// dot shares it but is drawn steady (it does not pulse above).
		color = cs.SyncBusy
	}

	if d.pulses() && !inStampPass(ctx) {
		if reducedMotion(d.theme) {
			// A busy dot still reads as busy without pulsing: render it at its
			// base colour and do not animate.
		} else {
			if d.started.IsZero() {
				d.started = ctx.Now()
			}
			// Triangle wave over the theme's loop period, alternating
			// 0.35..1 alpha.
			loopMS := int64(motionOf(d.theme).Loop / time.Millisecond)
			elapsed := float32(ctx.Now().Sub(d.started).Milliseconds() % loopMS)
			phase := elapsed / float32(loopMS)
			wave := 1 - float32(math.Abs(float64(2*phase-1)))
			color = color.WithAlpha(0.35 + 0.65*wave)
			d.schedule(ctx)
		}
	}

	diameter := d.cfg.size
	top := b.Min.Y + (b.Height()-diameter)/2
	canvas.DrawRoundRect(
		geometry.NewRect(b.Min.X, top, diameter, diameter),
		color,
		diameter/2,
	)

	if d.label != nil {
		d.label.SetBounds(geometry.NewRect(
			b.Min.X+diameter+statusDotGap,
			b.Min.Y+(b.Height()-d.labelSize.Height)/2,
			d.labelSize.Width,
			d.labelSize.Height,
		))
		d.label.Color(cs.TextSecondary).Draw(ctx, canvas)
	}

	if d.cfg.onClick != nil && d.IsFocused() {
		drawPressableFocusRing(canvas, b, d.theme.Radii().S, cs.Accent.WithAlpha(tasteful.OpacityFocusRing))
	}
}

// schedule keeps frames coming while the dot pulses.
func (d *statusDotWidget) schedule(ctx widget.Context) {
	if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		ctx.InvalidateRect(d.Bounds())
	}
}

// Event handles pointer and keyboard activation when the dot is a button, and
// shows/hides the hover tooltip. A plain indicator ignores all input.
func (d *statusDotWidget) Event(ctx widget.Context, e event.Event) bool {
	if !d.IsVisible() || !d.IsEnabled() {
		return false
	}
	switch ev := e.(type) {
	case *event.MouseEvent:
		return d.handleMouse(ctx, ev)
	case *event.KeyEvent:
		if d.cfg.onClick != nil && d.IsFocused() && (ev.Key == event.KeyEnter || ev.Key == event.KeySpace) {
			return d.handleActivationKey(ctx, ev)
		}
	}
	return false
}

func (d *statusDotWidget) handleMouse(ctx widget.Context, e *event.MouseEvent) bool {
	switch e.MouseType {
	case event.MouseEnter:
		if d.cfg.tooltip != "" {
			d.showTip(ctx)
		}
		if d.cfg.onClick != nil {
			ctx.SetCursor(widget.CursorPointer)
		}
		return false
	case event.MouseLeave:
		if d.tipOpen {
			d.hideTip(ctx)
		}
		ctx.SetCursor(widget.CursorDefault)
		return false
	case event.MousePress:
		if d.cfg.onClick == nil || e.Button != event.ButtonLeft || !d.Bounds().Contains(e.Position) {
			return false
		}
		d.pressed = true
		// Pointer presses do not move keyboard focus (macOS-style): focus comes
		// from Tab or programmatic focus, so clicking the dot never steals focus
		// and never shows a keyboard focus ring.
		ctx.InvalidateRect(d.Bounds())
		return true
	case event.MouseRelease:
		if d.cfg.onClick == nil || e.Button != event.ButtonLeft {
			return false
		}
		wasPressed := d.pressed
		d.pressed = false
		ctx.InvalidateRect(d.Bounds())
		if wasPressed && d.Bounds().Contains(e.Position) {
			d.activate()
		}
		return true
	}
	return false
}

// handleActivationKey mirrors the core button: a key press runs the pressed
// state and the key release fires the activation.
func (d *statusDotWidget) handleActivationKey(ctx widget.Context, e *event.KeyEvent) bool {
	switch e.KeyType {
	case event.KeyPress:
		d.pressed = true
		ctx.InvalidateRect(d.Bounds())
		return true
	case event.KeyRelease:
		wasPressed := d.pressed
		d.pressed = false
		ctx.InvalidateRect(d.Bounds())
		if wasPressed {
			d.activate()
		}
		return true
	}
	return false
}

// activate fires the click callback.
func (d *statusDotWidget) activate() {
	if d.cfg.onClick != nil {
		d.cfg.onClick()
	}
}

// dropStaleTip removes a tooltip overlay pushed by a previous build of this
// keyed dot. The rebuilt dot's hover replay (or next MouseEnter) pushes a fresh
// overlay at its new bounds before the frame paints, so the tooltip stays
// visible without flicker and without stacking duplicates. If the pointer is no
// longer over the dot, the old overlay is simply removed.
func (d *statusDotWidget) dropStaleTip(ctx widget.Context) {
	if d.tipState == nil || !d.tipState.tooltip.open || d.tipState.tooltip.owner == d {
		return
	}
	ts := &d.tipState.tooltip
	if om := ctx.OverlayManager(); om != nil && ts.tip != nil {
		om.RemoveOverlay(ts.tip)
	}
	*ts = tooltipState{}
}

// showTip pushes the tooltip overlay above the dot.
func (d *statusDotWidget) showTip(ctx widget.Context) {
	d.dropStaleTip(ctx)
	if d.tipOpen || d.cfg.tooltip == "" {
		return
	}
	om := ctx.OverlayManager()
	if om == nil {
		return
	}
	size := statusTipSize(d.theme, d.cfg.tooltip)
	anchor := d.ScreenBounds()
	if anchor.IsEmpty() {
		anchor = d.Bounds()
	}
	pos := popover.CalculatePosition(popover.Top, anchor, size, ctx.WindowSize(), statusTipGap)
	tip := &statusTip{theme: d.theme, text: d.cfg.tooltip, size: size}
	tip.SetBounds(geometry.FromPointSize(pos, size))
	tip.SetVisible(true)
	tip.SetEnabled(true)
	d.tip = tip
	d.tipOpen = true
	om.PushOverlay(tip, func() { d.hideTip(ctx) })
	if d.tipState != nil {
		d.tipState.tooltip = tooltipState{open: true, owner: d, tip: tip}
	}
}

// hideTip removes the tooltip overlay.
func (d *statusDotWidget) hideTip(ctx widget.Context) {
	if !d.tipOpen {
		return
	}
	d.tipOpen = false
	if om := ctx.OverlayManager(); om != nil && d.tip != nil {
		om.RemoveOverlay(d.tip)
	}
	if d.tipState != nil && d.tipState.tooltip.owner == d {
		d.tipState.tooltip = tooltipState{}
	}
	d.tip = nil
}

// IsFocusable implements [widget.Focusable]: only a clickable dot is a focus
// target.
func (d *statusDotWidget) IsFocusable() bool {
	return d.IsVisible() && d.IsEnabled() && d.cfg.onClick != nil
}

// AccessibilityRole reports a button when clickable, otherwise a status bar
// when labelled, otherwise an image.
func (d *statusDotWidget) AccessibilityRole() a11y.Role {
	if d.cfg.onClick != nil {
		return a11y.RoleButton
	}
	if d.cfg.label != "" {
		return a11y.RoleStatusBar
	}
	return a11y.RoleImage
}

// AccessibilityLabel returns the label or the variant name.
func (d *statusDotWidget) AccessibilityLabel() string {
	if d.cfg.label != "" {
		return d.cfg.label
	}
	switch d.cfg.variant {
	case StatusOK:
		return "OK"
	case StatusBusy:
		return "Busy"
	case StatusError:
		return "Error"
	case StatusWarning:
		return "Warning"
	}
	return "Idle"
}

// AccessibilityHint describes the interaction for a clickable dot.
func (d *statusDotWidget) AccessibilityHint() string {
	if d.cfg.onClick != nil {
		return "Activates"
	}
	return ""
}

// AccessibilityValue is empty.
func (d *statusDotWidget) AccessibilityValue() string { return "" }

// AccessibilityState reports busy state while pulsing.
func (d *statusDotWidget) AccessibilityState() a11y.State {
	return a11y.State{Busy: d.pulses()}
}

// AccessibilityActions reports the click action when the dot is a button.
func (d *statusDotWidget) AccessibilityActions() []a11y.Action {
	if d.cfg.onClick == nil {
		return nil
	}
	return []a11y.Action{a11y.ActionClick}
}

// statusTip is the small hover overlay shown above a dot with
// [StatusDotTooltip]. It is pushed onto the overlay stack and painted with the
// shared Tasteful tooltip painter, so it matches the rest of the design
// language.
type statusTip struct {
	widget.WidgetBase

	theme *tasteful.Theme
	text  string
	size  geometry.Size
}

// Layout reports the pre-computed tooltip size.
func (t *statusTip) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	return c.Constrain(t.size)
}

// Draw paints the tooltip surface and its text.
func (t *statusTip) Draw(_ widget.Context, canvas widget.Canvas) {
	if canvas == nil || t.Bounds().IsEmpty() {
		return
	}
	tasteful.PopoverPainter{Theme: t.theme}.PaintTooltip(canvas, &popover.TooltipPaintState{
		Bounds:    t.Bounds(),
		Text:      t.text,
		Placement: popover.Top,
	})
}

// Event ignores input: the tooltip is a passive overlay.
func (t *statusTip) Event(widget.Context, event.Event) bool { return false }

// Children returns nil: the tooltip is a leaf overlay.
func (t *statusTip) Children() []widget.Widget { return nil }

// statusTipGap is the spacing between the dot and its tooltip.
const statusTipGap float32 = 6

// statusTipMaxW caps the tooltip text width before wrapping is approximated.
const statusTipMaxW float32 = 300

// statusTipSize estimates the tooltip size using the same char-width heuristic
// the shared painter uses, so the overlay matches what is drawn.
func statusTipSize(theme *tasteful.Theme, text string) geometry.Size {
	font := theme.FontSize(tasteful.SizeSecondary)
	tw := float32(len([]rune(text))) * font * 0.5
	if tw > statusTipMaxW {
		tw = statusTipMaxW
	}
	width := tw + tasteful.SpaceS*2
	height := font + tasteful.SpaceXSM*2
	return geometry.Sz(width, height)
}
