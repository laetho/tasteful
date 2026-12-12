package component

import (
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// Popover creates a popover styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful PopoverPainter is installed as the default; a PainterOpt in
// opts overrides it.
func Popover(theme *tasteful.Theme, opts ...popover.Option) *popover.Popover {
	painter := tasteful.PopoverPainter{Theme: theme}
	opts = append([]popover.Option{popover.PainterOpt(painter)}, opts...)
	return popover.NewPopover(opts...)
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
	tip := popover.NewTooltip(opts...)

	w := &TooltipWidget{tip: tip}
	w.SetVisible(true)
	w.SetEnabled(true)
	// A tooltip without a trigger has nothing to anchor; leave it inert.
	if ch := tip.Children(); len(ch) > 0 {
		w.trigger = ch[0]
	}
	return w
}

// TooltipWidget is the Tasteful wrapper around the gogpu/ui [popover.Tooltip].
//
// It exists because the core popover.Tooltip lays out and draws its trigger
// but never calls SetBounds on it (see UXPLAN "Upstream candidates"), so a
// Tooltip-wrapped trigger silently renders with a zero/stale bounds rect and
// disappears. TooltipWidget measures the trigger through the core tooltip (so
// hover, overlay anchoring and the visible/hidden state all still work) and
// then, as the widget that is actually positioned by its parent, positions the
// trigger at its own bounds. It forwards children (and therefore accessibility
// and focus) and events to the core tooltip so the hover-triggered overlay
// keeps working.
type TooltipWidget struct {
	widget.WidgetBase
	// tip is the core popover.Tooltip; it owns the hover/overlay state.
	tip *popover.Tooltip
	// trigger is the TooltipWidget's visual child, positioned to fill it.
	trigger widget.Widget
}

// Layout measures the core tooltip, which in turn measures its trigger. The
// core tooltip does not position the trigger, so the trigger is positioned in
// [TooltipWidget.SetBounds], once the parent gives this widget its bounds.
func (t *TooltipWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	if t.tip == nil {
		return c.Constrain(geometry.Sz(0, 0))
	}
	return widget.LayoutChild(t.tip, ctx, c)
}

// SetBounds forwards the widget's bounds to the core tooltip and the trigger,
// giving the trigger the position the core tooltip failed to set. Both the
// tooltip and its trigger run at the trigger's screen position (they share the
// same bounds), which keeps hover hit-testing and overlay anchoring correct.
func (t *TooltipWidget) SetBounds(b geometry.Rect) {
	t.WidgetBase.SetBounds(b)
	t.tip.SetBounds(b)
	if setter, ok := t.trigger.(interface{ SetBounds(geometry.Rect) }); ok {
		setter.SetBounds(b)
	}
}

// Draw renders the core tooltip (which draws the now-correctly-positioned
// trigger); the hover overlay is drawn by the window's overlay stack.
func (t *TooltipWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if canvas == nil || t.tip == nil {
		return
	}
	widget.DrawChild(t.tip, ctx, canvas)
}

// Event forwards to the core tooltip, which delegates to the trigger and
// drives the hover show/hide timing.
func (t *TooltipWidget) Event(ctx widget.Context, e event.Event) bool {
	if t.tip == nil {
		return false
	}
	return t.tip.Event(ctx, e)
}

// Children exposes the core tooltip so the trigger stays in the a11y/focus
// tree and receives pointer events.
func (t *TooltipWidget) Children() []widget.Widget {
	if t.tip == nil {
		return nil
	}
	return []widget.Widget{t.tip}
}
