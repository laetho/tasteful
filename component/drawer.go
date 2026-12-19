package component

import (
	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// DrawerSide selects the window edge a [Drawer] panel is attached to.
type DrawerSide int

const (
	// DrawerLeft attaches the panel to the leading edge (navigation).
	DrawerLeft DrawerSide = iota
	// DrawerRight attaches the panel to the trailing edge (details, sheets).
	DrawerRight
)

// drawerConfig holds the resolved [Drawer] options.
type drawerConfig struct {
	panel     widget.Widget
	open      bool
	side      DrawerSide
	width     float32
	maxFrac   float32
	onDismiss func()
	label     string
}

// DrawerOption configures a [Drawer].
type DrawerOption func(*drawerConfig)

// DrawerPanel sets the widget shown in the sliding panel. The panel is drawn
// over the content and should paint its own background.
func DrawerPanel(w widget.Widget) DrawerOption { return func(c *drawerConfig) { c.panel = w } }

// DrawerOpen shows or hides the panel. The drawer itself is stateless: the
// application owns the open flag so a whole-tree rebuild keeps it.
func DrawerOpen(v bool) DrawerOption { return func(c *drawerConfig) { c.open = v } }

// DrawerSideOpt selects the edge (default [DrawerLeft]).
func DrawerSideOpt(s DrawerSide) DrawerOption { return func(c *drawerConfig) { c.side = s } }

// DrawerWidth sets the preferred panel width (default 300).
func DrawerWidth(px float32) DrawerOption { return func(c *drawerConfig) { c.width = px } }

// DrawerMaxFraction caps the panel at a fraction of the drawer's width
// (default 0.86), so the scrim stays visible and clickable on narrow windows.
func DrawerMaxFraction(f float32) DrawerOption { return func(c *drawerConfig) { c.maxFrac = f } }

// DrawerOnDismiss is called when the scrim is clicked or Escape is pressed
// while the panel is open. The application should clear its open flag.
func DrawerOnDismiss(fn func()) DrawerOption { return func(c *drawerConfig) { c.onDismiss = fn } }

// DrawerLabel sets the accessibility label of the open panel.
func DrawerLabel(s string) DrawerOption { return func(c *drawerConfig) { c.label = s } }

// Drawer lays content out at the full size and, when open, draws a modal
// scrim and a full-height side panel on top of it. Unlike [Dialog] it lives in
// the widget tree rather than the overlay stack, so a panel that is rebuilt
// every frame (navigation, an inspector) stays live while it is open.
//
// While open, pointer input inside the panel goes to the panel, a press on the
// scrim dismisses it, and all other pointer input is swallowed so the covered
// content cannot be operated by accident. Keyboard input reaching the drawer
// closes the panel on Escape. Content keeps its focus and state underneath.
func Drawer(theme *tasteful.Theme, content widget.Widget, opts ...DrawerOption) *DrawerWidget {
	cfg := drawerConfig{width: 300, maxFrac: 0.86, label: "Panel"}
	for _, o := range opts {
		o(&cfg)
	}
	d := &DrawerWidget{cfg: cfg, theme: theme, content: content}
	d.SetVisible(true)
	d.SetEnabled(true)
	d.AddChild(content)
	if cfg.panel != nil {
		d.AddChild(cfg.panel)
	}
	return d
}

// DrawerWidget is the widget returned by [Drawer].
type DrawerWidget struct {
	widget.WidgetBase

	cfg     drawerConfig
	theme   *tasteful.Theme
	content widget.Widget
	panelR  geometry.Rect // panel rect in local coordinates
	pressed bool          // a press started on the scrim
}

// IsOpen reports whether the panel is shown.
func (d *DrawerWidget) IsOpen() bool { return d.cfg.open && d.cfg.panel != nil }

// PanelBounds returns the panel rectangle in the drawer's local space (empty
// when closed).
func (d *DrawerWidget) PanelBounds() geometry.Rect { return d.panelR }

func (d *DrawerWidget) panelWidth(total float32) float32 {
	w := d.cfg.width
	if max := total * d.cfg.maxFrac; d.cfg.maxFrac > 0 && w > max {
		w = max
	}
	if w < 0 {
		w = 0
	}
	return w
}

// Layout gives the content the full constraints and, when open, lays the panel
// out at the drawer height against the selected edge.
func (d *DrawerWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := widget.LayoutChild(d.content, ctx, c)
	if s, ok := d.content.(interface{ SetBounds(geometry.Rect) }); ok {
		s.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	}
	d.panelR = geometry.Rect{}
	if d.IsOpen() {
		pw := d.panelWidth(size.Width)
		widget.LayoutChild(d.cfg.panel, ctx, geometry.Tight(geometry.Sz(pw, size.Height)))
		x := float32(0)
		if d.cfg.side == DrawerRight {
			x = size.Width - pw
		}
		d.panelR = geometry.NewRect(x, 0, pw, size.Height)
		if s, ok := d.cfg.panel.(interface{ SetBounds(geometry.Rect) }); ok {
			s.SetBounds(d.panelR)
		}
	}
	d.SetBounds(geometry.FromPointSize(d.Position(), size))
	return size
}

func (d *DrawerWidget) scrim() widget.Color {
	if d.theme != nil {
		return d.theme.Colors.Backdrop
	}
	return tasteful.Light().Backdrop
}

// Draw paints the content, then the scrim and panel when open.
func (d *DrawerWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !d.IsVisible() {
		return
	}
	b := d.Bounds()
	canvas.PushClip(b)
	canvas.PushTransform(b.Min)
	widget.StampScreenOrigin(d.content, canvas)
	d.content.Draw(ctx, canvas)
	if d.IsOpen() {
		canvas.DrawRect(geometry.NewRect(0, 0, b.Width(), b.Height()), d.scrim())
		// The panel's bounds carry its offset; stamp and draw in drawer space.
		widget.StampScreenOrigin(d.cfg.panel, canvas)
		d.cfg.panel.Draw(ctx, canvas)
	}
	canvas.PopTransform()
	canvas.PopClip()
}

func (d *DrawerWidget) dismiss() {
	if d.cfg.onDismiss != nil {
		d.cfg.onDismiss()
	}
}

// Event routes input. See [Drawer] for the open-state rules.
func (d *DrawerWidget) Event(ctx widget.Context, e event.Event) bool {
	if !d.IsVisible() || !d.IsEnabled() {
		return false
	}
	if !d.IsOpen() {
		return d.forward(ctx, d.content, e)
	}
	switch ev := e.(type) {
	case *event.KeyEvent:
		if ev.IsPress() && ev.Key == event.KeyEscape {
			d.dismiss()
			return true
		}
		return d.cfg.panel.Event(ctx, e)
	case *event.MouseEvent:
		p := ev.Position.Sub(d.Bounds().Min)
		if d.panelR.Contains(p) {
			d.pressed = false
			return d.forward(ctx, d.cfg.panel, e)
		}
		switch ev.MouseType {
		case event.MousePress:
			d.pressed = true
		case event.MouseRelease:
			if d.pressed {
				d.pressed = false
				d.dismiss()
			}
		}
		return true
	case *event.WheelEvent:
		if d.panelR.Contains(ev.Position.Sub(d.Bounds().Min)) {
			return d.forward(ctx, d.cfg.panel, e)
		}
		return true
	}
	return d.cfg.panel.Event(ctx, e)
}

// forward translates pointer positions into drawer space before delivery.
func (d *DrawerWidget) forward(ctx widget.Context, child widget.Widget, e event.Event) bool {
	switch ev := e.(type) {
	case *event.MouseEvent:
		l := *ev
		l.Position = ev.Position.Sub(d.Bounds().Min)
		return child.Event(ctx, &l)
	case *event.WheelEvent:
		l := *ev
		l.Position = ev.Position.Sub(d.Bounds().Min)
		return child.Event(ctx, &l)
	}
	return child.Event(ctx, e)
}

// Children exposes only the panel while it is open. The window's gesture
// hit-test and focus traversal walk Children, so covered content can be
// neither tapped through the scrim nor reached with Tab; it is still laid
// out and drawn underneath. When closed the content is the only child.
func (d *DrawerWidget) Children() []widget.Widget {
	if d.IsOpen() {
		return []widget.Widget{d.cfg.panel}
	}
	return []widget.Widget{d.content}
}

// AccessibilityRole reports a dialog while open, so assistive technology
// announces the modal panel; otherwise the drawer is a transparent group.
func (d *DrawerWidget) AccessibilityRole() a11y.Role {
	if d.IsOpen() {
		return a11y.RoleDialog
	}
	return a11y.RoleGroup
}

// AccessibilityLabel names the open panel.
func (d *DrawerWidget) AccessibilityLabel() string {
	if d.IsOpen() {
		return d.cfg.label
	}
	return ""
}
