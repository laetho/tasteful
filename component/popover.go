package component

import (
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/gesture"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// Popover creates a popover styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful PopoverPainter is installed as the default; a PainterOpt in
// opts overrides it.
func Popover(theme *tasteful.Theme, opts ...popover.Option) *PopoverWidget {
	painter := tasteful.PopoverPainter{Theme: theme}
	opts = append([]popover.Option{popover.PainterOpt(painter)}, opts...)
	w := &PopoverWidget{Popover: popover.NewPopover(opts...)}
	if children := w.Children(); len(children) != 0 {
		w.trigger = children[0]
		if child, ok := w.trigger.(interface{ SetParent(widget.Widget) }); ok {
			child.SetParent(w)
		}
	}
	return w
}

// PopoverWidget positions the core popover's trigger in its parent's
// coordinates and records its window position for Show and Toggle.
type PopoverWidget struct {
	*popover.Popover
	trigger widget.Widget
}

func (w *PopoverWidget) SetBounds(b geometry.Rect) {
	w.Popover.SetBounds(b)
	if child, ok := w.trigger.(interface{ SetBounds(geometry.Rect) }); ok {
		child.SetBounds(b)
	}
}

func (w *PopoverWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if canvas != nil && w.trigger != nil {
		widget.StampScreenOrigin(w.trigger, canvas)
		widget.DrawChild(w.trigger, ctx, canvas)
	}
}

// Tooltip creates a tooltip styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful PopoverPainter is installed as the default; a PainterOpt in
// opts overrides it.
//
// The returned [TooltipWidget] owns laying out and positioning the trigger
// (and forwarding a11y and events to it) so the trigger renders in any
// container. See [TooltipWidget] for why this wrapper exists.
func Tooltip(theme *tasteful.Theme, opts ...popover.Option) *TooltipWidget {
	painter := tasteful.PopoverPainter{Theme: theme}
	opts = append([]popover.Option{popover.PainterOpt(painter)}, opts...)
	// The core tooltip anchors to Bounds, not ScreenBounds. Keep the real
	// trigger in local coordinates and use the triggerless tooltip's own
	// bounds as its window-space anchor instead.
	children := popover.NewTooltip(opts...).Children()
	w := &TooltipWidget{tip: popover.NewTooltip(append(opts, popover.TriggerWidget(nil))...)}
	w.SetVisible(true)
	w.SetEnabled(true)
	// A tooltip without a trigger has nothing to anchor; leave it inert.
	if len(children) > 0 {
		w.trigger = children[0]
		if child, ok := w.trigger.(interface{ SetParent(widget.Widget) }); ok {
			child.SetParent(w)
		}
	}
	return w
}

// TooltipWidget positions the trigger and lets the core tooltip manage hover
// timing and the overlay without changing the trigger's local hit rectangle.
type TooltipWidget struct {
	widget.WidgetBase
	// tip is the core popover.Tooltip; it owns the hover/overlay state.
	tip *popover.Tooltip
	// trigger is the TooltipWidget's visual child, positioned to fill it.
	trigger widget.Widget
	pending bool
}

// Layout measures the visual child.
func (t *TooltipWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	if t.trigger == nil {
		return c.Constrain(geometry.Sz(0, 0))
	}
	return widget.LayoutChild(t.trigger, ctx, c)
}

// TickAnimation checks the core's hover delay even when the window reuses
// its layout. Stop requesting frames as soon as the label opens or we leave.
func (t *TooltipWidget) TickAnimation(ctx widget.Context) {
	if !t.pending {
		return
	}
	anchor := t.Bounds()
	if t.IsScreenOriginValid() {
		anchor = t.ScreenBounds()
	}
	t.tip.SetBounds(anchor)
	t.tip.Layout(ctx, geometry.Tight(anchor.Size()))
	if t.tip.IsOpen() {
		// A delayed overlay opens during Frame, not during input dispatch.
		// Wake the desktop compositor even if the trigger scene is clean.
		t.pending = false
		ctx.InvalidateRect(anchor)
	} else if ctx.OverlayManager() == nil {
		t.pending = false
	} else if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		ctx.InvalidateRect(anchor)
	}
}

// SetBounds keeps the trigger aligned with the wrapper.
func (t *TooltipWidget) SetBounds(b geometry.Rect) {
	t.WidgetBase.SetBounds(b)
	if setter, ok := t.trigger.(interface{ SetBounds(geometry.Rect) }); ok {
		setter.SetBounds(b)
	}
}

// Draw renders the local trigger. The window draws the floating label.
func (t *TooltipWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if canvas == nil || t.trigger == nil {
		return
	}
	widget.StampScreenOrigin(t.trigger, canvas)
	widget.DrawChild(t.trigger, ctx, canvas)
}

// Event lets the tooltip observe hover even when the trigger consumes it.
func (t *TooltipWidget) Event(ctx widget.Context, e event.Event) bool {
	if t.trigger == nil {
		return false
	}
	wasOpen := t.tip.IsOpen()
	t.tip.ClearRedraw()
	handled := t.tip.Event(ctx, e)
	if wasOpen && !t.tip.IsOpen() {
		ctx.InvalidateRect(t.ScreenBounds())
	}
	if mouse, ok := e.(*event.MouseEvent); ok {
		switch mouse.MouseType {
		case event.MouseEnter:
			t.pending = t.tip.NeedsRedraw()
			t.TickAnimation(ctx)
		case event.MouseLeave:
			t.pending = false
		}
	}
	return t.trigger.Event(ctx, e) || handled
}

// Children exposes the trigger for focus and accessibility.
func (t *TooltipWidget) Children() []widget.Widget {
	if t.trigger == nil {
		return nil
	}
	return []widget.Widget{t.trigger}
}

// PointerChildren keeps enter/leave on the wrapper, which forwards them to
// the trigger. The window otherwise sends them only to the deepest child.
func (t *TooltipWidget) PointerChildren() []widget.Widget { return nil }

// Mount binds the tooltip's optional visibility signal.
func (t *TooltipWidget) Mount(ctx widget.Context) {
	t.tip.Mount(ctx)
}

// Unmount releases the detached tooltip's signal bindings.
func (t *TooltipWidget) Unmount() {
	t.pending = false
	t.tip.Unmount()
	t.tip.CleanupBindings()
}

// GestureHitTest preserves the trigger's recognizers at the same origin.
func (t *TooltipWidget) GestureHitTest(p geometry.Point) []gesture.Recognizer {
	if target, ok := t.trigger.(gesture.GestureAware); ok {
		return target.GestureHitTest(p)
	}
	return nil
}
