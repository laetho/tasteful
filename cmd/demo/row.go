package main

import (
	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

// equalRow lays out its children in a horizontal row, splitting the available
// width equally (the same as wrapping each child in primitives.Expanded) and
// stretching every child to the row height so the two cards in a showcase row
// share one bottom edge. This replaces the old fixed-height card: cards now
// size to their content, but a short card still lines up with the taller one
// next to it.
//
// It is used in place of primitives.HBox where visual alignment matters, since
// primitives.HBox leaves each child at its natural cross-axis height.
type equalRow struct {
	widget.WidgetBase

	children []widget.Widget
	gap      float32
	placed   []rowChild
}

// rowChild keeps a child next to its laid-out rect so Draw can use the rect
// from the last Layout without touching the child's own bounds.
type rowChild struct {
	w         widget.Widget
	r         geometry.Rect
	hasLayers bool
}

// newEqualRow builds an equal-height row from the given children.
func newEqualRow(gap float32, children ...widget.Widget) *equalRow {
	r := &equalRow{children: children, gap: gap}
	r.SetVisible(true)
	r.SetEnabled(true)
	for _, child := range children {
		if ps, ok := child.(interface{ SetParent(widget.Widget) }); ok {
			ps.SetParent(r)
		}
	}
	return r
}

// Layout measures each child at its share of the width, takes the tallest as
// the row height, then lays every child out tight so its background fills the
// full row height.
func (r *equalRow) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	n := len(r.children)
	if n == 0 {
		return c.Constrain(geometry.Sz(0, 0))
	}

	width := c.MaxWidth
	// Fall back to the windowed content width when the constraints are
	// unbounded (fit-to-content measuring): the row cannot derive a width, so
	// use the same 660px the window gives the content column.
	if width <= 0 || width >= geometry.Infinity {
		width = 660
	}

	totalGap := r.gap * float32(n-1)
	childW := (width - totalGap) / float32(n)
	if childW < 0 {
		childW = 0
	}

	var maxH float32
	for _, child := range r.children {
		size := widget.LayoutChild(child, ctx, geometry.Loose(geometry.Sz(childW, geometry.Infinity)))
		if size.Height > maxH {
			maxH = size.Height
		}
	}

	r.placed = r.placed[:0]
	x := float32(0)
	for _, child := range r.children {
		rr := geometry.NewRect(x, 0, childW, maxH)
		// Lay the child out tight so its own box fills the shared row height.
		_ = widget.LayoutChild(child, ctx, geometry.Tight(geometry.Sz(childW, maxH)))
		if setter, ok := child.(interface{ SetBounds(geometry.Rect) }); ok {
			setter.SetBounds(rr)
		}
		r.placed = append(r.placed, rowChild{w: child, r: rr, hasLayers: hasLayers(child)})
		x += childW + r.gap
	}

	return c.Constrain(geometry.Sz(width, maxH))
}

// Compute this at layout, after virtualized lists have built their cells.
func hasLayers(w widget.Widget) bool {
	if b, ok := w.(interface{ IsRepaintBoundary() bool }); ok && b.IsRepaintBoundary() {
		return true
	}
	for _, child := range w.Children() {
		if hasLayers(child) {
			return true
		}
	}
	return false
}

// The scroll view clips pixels but still visits every row. Skip offscreen
// cards, allowing for borders and focus rings. During desktop recording,
// nested compositor layers still need fresh origins and viewport clips.
func (pc rowChild) draw(ctx widget.Context, canvas widget.Canvas) {
	if card, ok := pc.w.(*primitives.BoxWidget); ok && pc.hasLayers && card.IsRepaintBoundary() && card.IsScreenOriginValid() && !card.IsSceneDirty() {
		origin := canvas.ScreenOriginBase().Add(canvas.TransformOffset()).Add(pc.r.Min)
		if delta := origin.Sub(card.ScreenOrigin()); delta != (geometry.Point{}) {
			shiftHitTargets(card, delta)
		}
	}
	widget.StampScreenOrigin(pc.w, canvas)
	if !pc.r.Translate(canvas.TransformOffset()).Expand(8).Intersects(canvas.ClipBounds()) {
		recorder, ok := canvas.(widget.BoundaryRecorder)
		if !pc.hasLayers || !ok || !recorder.IsBoundaryRecording() {
			return
		}
	}
	widget.DrawChild(pc.w, ctx, canvas)
}

// A cached card skips its Draw pass, including the usual screen-origin
// stamps. Translate only previously drawn descendants, preserving any
// offsets applied by individual controls. Dirty panels stamp during paint.
func shiftHitTargets(parent widget.Widget, delta geometry.Point) {
	for _, child := range parent.Children() {
		if target, ok := child.(interface {
			IsScreenOriginValid() bool
			ScreenOrigin() geometry.Point
			SetScreenOrigin(geometry.Point)
		}); ok && target.IsScreenOriginValid() {
			target.SetScreenOrigin(target.ScreenOrigin().Add(delta))
		}
		shiftHitTargets(child, delta)
	}
}

// Draw paints the children in the row's local space.
func (r *equalRow) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !r.IsVisible() {
		return
	}
	b := r.Bounds()
	canvas.PushTransform(b.Min)
	for _, pc := range r.placed {
		pc.draw(ctx, canvas)
	}
	canvas.PopTransform()
}

// Event forwards input to the child under the pointer, translating the event
// into row-local space.
func (r *equalRow) Event(ctx widget.Context, e event.Event) bool {
	if !r.IsVisible() || !r.IsEnabled() {
		return false
	}

	if me, ok := e.(*event.MouseEvent); ok {
		local := *me
		local.Position = me.Position.Sub(r.Bounds().Min)
		for i := len(r.children) - 1; i >= 0; i-- {
			if bw, ok := r.children[i].(interface{ Bounds() geometry.Rect }); ok {
				if !bw.Bounds().Contains(local.Position) {
					continue
				}
			}
			if r.children[i].Event(ctx, &local) {
				return true
			}
		}
		return false
	}

	for i := len(r.children) - 1; i >= 0; i-- {
		if r.children[i].Event(ctx, e) {
			return true
		}
	}
	return false
}

// Children returns the row's children.
func (r *equalRow) Children() []widget.Widget { return r.children }

// responsiveRow lays its children out in a wrapping grid of equal-width
// columns, choosing the column count from the available width so the row
// reflows instead of clipping: three cards sit side by side when the column
// is wide and stack when it is narrow. Each child keeps its natural height;
// rows are separated by the gap.
type responsiveRow struct {
	widget.WidgetBase

	children []widget.Widget
	gap      float32
	minWidth float32
	placed   []rowChild
}

// newResponsiveRow builds a wrapping equal-width row. minWidth is the smallest
// column width a child can tolerate before the row wraps to fewer columns.
func newResponsiveRow(minWidth, gap float32, children ...widget.Widget) *responsiveRow {
	r := &responsiveRow{children: children, gap: gap, minWidth: minWidth}
	r.SetVisible(true)
	r.SetEnabled(true)
	for _, child := range children {
		if ps, ok := child.(interface{ SetParent(widget.Widget) }); ok {
			ps.SetParent(r)
		}
	}
	return r
}

// Layout measures each child at its share of the width and wraps to a new line
// when the column count drops, so the row reflows to the available width.
func (r *responsiveRow) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	n := len(r.children)
	if n == 0 {
		return c.Constrain(geometry.Sz(0, 0))
	}

	width := c.MaxWidth
	// Fall back to the windowed content width when the constraints are
	// unbounded (fit-to-content measuring), matching equalRow.
	if width <= 0 || width >= geometry.Infinity {
		width = 660
	}

	cols := n
	if r.minWidth > 0 {
		cols = int((width + r.gap) / (r.minWidth + r.gap))
		if cols < 1 {
			cols = 1
		}
		if cols > n {
			cols = n
		}
	}

	totalGap := r.gap * float32(cols-1)
	colW := (width - totalGap) / float32(cols)
	if colW < 0 {
		colW = 0
	}

	r.placed = r.placed[:0]
	var y, rowH, usedW float32
	for i, child := range r.children {
		col := i % cols
		row := i / cols
		if col == 0 && row > 0 {
			y += rowH + r.gap
			rowH = 0
		}
		size := widget.LayoutChild(child, ctx, geometry.Loose(geometry.Sz(colW, geometry.Infinity)))
		x := float32(col) * (colW + r.gap)
		rr := geometry.NewRect(x, y, colW, size.Height)
		// A relayout can move controls within a panel even if its outer
		// dimensions are unchanged. Re-record it rather than translating.
		if panel, ok := child.(*primitives.BoxWidget); ok && panel.IsRepaintBoundary() {
			panel.InvalidateScene()
		}
		if setter, ok := child.(interface{ SetBounds(geometry.Rect) }); ok {
			setter.SetBounds(rr)
		}
		r.placed = append(r.placed, rowChild{w: child, r: rr, hasLayers: hasLayers(child)})
		if size.Height > rowH {
			rowH = size.Height
		}
		if x+colW > usedW {
			usedW = x + colW
		}
	}
	return c.Constrain(geometry.Sz(usedW, y+rowH))
}

// Draw paints the children in the row's local space.
func (r *responsiveRow) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !r.IsVisible() {
		return
	}
	b := r.Bounds()
	canvas.PushTransform(b.Min)
	for _, pc := range r.placed {
		pc.draw(ctx, canvas)
	}
	canvas.PopTransform()
}

// Event forwards input to the child under the pointer, translating the event
// into row-local space.
func (r *responsiveRow) Event(ctx widget.Context, e event.Event) bool {
	if !r.IsVisible() || !r.IsEnabled() {
		return false
	}

	if me, ok := e.(*event.MouseEvent); ok {
		local := *me
		local.Position = me.Position.Sub(r.Bounds().Min)
		for i := len(r.children) - 1; i >= 0; i-- {
			if bw, ok := r.children[i].(interface{ Bounds() geometry.Rect }); ok {
				if !bw.Bounds().Contains(local.Position) {
					continue
				}
			}
			if r.children[i].Event(ctx, &local) {
				return true
			}
		}
		return false
	}

	for i := len(r.children) - 1; i >= 0; i-- {
		if r.children[i].Event(ctx, e) {
			return true
		}
	}
	return false
}

// Children returns the row's children.
func (r *responsiveRow) Children() []widget.Widget { return r.children }

// --- a11y.Accessible ---

// AccessibilityRole reports a generic container.
func (r *responsiveRow) AccessibilityRole() a11y.Role { return a11y.RoleGenericContainer }

// AccessibilityLabel returns an empty string.
func (r *responsiveRow) AccessibilityLabel() string { return "" }

// AccessibilityHint returns an empty string.
func (r *responsiveRow) AccessibilityHint() string { return "" }

// AccessibilityValue returns an empty string.
func (r *responsiveRow) AccessibilityValue() string { return "" }

// AccessibilityState reports visibility and enablement.
func (r *responsiveRow) AccessibilityState() a11y.State {
	return a11y.State{Disabled: !r.IsEnabled(), Hidden: !r.IsVisible()}
}

// AccessibilityActions returns nil.
func (r *responsiveRow) AccessibilityActions() []a11y.Action { return nil }

var _ widget.Widget = (*responsiveRow)(nil)
var _ a11y.Accessible = (*responsiveRow)(nil)

// --- a11y.Accessible ---

// AccessibilityRole reports a generic container.
func (r *equalRow) AccessibilityRole() a11y.Role { return a11y.RoleGenericContainer }

// AccessibilityLabel returns an empty string.
func (r *equalRow) AccessibilityLabel() string { return "" }

// AccessibilityHint returns an empty string.
func (r *equalRow) AccessibilityHint() string { return "" }

// AccessibilityValue returns an empty string.
func (r *equalRow) AccessibilityValue() string { return "" }

// AccessibilityState reports visibility and enablement.
func (r *equalRow) AccessibilityState() a11y.State {
	return a11y.State{Disabled: !r.IsEnabled(), Hidden: !r.IsVisible()}
}

// AccessibilityActions returns nil.
func (r *equalRow) AccessibilityActions() []a11y.Action { return nil }

var _ widget.Widget = (*equalRow)(nil)
var _ a11y.Accessible = (*equalRow)(nil)
