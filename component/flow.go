package component

import (
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// flowConfig holds the resolved options for a [Flow].
type flowConfig struct {
	items  []widget.Widget
	gap    float32
	runGap float32
}

// FlowOption configures a [Flow].
type FlowOption func(*flowConfig)

// FlowItems sets the widgets laid out by the flow, in reading order.
func FlowItems(items ...widget.Widget) FlowOption {
	return func(c *flowConfig) { c.items = items }
}

// FlowGap sets the horizontal gap between items on a line (default
// [tasteful.SpaceS]).
func FlowGap(v float32) FlowOption {
	return func(c *flowConfig) { c.gap = v }
}

// FlowRunGap sets the vertical gap between wrapped lines (default: the item
// gap).
func FlowRunGap(v float32) FlowOption {
	return func(c *flowConfig) { c.runGap = v }
}

// Flow lays its items out left to right at their natural size and wraps onto
// a new line when the next item would overflow the available width. Items on a
// line are centred vertically. Use it for chip rows, filter bars and toolbars
// that must stay reachable in narrow windows instead of being clipped.
//
//	component.Flow(
//		component.FlowItems(a, b, c),
//		component.FlowGap(tasteful.SpaceS),
//	)
func Flow(opts ...FlowOption) widget.Widget {
	cfg := flowConfig{gap: tasteful.SpaceS, runGap: -1}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.runGap < 0 {
		cfg.runGap = cfg.gap
	}
	f := &flowWidget{cfg: cfg}
	f.SetVisible(true)
	f.SetEnabled(true)
	for _, item := range cfg.items {
		f.AddChild(item)
	}
	return f
}

// flowWidget is the [Flow] implementation. Item bounds are local to the flow.
type flowWidget struct {
	widget.WidgetBase
	cfg flowConfig
}

// Layout places the items in lines and returns the wrapped size.
func (f *flowWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	maxW := c.MaxWidth
	loose := geometry.Constraints{MaxWidth: maxW, MaxHeight: geometry.Infinity}

	type placed struct {
		item widget.Widget
		size geometry.Size
		x, y float32
	}
	var line, all []placed
	var x, y, lineH, usedW float32
	endLine := func() {
		for _, p := range line {
			p.y += (lineH - p.size.Height) / 2
			all = append(all, p)
		}
		line = line[:0]
	}
	for _, item := range f.cfg.items {
		size := widget.LayoutChild(item, ctx, loose)
		if x > 0 && x+size.Width > maxW {
			endLine()
			x, y, lineH = 0, y+lineH+f.cfg.runGap, 0
		}
		line = append(line, placed{item: item, size: size, x: x, y: y})
		if x+size.Width > usedW {
			usedW = x + size.Width
		}
		x += size.Width + f.cfg.gap
		if size.Height > lineH {
			lineH = size.Height
		}
	}
	endLine()
	for _, p := range all {
		if setter, ok := p.item.(interface{ SetBounds(geometry.Rect) }); ok {
			setter.SetBounds(geometry.NewRect(p.x, p.y, p.size.Width, p.size.Height))
		}
	}
	return c.Constrain(geometry.Sz(usedW, y+lineH))
}

// Draw paints the items in the flow's local space.
func (f *flowWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !f.IsVisible() {
		return
	}
	canvas.PushTransform(f.Bounds().Min)
	for _, item := range f.cfg.items {
		// The window hit-tests pointer input by screen bounds, which only
		// the container can stamp for children with local bounds.
		widget.StampScreenOrigin(item, canvas)
		widget.DrawChild(item, ctx, canvas)
	}
	canvas.PopTransform()
}

// Event routes pointer events to the item under the pointer and broadcasts
// everything else.
func (f *flowWidget) Event(ctx widget.Context, e event.Event) bool {
	if !f.IsVisible() || !f.IsEnabled() {
		return false
	}
	return dispatchLocal(f.Bounds(), f.cfg.items, ctx, e)
}

// dispatchLocal forwards e to children whose bounds are local to a container
// at bounds: pointer positions are translated and only the child under the
// pointer receives them; other events go to every child until one consumes it.
func dispatchLocal(bounds geometry.Rect, children []widget.Widget, ctx widget.Context, e event.Event) bool {
	var pos *geometry.Point
	local := e
	switch ev := e.(type) {
	case *event.MouseEvent:
		l := *ev
		l.Position = ev.Position.Sub(bounds.Min)
		pos, local = &l.Position, &l
	case *event.WheelEvent:
		l := *ev
		l.Position = ev.Position.Sub(bounds.Min)
		pos, local = &l.Position, &l
	}
	for i := len(children) - 1; i >= 0; i-- {
		child := children[i]
		if pos != nil {
			if b, ok := child.(interface{ Bounds() geometry.Rect }); ok && !b.Bounds().Contains(*pos) {
				continue
			}
		}
		if child.Event(ctx, local) {
			return true
		}
	}
	return false
}
