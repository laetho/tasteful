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

// Panes layout constants.
const (
	// panesDivider is the default divider (drag handle) thickness.
	panesDivider float32 = 6
	// panesGrabTolerance is extra hit area added either side of a divider so it
	// is easier to grab than the 1px hairline suggests. It only widens the hit
	// rect, never the drawn strip.
	panesGrabTolerance float32 = 3
	// panesKeyStep is the size delta per arrow key on the focused divider;
	// holding Shift multiplies it by [panesKeyStepShift].
	panesKeyStep      float32 = 16
	panesKeyStepShift float32 = 64
)

// paneOpt is the resolved configuration for one pane of a [Panes] split.
type paneOpt struct {
	w widget.Widget
	// size is the pane's pixel-size signal. nil marks the pane as flexible (it
	// fills the remaining space). Exactly one pane must be flexible.
	size      state.Signal[float32]
	min       float32
	max       float32 // 0 = unbounded
	collapsed state.Signal[bool]
	key       string // motion key for this pane's collapse/size animation
}

// panesConfig holds the resolved options for a [Panes].
type panesConfig struct {
	vertical bool
	divider  float32
	motion   *MotionState
	panes    []paneOpt
}

// PanesOption configures a [Panes] split.
type PanesOption func(*panesConfig)

// PanesVertical stacks the panes top to bottom instead of left to right.
func PanesVertical() PanesOption {
	return func(c *panesConfig) { c.vertical = true }
}

// PanesDividerWidth sets the divider thickness (default 6).
func PanesDividerWidth(px float32) PanesOption {
	return func(c *panesConfig) { c.divider = px }
}

// PanesMotion gives the split an app-owned [MotionState] that outlives widget
// rebuilds, so a collapse/expand (via a pane's size or collapse signal)
// continues its animation instead of starting settled. Each sized pane keys its
// entry by the [PaneKey]; pass distinct keys per pane so two panes do not share
// an entry. Pass the same state to the [SideNavMotion] and [SectionListMotion]
// options so all of the app's transitions share one state.
func PanesMotion(state *MotionState) PanesOption {
	return func(c *panesConfig) { c.motion = state }
}

// PaneOpt configures a single pane added via [Pane].
type PaneOpt func(*paneOpt)

// PaneSize binds the pane's width (height when vertical), in logical pixels, to
// sig. The pane keeps this size when the window is resized, and a divider drag
// writes the new size back. Keep the signal outside the widget tree so the size
// survives rebuilding the tree. A pane with no size is the flexible pane.
func PaneSize(sig state.Signal[float32]) PaneOpt {
	return func(p *paneOpt) { p.size = sig }
}

// PaneMin sets the pane's minimum size (width or height) in logical px. For the
// flexible pane it is the least space the flexible pane keeps; sized panes are
// shrunk toward their own minimums before the flexible pane falls below it.
func PaneMin(px float32) PaneOpt {
	return func(p *paneOpt) { p.min = px }
}

// PaneMax sets the pane's maximum size, in logical px (0 = unlimited). A size
// larger than max (from a persisted value, an explicit resize, or a drag) is
// clamped to max on display, and a drag or the arrow keys cannot grow the pane
// past it. A collapsed sized pane is unaffected (the collapse signal takes it
// to zero under its own minimum).
func PaneMax(px float32) PaneOpt {
	return func(p *paneOpt) { p.max = px }
}

// PaneCollapsed drives the pane's collapsed state from an external signal. When
// sig is true the sized pane takes 0 width (the divider collapses with it) and
// its minimum size is not applied.
func PaneCollapsed(sig state.Signal[bool]) PaneOpt {
	return func(p *paneOpt) { p.collapsed = sig }
}

// PaneKey sets the pane's motion key for the collapse/size animation when
// [PanesMotion] is used. It defaults to "" (no shared motion entry). Give each
// sized pane a distinct key (for example "rail" and "panel").
func PaneKey(key string) PaneOpt {
	return func(p *paneOpt) { p.key = key }
}

// Pane adds a pane built from widget w (which must not be nil) with the given
// options. A pane without [PaneSize] is the flexible pane; there must be exactly
// one flexible pane.
func Pane(w widget.Widget, opts ...PaneOpt) PanesOption {
	return func(c *panesConfig) {
		p := paneOpt{w: w}
		for _, opt := range opts {
			opt(&p)
		}
		c.panes = append(c.panes, p)
	}
}

// Panes divides its space between N panes separated by N-1 draggable dividers.
// Exactly one pane is flexible (it fills the remaining space); every other pane
// is pixel-sized, bound to its own [state.Signal[float32]]. This is the safe
// app-shell split: unlike a ratio-based [SplitView], it does not implement
// gogpu's GestureAware interface, so it never joins the pointer gesture arena
// and a drag anywhere inside the split cannot be captured by a wrong recognizer.
//
// Constraint solving happens in one place: sized panes are clamped to their own
// ranges, and when the space cannot satisfy everything the sized panes are
// shrunk toward their minimums before the flexible pane falls below its own
// minimum. A persisted oversize value is clamped on display; a drag or the
// arrow keys never write a value that does not fit.
//
//	component.Panes(theme,
//		component.Pane(sidebar,
//			component.PaneSize(sidebarWidth), // state.Signal[float32], e.g. 254
//			component.PaneMin(220),
//			component.PaneMax(600),
//			component.PaneKey("rail"),
//		),
//		component.Pane(content, component.PaneMin(360)), // flexible
//	)
func Panes(theme *tasteful.Theme, opts ...PanesOption) *PanesWidget {
	cfg := panesConfig{divider: panesDivider}
	for _, opt := range opts {
		opt(&cfg)
	}
	p := &PanesWidget{
		theme:   theme,
		cfg:     cfg,
		painter: tasteful.SplitViewPainter{Theme: theme},
		hovered: -1,
	}
	p.SetVisible(true)
	p.SetEnabled(true)
	for _, spec := range cfg.panes {
		p.panes = append(p.panes, paneState{opt: spec})
	}
	// ADR-028: parent chain for upward dirty propagation.
	type parentSetter interface{ SetParent(widget.Widget) }
	for _, ps := range p.panes {
		if s, ok := ps.opt.w.(parentSetter); ok {
			s.SetParent(p)
		}
		if p.cfg.motion != nil && ps.opt.size != nil && ps.opt.key != "" {
			p.cfg.motion.Entry(ps.opt.key)
		}
	}
	return p
}

// paneState is one pane's runtime data: its resolved options and its animation
// state (for a sized pane). The animation lives either widget-locally or in a
// [MotionState] ([PanesMotion]), so it survives tree rebuilds.
type paneState struct {
	opt   paneOpt
	local ratioState // animation state when motion == nil
}

// PanesWidget is the [Panes] implementation. It lays out N panes, paints N-1
// dividers with the Tasteful [SplitViewPainter] look, and resizes the pane
// adjacent to a divider with legacy mouse events — never through a gesture
// recognizer, so a drag on one divider cannot move another.
type PanesWidget struct {
	widget.WidgetBase
	theme   *tasteful.Theme
	cfg     panesConfig
	panes   []paneState
	painter tasteful.SplitViewPainter

	// track is the space available to the panes (the axis extent minus all
	// dividers) at the last layout; axisExtent is the full extent along the
	// split axis; paneRects are the laid-out pane rectangles in local coords.
	track      float32
	axisExtent float32
	paneRects  []geometry.Rect

	// hovered is the index of the divider the pointer is over, -1 when none.
	// activeDiv is the divider the arrow keys resize when the widget is
	// keyboard-focused (set on hover, default 0).
	hovered   int
	activeDiv int

	// dragging tracks an in-progress divider drag and which divider is being
	// dragged. noAnimate is set while dragging so the divider tracks the cursor
	// instead of easing.
	dragging  bool
	dragDiv   int
	noAnimate bool
}

// animState returns the animation state for pane i, reading (and marking) the
// entry in the shared motion state when one is configured, else the local one.
func (p *PanesWidget) animState(i int) *ratioState {
	if p.cfg.motion != nil && p.panes[i].opt.key != "" && p.panes[i].opt.size != nil {
		e := p.cfg.motion.Entry(p.panes[i].opt.key)
		e.kind = motionRatio
		return &e.ratio
	}
	return &p.panes[i].local
}

// horizontal reports whether the split runs left to right.
func (p *PanesWidget) horizontal() bool { return !p.cfg.vertical }

// orient returns the splitview orientation for the painter.
func (p *PanesWidget) orient() splitview.Orientation {
	if p.cfg.vertical {
		return splitview.Vertical
	}
	return splitview.Horizontal
}

// flexibleIndex returns the index of the flexible pane, or -1 if none (or more
// than one) was configured.
func (p *PanesWidget) flexibleIndex() int {
	idx := -1
	for i := range p.panes {
		if p.panes[i].opt.size != nil {
			continue
		}
		if idx >= 0 {
			return -1 // more than one flexible pane: treat as none
		}
		idx = i
	}
	return idx
}

// paneCollapsed reports whether pane i is collapsed by its collapse signal.
func (p *PanesWidget) paneCollapsed(i int) bool {
	return p.panes[i].opt.collapsed != nil && p.panes[i].opt.collapsed.Get()
}

// solvedSizes returns, for each pane, the target pixel size along the split
// axis given track (the pane space, excluding dividers). Sized panes are
// clamped to [min, max] (and to 0 when collapsed); the flexible pane receives
// the remainder. When the flexible pane would fall below its own minimum, the
// sized panes are shrunk toward their minimums first, proportionally to their
// headroom. When the space cannot fit the sized panes' minimums at all, the
// flexible pane is clamped to 0 and the sized panes are trimmed to fit.
func (p *PanesWidget) solvedSizes(track float32) []float32 {
	n := len(p.panes)
	sizes := make([]float32, n)
	flexIdx := p.flexibleIndex()
	sumSized := float32(0)
	for i := range p.panes {
		if i == flexIdx {
			continue
		}
		des := p.panes[i].opt.size.Get()
		if p.paneCollapsed(i) {
			des = 0
		} else {
			des = clamp32(des, p.panes[i].opt.min, panesMax(p.panes[i].opt.max))
		}
		sizes[i] = des
		sumSized += des
	}
	if flexIdx < 0 {
		return sizes
	}
	flex := track - sumSized
	flexMin := p.panes[flexIdx].opt.min
	if flex < flexMin && sumSized > 0 {
		deficit := flexMin - flex
		p.shrinkSized(sizes, deficit, float32(flexIdx))
		flex = track - sumSizedPanes(sizes, flexIdx)
	}
	if flex < 0 {
		flex = 0
		p.trimSizedTo(sizes, track, float32(flexIdx))
	}
	sizes[flexIdx] = flex
	return sizes
}

// shrinkSized reduces each sized pane toward its minimum, proportionally to the
// headroom (current - min) it had. If the needed deficit exceeds the total
// headroom, every sized pane ends at its minimum and the flexible pane takes
// the remainder (possibly below its own minimum).
func (p *PanesWidget) shrinkSized(sizes []float32, deficit, flexIdx float32) {
	totalHead := float32(0)
	for i := range sizes {
		if i == int(flexIdx) {
			continue
		}
		h := sizes[i] - p.panes[i].opt.min
		if h < 0 {
			h = 0
		}
		totalHead += h
	}
	if totalHead <= 0 {
		return
	}
	for i := range sizes {
		if i == int(flexIdx) {
			continue
		}
		h := sizes[i] - p.panes[i].opt.min
		if h < 0 {
			h = 0
		}
		red := deficit * h / totalHead
		if red > h {
			red = h
		}
		sizes[i] -= red
	}
}

// trimSizedTo scales the sized panes down so they fit within track when the
// flexible pane got clamped to 0 (the total minimums exceed the space).
func (p *PanesWidget) trimSizedTo(sizes []float32, track, flexIdx float32) {
	sum := sumSizedPanes(sizes, int(flexIdx))
	if sum <= track || sum <= 0 {
		return
	}
	factor := track / sum
	for i := range sizes {
		if i == int(flexIdx) {
			continue
		}
		sizes[i] *= factor
	}
}

// sumSizedPanes returns the sum of sizes of the non-flexible panes.
func sumSizedPanes(sizes []float32, flexIdx int) float32 {
	sum := float32(0)
	for i, s := range sizes {
		if i == flexIdx {
			continue
		}
		sum += s
	}
	return sum
}

// clampWrite clamps a size being written back to a pane's signal (from a drag
// or the arrow keys) so it never writes a value that does not fit: the pane's
// own [min, max] range, and not so large that it crowds the flexible pane below
// its minimum or another sized pane below its own minimum.
func (p *PanesWidget) clampWrite(i int, size float32) float32 {
	opt := p.panes[i].opt
	lo := opt.min
	hi := panesMax(opt.max)
	flexIdx := p.flexibleIndex()
	if flexIdx >= 0 {
		otherMins := float32(0)
		for j := range p.panes {
			if j == i || j == flexIdx {
				continue
			}
			otherMins += p.panes[j].opt.min
		}
		maxForFlex := p.track - otherMins - p.panes[flexIdx].opt.min
		if hi > maxForFlex {
			hi = maxForFlex
		}
	}
	if size < lo {
		size = lo
	}
	if size > hi {
		size = hi
	}
	if size < 0 {
		size = 0
	}
	return size
}

// Layout resolves the pane sizes, advances any collapse/size animation, lays
// out the panes and records each pane's rectangle for divider hit-testing.
func (p *PanesWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := c.Biggest()
	if size.Width >= geometry.Infinity || size.Height >= geometry.Infinity {
		if b := p.Bounds(); !b.IsEmpty() {
			if b.Width() > 0 {
				size.Width = b.Width()
			}
			if b.Height() > 0 {
				size.Height = b.Height()
			}
		}
	}
	n := len(p.panes)
	if n == 0 {
		return size
	}
	axisExtent := size.Width
	cross := size.Height
	if p.cfg.vertical {
		axisExtent = size.Height
		cross = size.Width
	}
	div := p.cfg.divider
	track := axisExtent - float32(n-1)*div
	p.axisExtent = axisExtent
	p.track = track
	if track < 0 {
		track = 0
	}
	target := p.solvedSizes(track)
	flexIdx := p.flexibleIndex()

	// Advance each sized pane's animation; the flexible pane follows the sum.
	displays := make([]float32, n)
	for i := range p.panes {
		displays[i] = target[i]
	}
	for i := range p.panes {
		if i == flexIdx {
			continue
		}
		anim := p.animState(i)
		curCollapsed := p.paneCollapsed(i)
		targetSize := target[i]
		switch {
		case !anim.init:
			anim.display = targetSize
			anim.init = true
			anim.animating = false
		case p.noAnimate || reducedMotion(p.theme):
			anim.display = targetSize
			anim.animating = false
		case curCollapsed != anim.lastCollapsed:
			anim.animating = true
			anim.from, anim.to, anim.t = anim.display, targetSize, 0
		case p.panes[i].opt.size.Get() != anim.lastSize:
			anim.animating = true
			anim.from, anim.to, anim.t = anim.display, targetSize, 0
		}
		if anim.animating {
			anim.animating = p.easePane(anim, ctx)
		} else if anim.display != targetSize {
			anim.display = targetSize
		}
		anim.lastCollapsed = curCollapsed
		anim.lastSize = p.panes[i].opt.size.Get()
		displays[i] = anim.display
	}
	if flexIdx >= 0 {
		flex := track
		for i := range p.panes {
			if i != flexIdx {
				flex -= displays[i]
			}
		}
		if flex < 0 {
			flex = 0
		}
		displays[flexIdx] = flex
	}

	// Place panes along the axis and lay each child out to its exact rect.
	p.paneRects = make([]geometry.Rect, n)
	axis := float32(0)
	for i, sz := range displays {
		if p.cfg.vertical {
			p.paneRects[i] = geometry.NewRect(0, axis, cross, sz)
		} else {
			p.paneRects[i] = geometry.NewRect(axis, 0, sz, cross)
		}
		rect := p.paneRects[i]
		childCon := geometry.Constraints{
			MinWidth:  rect.Width(),
			MaxWidth:  rect.Width(),
			MinHeight: rect.Height(),
			MaxHeight: rect.Height(),
		}
		if p.cfg.vertical {
			childCon = geometry.Constraints{
				MinWidth:  rect.Width(),
				MaxWidth:  rect.Width(),
				MinHeight: rect.Height(),
				MaxHeight: rect.Height(),
			}
		}
		if p.panes[i].opt.w != nil {
			widget.LayoutChild(p.panes[i].opt.w, ctx, childCon)
			if setter, ok := p.panes[i].opt.w.(interface{ SetBounds(geometry.Rect) }); ok {
				setter.SetBounds(rect)
			}
		}
		axis += sz
		if i < n-1 {
			axis += div
		}
	}
	return size
}

// easePane advances a collapse/expand transition by one Medium frame, easing
// the pane size with the theme's standard (ease-in-out) curve toward the target
// set when the transition began. It reports whether the transition is still
// running. Window-resize and drag changes snap instead (target == display is
// handled by the caller).
func (p *PanesWidget) easePane(anim *ratioState, ctx widget.Context) bool {
	m := motionOf(p.theme)
	dt := float32(ctx.DeltaTime().Seconds())
	if dt <= 0 {
		dt = 1.0 / 60.0
	}
	anim.t += dt / float32(m.Medium.Seconds())
	if anim.t >= 1 {
		anim.display = anim.to
		return false
	}
	anim.display = anim.from + (anim.to-anim.from)*m.Standard(anim.t)
	p.schedule(ctx)
	p.MarkNeedsLayout()
	return true
}

// schedule asks for another frame while a pane is animating.
func (p *PanesWidget) schedule(ctx widget.Context) {
	if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		ctx.InvalidateRect(p.Bounds())
	}
}

// Draw paints the panes and the dividers in the widget's local space.
func (p *PanesWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !p.IsVisible() {
		return
	}
	bounds := p.Bounds()
	if bounds.IsEmpty() {
		return
	}
	canvas.PushTransform(bounds.Min)
	for i := range p.panes {
		if p.panes[i].opt.w != nil {
			widget.StampScreenOrigin(p.panes[i].opt.w, canvas)
			p.panes[i].opt.w.Draw(ctx, canvas)
		}
	}
	for i := 0; i < len(p.panes)-1; i++ {
		div := p.dividerRect(i)
		if div.IsEmpty() {
			continue
		}
		p.painter.PaintDivider(canvas, splitview.PaintState{
			DividerRect: div,
			Orientation: p.orient(),
			Hovered:     p.hovered == i,
			Dragging:    p.dragging && p.dragDiv == i,
		})
	}
	canvas.PopTransform()
}

// Event forwards input to the panes and resizes the pane adjacent to a divider.
// A left press on a divider starts a drag; a move while dragging resizes the
// pane from the absolute pointer position; a release (or a move without the
// left button) ends it. Clicks on a divider never move keyboard focus (the
// app's design rule), but a divider remains reachable with Tab and resizes with
// the arrow keys once focused.
func (p *PanesWidget) Event(ctx widget.Context, e event.Event) bool {
	if !p.IsVisible() || !p.IsEnabled() {
		return false
	}
	switch ev := e.(type) {
	case *event.MouseEvent:
		return p.handleMouse(ctx, ev)
	case *event.WheelEvent:
		return p.forwardWheel(ctx, ev)
	case *event.KeyEvent:
		if p.IsFocused() {
			return p.handleKey(ctx, ev)
		}
		return p.forwardUnpositioned(ctx, e)
	}
	return p.forwardUnpositioned(ctx, e)
}

// handleMouse processes a mouse event. me.Position is in Panes-local coordinates
// (the parent-translated position minus this widget's bounds min).
func (p *PanesWidget) handleMouse(ctx widget.Context, me *event.MouseEvent) bool {
	local := *me
	local.Position = me.Position.Sub(p.Bounds().Min)
	pos := local.Position

	if p.dragging {
		switch me.MouseType {
		case event.MouseMove:
			if !me.Buttons.IsLeftPressed() {
				p.endDrag(ctx)
				return false
			}
			p.updateDrag(pos)
			p.updateCursor(ctx)
			return true
		case event.MouseRelease:
			if me.Button == event.ButtonLeft {
				p.endDrag(ctx)
				return true
			}
		default:
			return true // consume any other event mid-drag
		}
	}

	switch me.MouseType {
	case event.MousePress:
		if me.Button == event.ButtonLeft {
			if di := p.dividerAt(pos); di >= 0 {
				p.beginDrag(di, ctx)
				return true
			}
		}
	case event.MouseMove:
		p.hoverDivider(pos, ctx)
		// Hover is not consumed; fall through so the pane child under the
		// pointer keeps receiving moves (a nested divider drag relies on this).
	case event.MouseEnter, event.MouseLeave:
		p.hoverDivider(pos, ctx)
		return false
	}

	// Offer the event to the panes. Over a divider no pane hit-tests the press,
	// so it is not consumed and a nested split may still handle it.
	return p.forwardMouseToPane(ctx, &local)
}

// forwardMouseToPane offers a mouse event to each pane in order until one
// consumes it, passing the position in this widget's local space so the child
// applies its own bounds offset (the BoxWidget convention; a child's Event
// translates by its Bounds().Min, so the pane offset is not subtracted here).
// Every pane sees the event, not only the one under the pointer, like the core
// split view: a drag that started inside a pane (a scrollbar, a text selection)
// must still receive its moves and release once the pointer leaves that pane,
// and each child hit-tests its own bounds for presses and hover.
func (p *PanesWidget) forwardMouseToPane(ctx widget.Context, me *event.MouseEvent) bool {
	for i := range p.panes {
		l := *me
		if p.panes[i].opt.w.Event(ctx, &l) {
			return true
		}
	}
	return false
}

// forwardWheel dispatches a wheel event to the pane under the pointer, passing
// the position in this widget's local space so the child applies its own bounds
// offset (see [forwardMouseToPane]).
func (p *PanesWidget) forwardWheel(ctx widget.Context, we *event.WheelEvent) bool {
	local := *we
	local.Position = we.Position.Sub(p.Bounds().Min)
	pos := local.Position
	for i := range p.paneRects {
		if p.paneRects[i].Contains(pos) {
			l := *we
			l.Position = pos
			return p.panes[i].opt.w.Event(ctx, &l)
		}
	}
	return false
}

// forwardUnpositioned broadcasts a non-positional event (keyboard, focus) to
// the panes in order.
func (p *PanesWidget) forwardUnpositioned(ctx widget.Context, e event.Event) bool {
	for i := range p.panes {
		if p.panes[i].opt.w.Event(ctx, e) {
			return true
		}
	}
	return false
}

// dividerAt returns the index of the divider whose hit rect (with grab
// tolerance) contains pos, or -1.
func (p *PanesWidget) dividerAt(pos geometry.Point) int {
	for i := 0; i < len(p.panes)-1; i++ {
		if p.dividerHitRect(i).Contains(pos) {
			return i
		}
	}
	return -1
}

// dividerHitRect returns the grab region for divider i: the divider strip
// widened by [panesGrabTolerance] either side along the split axis.
func (p *PanesWidget) dividerHitRect(i int) geometry.Rect {
	d := p.dividerRect(i)
	if d.IsEmpty() {
		return d
	}
	if p.cfg.vertical {
		return geometry.FromPointSize(
			geometry.Pt(d.Min.X, d.Min.Y-panesGrabTolerance),
			geometry.Sz(d.Width(), d.Height()+2*panesGrabTolerance),
		)
	}
	return geometry.FromPointSize(
		geometry.Pt(d.Min.X-panesGrabTolerance, d.Min.Y),
		geometry.Sz(d.Width()+2*panesGrabTolerance, d.Height()),
	)
}

// dividerRect returns the drawn divider rectangle for divider i in local
// coordinates, derived from the last layout.
func (p *PanesWidget) dividerRect(i int) geometry.Rect {
	if i < 0 || i >= len(p.panes)-1 {
		return geometry.Rect{}
	}
	if len(p.paneRects) != len(p.panes) {
		return geometry.Rect{}
	}
	a, b := p.paneRects[i], p.paneRects[i+1]
	if p.cfg.vertical {
		return geometry.FromMinMax(geometry.Pt(a.Min.X, a.Max.Y), geometry.Pt(a.Max.X, b.Min.Y))
	}
	return geometry.FromMinMax(geometry.Pt(a.Max.X, a.Min.Y), geometry.Pt(b.Min.X, a.Max.Y))
}

// beginDrag starts a drag on divider di, snaps display (no easing) and shows
// the resize cursor. It does not move keyboard focus.
func (p *PanesWidget) beginDrag(di int, ctx widget.Context) {
	p.dragging = true
	p.dragDiv = di
	p.noAnimate = true
	p.activeDiv = di
	p.updateCursor(ctx)
	p.SetNeedsRedraw(true)
	ctx.InvalidateRect(p.Bounds())
}

// endDrag clears an in-progress drag and restores the default cursor.
func (p *PanesWidget) endDrag(ctx widget.Context) {
	p.dragging = false
	p.noAnimate = false
	p.hovered = -1
	ctx.SetCursor(widget.CursorDefault)
	p.SetNeedsRedraw(true)
	ctx.InvalidateRect(p.Bounds())
}

// updateDrag resizes the pane adjacent to the dragged divider from the absolute
// pointer position. For a sized pane to the left/top of the divider the new size
// is pos - divider/2 (minus the pane's fixed start); for a sized pane to the
// right/bottom it is the pane's fixed end minus pos - divider/2. The value is
// clamped so it always fits and is written to the pane's size signal.
func (p *PanesWidget) updateDrag(pos geometry.Point) {
	axis := pos.X
	if p.cfg.vertical {
		axis = pos.Y
	}
	div := p.cfg.divider
	i := p.dragDiv
	resizeIdx, sizedFirst := p.resizablePane(i)
	if resizeIdx < 0 {
		return
	}
	var newSize float32
	if sizedFirst {
		start := p.paneRects[resizeIdx].Min.X
		if p.cfg.vertical {
			start = p.paneRects[resizeIdx].Min.Y
		}
		newSize = (axis - div/2) - start
	} else {
		end := p.paneRects[resizeIdx].Max.X
		if p.cfg.vertical {
			end = p.paneRects[resizeIdx].Max.Y
		}
		newSize = end - (axis + div/2)
	}
	newSize = p.clampWrite(resizeIdx, newSize)
	p.panes[resizeIdx].opt.size.Set(newSize)
}

// resizablePane returns the pane index a divider drag resizes and whether it is
// the pane to the left/top of the divider (sizedFirst). When the divider has a
// sized pane on one side and the flexible pane on the other, the sized pane is
// resized. For two adjacent sized panes the left/top pane wins (documented
// behaviour); the flexible pane absorbs the change.
func (p *PanesWidget) resizablePane(i int) (int, bool) {
	if p.panes[i].opt.size != nil {
		return i, true
	}
	if p.panes[i+1].opt.size != nil {
		return i + 1, false
	}
	return -1, false
}

// hoverDivider updates the hovered divider and the resize cursor. It sets the
// active divider for keyboard resizing.
func (p *PanesWidget) hoverDivider(pos geometry.Point, ctx widget.Context) {
	was := p.hovered
	p.hovered = p.dividerAt(pos)
	if p.hovered >= 0 {
		p.activeDiv = p.hovered
	}
	if p.hovered != was {
		p.updateCursor(ctx)
		p.SetNeedsRedraw(true)
		ctx.InvalidateRect(p.Bounds())
	}
}

// updateCursor sets the resize cursor when hovering or dragging a divider.
func (p *PanesWidget) updateCursor(ctx widget.Context) {
	if p.dragging || p.hovered >= 0 {
		if p.cfg.vertical {
			ctx.SetCursor(widget.CursorResizeNS)
		} else {
			ctx.SetCursor(widget.CursorResizeEW)
		}
	} else {
		ctx.SetCursor(widget.CursorDefault)
	}
}

// handleKey resizes the pane adjacent to the active divider by [panesKeyStep]
// per arrow key (Shift: [panesKeyStepShift]), clamped to the pane's range.
func (p *PanesWidget) handleKey(ctx widget.Context, e *event.KeyEvent) bool {
	if e.KeyType != event.KeyPress && e.KeyType != event.KeyRepeat {
		return false
	}
	step := panesKeyStep
	if e.IsShift() {
		step = panesKeyStepShift
	}
	div := p.activeDiv
	if div < 0 || div >= len(p.panes)-1 {
		return false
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
	resizeIdx, sizedFirst := p.resizablePane(div)
	if resizeIdx < 0 {
		return false
	}
	cur := p.panes[resizeIdx].opt.size.Get()
	if sizedFirst {
		p.panes[resizeIdx].opt.size.Set(p.clampWrite(resizeIdx, cur+delta))
	} else {
		p.panes[resizeIdx].opt.size.Set(p.clampWrite(resizeIdx, cur-delta))
	}
	return true
}

// Children returns the pane widgets so the gesture arena and focus traversal can
// reach them. [Panes] itself is deliberately not GestureAware.
func (p *PanesWidget) Children() []widget.Widget {
	var out []widget.Widget
	for i := range p.panes {
		if p.panes[i].opt.w != nil {
			out = append(out, p.panes[i].opt.w)
		}
	}
	return out
}

// IsFocusable implements [widget.Focusable]; the active divider is reachable by
// Tab so arrow keys can resize it. A mouse press on a divider does not move
// focus to it.
func (p *PanesWidget) IsFocusable() bool { return p.IsVisible() && p.IsEnabled() }

// DividerCount returns the number of dividers (N-1 for N panes).
func (p *PanesWidget) DividerCount() int {
	if len(p.panes) == 0 {
		return 0
	}
	return len(p.panes) - 1
}

// DividerRect returns the rectangle of divider i in local coordinates, for
// diagnostics and tests.
func (p *PanesWidget) DividerRect(i int) geometry.Rect { return p.dividerRect(i) }

// PaneBounds returns the laid-out bounds of pane i in local coordinates.
func (p *PanesWidget) PaneBounds(i int) geometry.Rect {
	if i < 0 || i >= len(p.paneRects) {
		return geometry.Rect{}
	}
	return p.paneRects[i]
}

// Ratio returns the pixel size of the sized pane i (0 for the flexible pane).
// It is a compatibility accessor for callers that used to read a core split
// ratio; PanelSplit's pane is index 0 or 1 depending on which is sized.
func (p *PanesWidget) PaneSize(i int) float32 {
	if i < 0 || i >= len(p.panes) {
		return 0
	}
	if p.panes[i].opt.size == nil {
		return 0
	}
	return p.panes[i].opt.size.Get()
}

// AccessibilityRole reports a slider-like role for the active divider.
func (p *PanesWidget) AccessibilityRole() a11y.Role { return a11y.RoleSlider }

// AccessibilityLabel describes the active divider.
func (p *PanesWidget) AccessibilityLabel() string {
	return fmt.Sprintf("Pane divider %d", p.activeDiv)
}

// AccessibilityHint describes the interaction.
func (p *PanesWidget) AccessibilityHint() string { return "Use arrow keys to resize" }

// AccessibilityValue returns the current size in pixels of the resized pane.
func (p *PanesWidget) AccessibilityValue() string {
	idx, _ := p.resizablePane(p.activeDiv)
	if idx < 0 {
		return "0"
	}
	return fmt.Sprintf("%.0f", p.panes[idx].opt.size.Get())
}

// AccessibilityState exposes the size range of the resized pane.
func (p *PanesWidget) AccessibilityState() a11y.State {
	idx, _ := p.resizablePane(p.activeDiv)
	if idx < 0 {
		return a11y.State{}
	}
	return a11y.State{
		ValueMin: a11y.Float64Ptr(float64(p.panes[idx].opt.min)),
		ValueMax: a11y.Float64Ptr(float64(p.track)),
		ValueNow: a11y.Float64Ptr(float64(p.panes[idx].opt.size.Get())),
	}
}

// AccessibilityActions lists the resize actions.
func (p *PanesWidget) AccessibilityActions() []a11y.Action {
	return []a11y.Action{a11y.ActionIncrement, a11y.ActionDecrement}
}

var _ a11y.Accessible = (*PanesWidget)(nil)
var _ widget.Focusable = (*PanesWidget)(nil)
var _ widget.Widget = (*PanesWidget)(nil)

// Mount binds the sized-pane size and collapse signals to relayout from
// outside, so a persisted width or a collapse toggle rebuilds the split.
func (p *PanesWidget) Mount(ctx widget.Context) {
	sched := ctx.Scheduler()
	if sched == nil {
		return
	}
	for i := range p.panes {
		if p.panes[i].opt.size != nil {
			p.AddBinding(state.BindToSchedulerLayout(p.panes[i].opt.size, p, sched))
		}
		if p.panes[i].opt.collapsed != nil {
			p.AddBinding(state.BindToSchedulerLayout(p.panes[i].opt.collapsed, p, sched))
		}
	}
}

// Unmount releases the bindings (handled by WidgetBase).
func (p *PanesWidget) Unmount() {}

// clamp32 clamps v into [lo, hi].
func clamp32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// panesMax returns the bound for a pane's max, where 0 means unbounded.
func panesMax(max float32) float32 {
	if max <= 0 {
		return float32(math.MaxFloat32)
	}
	return max
}
