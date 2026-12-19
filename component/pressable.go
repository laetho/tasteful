package component

import (
	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// PressableOption configures a [Pressable].
type PressableOption func(*pressableConfig)

// pressableConfig holds the resolved settings for a [Pressable].
type pressableConfig struct {
	onClick   func()
	selected  bool
	disabled  bool
	role      a11y.Role
	label     string
	radius    float32 // 0 = the theme's S step
	overlay   bool    // draw the interaction fill over the child, for opaque content
	motion    *MotionState
	motionKey string
	focusKey  string
	indicator bool // selected: a quiet accent tint with a leading accent bar
}

// PressableOnClick sets the activation callback.
func PressableOnClick(fn func()) PressableOption {
	return func(c *pressableConfig) { c.onClick = fn }
}

// PressableSelected draws the selected row fill.
func PressableSelected(v bool) PressableOption {
	return func(c *pressableConfig) { c.selected = v }
}

// PressableDisabled disables the container: it ignores input, is not
// focusable, and draws no fill or focus ring.
func PressableDisabled(v bool) PressableOption {
	return func(c *pressableConfig) { c.disabled = v }
}

// PressableRole sets the accessibility role (default [a11y.RoleButton]).
func PressableRole(r a11y.Role) PressableOption {
	return func(c *pressableConfig) { c.role = r }
}

// PressableLabel sets the accessibility label. When empty, the label falls
// back to the child's label if the child is [a11y.Accessible].
func PressableLabel(s string) PressableOption {
	return func(c *pressableConfig) { c.label = s }
}

// PressableRadius overrides the corner radius (default the theme's S step).
func PressableRadius(v float32) PressableOption {
	return func(c *pressableConfig) {
		if v >= 0 {
			c.radius = v
		}
	}
}

// PressableOverlay draws the hover/press/selected fill over the child instead
// of behind it. Use this for a Pressable whose child is an opaque surface (a
// Card), where a fill behind the child would be hidden.
func PressableOverlay() PressableOption {
	return func(c *pressableConfig) { c.overlay = true }
}

// PressableIndicator draws the selected state as a quiet accent tint with a
// short accent bar at the leading edge, instead of the solid selected fill.
// Use it where a selection sits among many quiet rows, such as a sidebar tree.
func PressableIndicator() PressableOption {
	return func(c *pressableConfig) { c.indicator = true }
}

// PressableMotion gives the container an app-owned [MotionState] that outlives
// widget rebuilds, keyed by key, so a mid-hover fade continues across a tree
// rebuild instead of restarting settled. Pass the same state to the other
// motion options so all of the app's transitions share one state.
func PressableMotion(state *MotionState, key string) PressableOption {
	return func(c *pressableConfig) {
		c.motion = state
		c.motionKey = key
	}
}

// PressableFocusKey sets the stable id used to restore keyboard focus to this
// widget after a full widget-tree rebuild. An app that rebuilds its whole tree
// on every dirty frame can record the currently focused widget's key before a
// rebuild and re-focus the widget built with the same key afterwards, so focus
// is not stolen by the rebuild (see [PressableWidget.FocusKey]). When empty the
// widget is not a keyed focus target.
func PressableFocusKey(key string) PressableOption {
	return func(c *pressableConfig) { c.focusKey = key }
}

// FocusKey returns the stable key this widget was built with via
// [PressableFocusKey], or "" when it is not a keyed focus target. It lets an app
// that rebuilds its whole tree on every dirty frame identify the widget that
// held focus across the rebuild and restore focus to the rebuilt instance.
func (p *PressableWidget) FocusKey() string { return p.cfg.focusKey }

// Pressable is a focusable, clickable container. It wraps any child widget and
// adds the interaction behaviour of a button: a quiet hover/press fill (accent
// at the interaction opacities), an optional selected fill, a visible keyboard
// focus ring, Enter/Space activation when focused, and a disabled state. Use it
// for clickable cards, rows, tiles and other surfaces that are not text-only
// buttons.
//
//	component.Pressable(theme,
//		component.Card(theme, component.CardTitle("Run"), component.CardBody(...)),
//		component.PressableOnClick(func() { open.run(id) }),
//		component.PressableOverlay(), // the card surface is opaque, so tint on top
//	)
//
// The container is [a11y.RoleButton] by default ([PressableRole] to override)
// and reports its accessibility label via [PressableLabel] (or the child's).
// It is focusable and activates on click, Enter and Space.
func Pressable(theme *tasteful.Theme, child widget.Widget, opts ...PressableOption) *PressableWidget {
	cfg := pressableConfig{role: a11y.RoleButton}
	for _, opt := range opts {
		opt(&cfg)
	}
	p := &PressableWidget{theme: theme, cfg: cfg, child: child, cs: colorsOf(theme)}
	p.bg.theme = theme
	if cfg.motion != nil {
		p.bg.state = cfg.motion
		p.bg.key = cfg.motionKey
		// Stamp the key as part of this build so a rebuild that carries on the
		// fade does not have its entry pruned while the widget is in the tree.
		cfg.motion.Entry(cfg.motionKey)
	}
	p.SetVisible(true)
	p.SetEnabled(true)
	return p
}

// PressableWidget is the [Pressable] implementation: a leaf widget that lays
// out and draws its single child and handles pointer and keyboard activation.
type PressableWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   pressableConfig
	cs    tasteful.ColorScheme
	child widget.Widget

	hover   bool
	pressed bool

	// bg fades the hover/press/selected fill over [tasteful.MotionFast].
	bg colorFade
}

var _ a11y.Accessible = (*PressableWidget)(nil)

var _ widget.Focusable = (*PressableWidget)(nil)

// radius resolves the corner radius: the caller override, or the theme's S
// step (the control radius, matching buttons and quiet rows).
func (p *PressableWidget) radius() float32 {
	if p.cfg.radius > 0 {
		return p.cfg.radius
	}
	return p.theme.Radii().S
}

// Layout measures the child and sizes the container to it. The constraints are
// passed through, so a bounded width lets an [primitives.Expanded] child fill
// the row (the sidebar chat-row case).
func (p *PressableWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := widget.LayoutChild(p.child, ctx, c)
	if setter, ok := p.child.(interface{ SetBounds(geometry.Rect) }); ok {
		setter.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	}
	return c.Constrain(size)
}

// Draw paints the interaction fill, the child, and the focus ring.
func (p *PressableWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !p.IsVisible() {
		return
	}
	b := p.Bounds()
	fill := p.fillColor()
	if p.bg.resolve(ctx, fill) {
		p.schedule(ctx)
		p.SetNeedsRedraw(true)
	}

	if p.cfg.overlay {
		p.drawChild(ctx, canvas)
		p.drawFill(canvas, b)
	} else {
		p.drawFill(canvas, b)
		p.drawChild(ctx, canvas)
	}

	if p.cfg.indicator && p.cfg.selected && !p.cfg.disabled {
		h := b.Height() * 0.5
		bar := geometry.NewRect(b.Min.X, b.Min.Y+(b.Height()-h)/2, IndicatorWidth, h)
		canvas.DrawRoundRect(bar, p.cs.Accent, IndicatorWidth/2)
	}
	if p.IsFocused() && !p.cfg.disabled {
		drawPressableFocusRing(canvas, b, p.radius(), p.cs.Accent.WithAlpha(tasteful.OpacityFocusRing))
	}
}

func (p *PressableWidget) drawChild(ctx widget.Context, canvas widget.Canvas) {
	b := p.Bounds()
	canvas.PushTransform(b.Min)
	widget.StampScreenOrigin(p.child, canvas)
	widget.DrawChild(p.child, ctx, canvas)
	canvas.PopTransform()
}

func (p *PressableWidget) drawFill(canvas widget.Canvas, b geometry.Rect) {
	if p.bg.current().IsTransparent() {
		return
	}
	canvas.DrawRoundRect(b, p.bg.current(), p.radius())
}

// fillColor resolves the background for the current interaction state.
func (p *PressableWidget) fillColor() widget.Color {
	switch {
	case p.cfg.disabled:
		return widget.Color{}
	case p.cfg.selected && p.cfg.indicator:
		return SelectionTint(p.cs)
	case p.cfg.selected:
		return p.cs.RowSelected
	case p.pressed:
		return p.cs.Accent.WithAlpha(tasteful.OpacityPressed)
	case p.hover:
		return p.cs.Accent.WithAlpha(tasteful.OpacityHover)
	}
	return widget.Color{}
}

// Event handles pointer and keyboard activation, mirroring the core button
// (an activation fires on release of Enter, Space or a left click).
func (p *PressableWidget) Event(ctx widget.Context, e event.Event) bool {
	if !p.IsVisible() || !p.IsEnabled() || p.cfg.disabled {
		return false
	}
	switch ev := e.(type) {
	case *event.MouseEvent:
		return p.handleMouse(ctx, ev)
	case *event.KeyEvent:
		if p.IsFocused() && (ev.Key == event.KeyEnter || ev.Key == event.KeySpace) {
			return p.handleActivationKey(ctx, ev)
		}
	}
	return false
}

func (p *PressableWidget) handleMouse(ctx widget.Context, e *event.MouseEvent) bool {
	if p.childTakesMouse(ctx, e) {
		return true
	}
	switch e.MouseType {
	case event.MouseEnter:
		if !p.hover {
			p.hover = true
			p.MarkRedrawLocal()
			ctx.InvalidateRect(p.Bounds())
		}
		ctx.SetCursor(widget.CursorPointer)
		return true
	case event.MouseLeave:
		if p.hover || p.pressed {
			p.hover = false
			p.pressed = false
			p.MarkRedrawLocal()
			ctx.InvalidateRect(p.Bounds())
		}
		ctx.SetCursor(widget.CursorDefault)
		return true
	case event.MousePress:
		if e.Button != event.ButtonLeft || !p.Bounds().Contains(e.Position) {
			return false
		}
		p.pressed = true
		p.MarkRedrawLocal()
		// A pointer press must not move keyboard focus: focus arrives only via
		// Tab/programmatic focus (macOS-style), so clicking a row does not steal
		// focus from the composer and does not show a keyboard focus ring.
		ctx.InvalidateRect(p.Bounds())
		return true
	case event.MouseRelease:
		if e.Button != event.ButtonLeft {
			return false
		}
		wasPressed := p.pressed
		p.pressed = false
		p.MarkRedrawLocal()
		ctx.InvalidateRect(p.Bounds())
		if wasPressed && p.Bounds().Contains(e.Position) {
			p.activate()
		}
		return true
	}
	return false
}

// TrailingShown reports whether a [ListRow]'s trailing widget is currently
// shown (see [ListRowTrailingOnHover]). It is true for any other pressable.
func (p *PressableWidget) TrailingShown() bool {
	if b, ok := p.child.(*listRowBody); ok {
		return b.cfg.trailing != nil && b.trailingShown()
	}
	return true
}

// childTakesMouse offers a press or release to the child first, in the
// child's coordinates, so an interactive widget inside the pressable (a row's
// "…" menu button) gets its own click. When the child takes the release, the
// pressable drops its pressed state without activating.
func (p *PressableWidget) childTakesMouse(ctx widget.Context, e *event.MouseEvent) bool {
	if p.child == nil || (e.MouseType != event.MousePress && e.MouseType != event.MouseRelease) {
		return false
	}
	if e.MouseType == event.MouseRelease && p.pressed {
		// The row owns a press that started on it; the child must not steal
		// the release.
		return false
	}
	local := *e
	local.Position = e.Position.Sub(p.Bounds().Min)
	if !p.child.Event(ctx, &local) {
		return false
	}
	p.MarkRedrawLocal()
	ctx.InvalidateRect(p.Bounds())
	return true
}

// handleActivationKey mirrors the core button: a key press runs the pressed
// state and the key release fires the activation.
func (p *PressableWidget) handleActivationKey(ctx widget.Context, e *event.KeyEvent) bool {
	switch e.KeyType {
	case event.KeyPress:
		if !p.pressed {
			p.pressed = true
			p.MarkRedrawLocal()
			ctx.InvalidateRect(p.Bounds())
		}
		return true
	case event.KeyRelease:
		wasPressed := p.pressed
		p.pressed = false
		p.MarkRedrawLocal()
		ctx.InvalidateRect(p.Bounds())
		if wasPressed {
			p.activate()
		}
		return true
	}
	return false
}

// activate fires the click callback.
func (p *PressableWidget) activate() {
	if p.cfg.onClick != nil {
		p.cfg.onClick()
	}
}

// schedule keeps frames coming while the fill is fading.
func (p *PressableWidget) schedule(ctx widget.Context) {
	if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		ctx.InvalidateRect(p.Bounds())
	}
}

// IsFocusable implements [widget.Focusable].
func (p *PressableWidget) IsFocusable() bool {
	return p.IsVisible() && p.IsEnabled() && !p.cfg.disabled
}

// AccessibilityRole reports the configured role.
func (p *PressableWidget) AccessibilityRole() a11y.Role { return p.cfg.role }

// AccessibilityLabel returns the explicit label, then the child's label, then
// an empty string (assistive tech may fall back to content).
func (p *PressableWidget) AccessibilityLabel() string {
	if p.cfg.label != "" {
		return p.cfg.label
	}
	if acc, ok := p.child.(a11y.Accessible); ok {
		return acc.AccessibilityLabel()
	}
	return ""
}

// AccessibilityHint describes the interaction.
func (p *PressableWidget) AccessibilityHint() string { return "Activates" }

// AccessibilityValue is empty.
func (p *PressableWidget) AccessibilityValue() string { return "" }

// AccessibilityState reports selection and disabled state.
func (p *PressableWidget) AccessibilityState() a11y.State {
	return a11y.State{Selected: p.cfg.selected, Disabled: p.cfg.disabled, Hidden: !p.IsVisible()}
}

// AccessibilityActions reports the click action when interactive.
func (p *PressableWidget) AccessibilityActions() []a11y.Action {
	if p.cfg.onClick == nil {
		return nil
	}
	return []a11y.Action{a11y.ActionClick}
}

// drawPressableFocusRing draws the shared keyboard focus ring around bounds,
// mirroring the root package's drawFocusIndicator.
func drawPressableFocusRing(canvas widget.Canvas, bounds geometry.Rect, radius float32, color widget.Color) {
	ring := bounds.Expand(tasteful.FocusRingOffset)
	canvas.StrokeRoundRect(ring, color, radius+tasteful.FocusRingOffset, tasteful.FocusRingWidth)
}

// IndicatorWidth is the width of the leading accent bar drawn by
// [PressableIndicator] and [ListRowIndicator].
const IndicatorWidth float32 = 3

// SelectionTint is the quiet accent-tinted background of an indicator-style
// selection: the accent blended into the page background, so it stays legible
// under accent-coloured text in light and dark schemes.
func SelectionTint(cs tasteful.ColorScheme) widget.Color {
	return cs.Background.Lerp(cs.Accent, 0.18)
}
