package component

import (
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// scrollAreaGutter is the width reserved beside the content for the overlay
// scrollbar, which the scroll view draws inside its viewport.
const scrollAreaGutter = tasteful.ScrollbarGutter

// scrollAreaStep is the number of pixels scrolled per arrow key, matching the
// core scroll view's default wheel/arrow step.
const scrollAreaStep float32 = 40

// scrollAreaConfig holds the resolved options for a [ScrollArea].
type scrollAreaConfig struct {
	offset    state.Signal[float32]
	stick     func() bool
	onScroll  func(y float32)
	gutter    bool
	step      float32
	direction scrollview.ScrollDirection
}

// ScrollAreaOption configures a [ScrollArea].
type ScrollAreaOption func(*scrollAreaConfig)

// ScrollAreaOffset binds the vertical scroll offset to sig. Keep the signal
// outside the widget tree (for example on the screen's state) so the offset
// survives rebuilding the tree; the area writes the offset back as it scrolls.
func ScrollAreaOffset(sig state.Signal[float32]) ScrollAreaOption {
	return func(c *scrollAreaConfig) { c.offset = sig }
}

// ScrollAreaStickToEnd pins the view to the end of its content whenever fn
// reports true, on the same frame the content is measured — for transcripts
// and logs that grow while the reader follows them.
func ScrollAreaStickToEnd(fn func() bool) ScrollAreaOption {
	return func(c *scrollAreaConfig) { c.stick = fn }
}

// ScrollAreaOnScroll sets a callback invoked with the new offset when the user
// scrolls. In horizontal mode the callback receives the horizontal offset.
func ScrollAreaOnScroll(fn func(y float32)) ScrollAreaOption {
	return func(c *scrollAreaConfig) { c.onScroll = fn }
}

// ScrollAreaHorizontal scrolls along the X axis instead of Y. [ScrollAreaOffset]
// then holds the horizontal offset, the scrollbar gutter is reserved at the
// bottom, and the focused area scrolls with Left/Right/Home/End. The core scroll
// view handles wheel delta-x (including shift+wheel) horizontally.
func ScrollAreaHorizontal() ScrollAreaOption {
	return func(c *scrollAreaConfig) { c.direction = scrollview.Horizontal }
}

// ScrollAreaGutter reserves (true, the default) or omits the scrollbar gutter
// at the right edge of the content.
func ScrollAreaGutter(v bool) ScrollAreaOption {
	return func(c *scrollAreaConfig) { c.gutter = v }
}

// ScrollAreaScrollStep sets the number of pixels scrolled per arrow key press
// (default [scrollAreaStep], 40). PageUp/PageDown scroll by a viewport height,
// Home and End jump to the start and end.
func ScrollAreaScrollStep(v float32) ScrollAreaOption {
	return func(c *scrollAreaConfig) {
		if v > 0 {
			c.step = v
		}
	}
}

// ScrollArea is a scroll view for app regions: sidebars, pages, side panels
// and transcripts. On top of [ScrollView] it
//
//   - reserves a stable gutter for the scrollbar, so the bar never covers
//     or takes clicks from right-aligned row actions, and content does not
//     shift when the bar appears;
//
//   - keeps the offset in an optional external signal so it survives tree
//     rebuilds ([ScrollAreaOffset]);
//
//   - clamps a stale offset after the content shrinks, instead of drawing
//     blank space past the end;
//
//   - can follow the end of growing content ([ScrollAreaStickToEnd]);
//
//   - scrolls horizontally with [ScrollAreaHorizontal] (offset signal for X,
//     gutter at the bottom, Left/Right/Home/End keys).
//
//     component.ScrollArea(theme, content,
//     component.ScrollAreaOffset(sidebarScroll),
//     )
func ScrollArea(theme *tasteful.Theme, content widget.Widget, opts ...ScrollAreaOption) *ScrollAreaWidget {
	cfg := scrollAreaConfig{gutter: true, step: scrollAreaStep, direction: scrollview.Vertical}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.offset == nil {
		cfg.offset = state.NewSignal[float32](0)
	}
	if cfg.gutter {
		if cfg.direction == scrollview.Horizontal {
			content = primitives.VBox(content).PaddingBottom(scrollAreaGutter).
				CrossAlign(primitives.CrossAxisStretch)
		} else {
			content = primitives.VBox(content).PaddingRight(scrollAreaGutter).
				CrossAlign(primitives.CrossAxisStretch)
		}
	}
	a := &ScrollAreaWidget{cfg: cfg}
	svOpts := []scrollview.Option{scrollview.DirectionOpt(cfg.direction)}
	if cfg.direction == scrollview.Horizontal {
		svOpts = append(svOpts, scrollview.ScrollXSignal(cfg.offset))
		if cfg.onScroll != nil {
			svOpts = append(svOpts, scrollview.OnScroll(func(x, _ float32) { cfg.onScroll(x) }))
		}
	} else {
		svOpts = append(svOpts, scrollview.ScrollYSignal(cfg.offset))
		if cfg.onScroll != nil {
			svOpts = append(svOpts, scrollview.OnScroll(func(_, y float32) { cfg.onScroll(y) }))
		}
	}
	a.scroll = ScrollView(theme, content, svOpts...)
	a.SetVisible(true)
	a.SetEnabled(true)
	a.AddChild(a.scroll)
	return a
}

// ScrollAreaWidget is the [ScrollArea] implementation.
type ScrollAreaWidget struct {
	widget.WidgetBase
	cfg    scrollAreaConfig
	scroll *scrollview.Widget
}

// ScrollView returns the underlying core scroll view.
func (a *ScrollAreaWidget) ScrollView() *scrollview.Widget { return a.scroll }

// MaxOffset returns the largest valid offset for the last measured content,
// along the scrolling axis (X in horizontal mode, Y otherwise).
func (a *ScrollAreaWidget) MaxOffset() float32 {
	var m float32
	if a.cfg.direction == scrollview.Horizontal {
		m = a.scroll.ContentSize().Width - a.scroll.ViewportSize().Width
	} else {
		m = a.scroll.ContentSize().Height - a.scroll.ViewportSize().Height
	}
	if m < 0 {
		return 0
	}
	return m
}

// ScrollToEnd moves the view to the end of the content.
func (a *ScrollAreaWidget) ScrollToEnd() { a.cfg.offset.Set(a.MaxOffset()) }

// Layout measures the scroll view, then applies stick-to-end and clamping
// now that the content and viewport sizes are known.
func (a *ScrollAreaWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := widget.LayoutChild(a.scroll, ctx, c)
	a.scroll.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	maxOffset := a.MaxOffset()
	if a.cfg.stick != nil && a.cfg.stick() {
		if a.cfg.offset.Get() != maxOffset {
			a.cfg.offset.Set(maxOffset)
		}
	} else if a.cfg.offset.Get() > maxOffset {
		a.cfg.offset.Set(maxOffset)
	}
	return size
}

// Draw paints the scroll view clipped to the area.
func (a *ScrollAreaWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !a.IsVisible() {
		return
	}
	bounds := a.Bounds()
	canvas.PushClip(bounds)
	canvas.PushTransform(bounds.Min)
	widget.DrawChild(a.scroll, ctx, canvas)
	canvas.PopTransform()
	canvas.PopClip()
}

// Event forwards input to the scroll view in the area's local space, and
// handles keyboard scrolling when the area itself is focused.
func (a *ScrollAreaWidget) Event(ctx widget.Context, e event.Event) bool {
	if !a.IsVisible() || !a.IsEnabled() {
		return false
	}
	switch ev := e.(type) {
	case *event.MouseEvent:
		l := *ev
		l.Position = ev.Position.Sub(a.Bounds().Min)
		consumed := a.scroll.Event(ctx, &l)
		// Focus the area on a click that no child consumed, so arrow keys scroll
		// it, without stealing focus from a child text field (which consumes the
		// press and keeps focus for itself).
		if !consumed && ev.MouseType == event.MousePress {
			ctx.RequestFocus(a)
		}
		return consumed
	case *event.WheelEvent:
		l := *ev
		l.Position = ev.Position.Sub(a.Bounds().Min)
		return a.scroll.Event(ctx, &l)
	case *event.KeyEvent:
		if a.IsFocused() {
			return a.handleKey(ctx, ev)
		}
		return a.scroll.Event(ctx, e)
	}
	return a.scroll.Event(ctx, e)
}

// IsFocusable implements [widget.Focusable]; the area can hold focus so keyboard
// scrolling works after clicking it.
func (a *ScrollAreaWidget) IsFocusable() bool { return a.IsVisible() && a.IsEnabled() }

// handleKey scrolls the area for arrow, page, Home and End keys, along the
// scrolling axis.
func (a *ScrollAreaWidget) handleKey(ctx widget.Context, e *event.KeyEvent) bool {
	if e.KeyType != event.KeyPress && e.KeyType != event.KeyRepeat {
		return false
	}
	step := a.cfg.step
	if a.cfg.direction == scrollview.Horizontal {
		switch e.Key {
		case event.KeyLeft:
			return a.scrollBy(-step)
		case event.KeyRight:
			return a.scrollBy(step)
		case event.KeyHome:
			return a.seek(0)
		case event.KeyEnd:
			return a.seek(a.MaxOffset())
		}
		return false
	}
	switch e.Key {
	case event.KeyDown:
		return a.scrollBy(step)
	case event.KeyUp:
		return a.scrollBy(-step)
	case event.KeyPageDown:
		return a.scrollBy(a.scroll.ViewportSize().Height)
	case event.KeyPageUp:
		return a.scrollBy(-a.scroll.ViewportSize().Height)
	case event.KeyHome:
		return a.seek(0)
	case event.KeyEnd:
		return a.seek(a.MaxOffset())
	}
	return false
}

// scrollBy moves the offset by delta, clamped to [0, MaxOffset]. It returns
// true when the offset changed.
func (a *ScrollAreaWidget) scrollBy(delta float32) bool {
	return a.seek(a.cfg.offset.Get() + delta)
}

// seek clamps the offset to [0, MaxOffset] and writes it back; it returns true
// when the offset changed.
func (a *ScrollAreaWidget) seek(next float32) bool {
	max := a.MaxOffset()
	if next < 0 {
		next = 0
	}
	if next > max {
		next = max
	}
	if next == a.cfg.offset.Get() {
		return false
	}
	a.cfg.offset.Set(next)
	if a.cfg.onScroll != nil {
		a.cfg.onScroll(next)
	}
	return true
}
