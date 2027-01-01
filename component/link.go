package component

import (
	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// LinkOption configures a [Link].
type LinkOption func(*linkConfig)

// linkConfig holds the resolved link settings.
type linkConfig struct {
	color       widget.Color
	hasColor    bool
	hoverColor  widget.Color
	hasHover    bool
	fontSize    float32
	bold        bool
	underline   bool
	noUnderline bool
}

// LinkColor sets the resting text color (default: the theme accent color).
func LinkColor(color widget.Color) LinkOption {
	return func(c *linkConfig) {
		c.color = color
		c.hasColor = true
	}
}

// LinkHoverColor sets the hover text color (default: the theme's strong
// accent).
func LinkHoverColor(color widget.Color) LinkOption {
	return func(c *linkConfig) {
		c.hoverColor = color
		c.hasHover = true
	}
}

// LinkFontSize sets the text size in logical pixels (default 13).
func LinkFontSize(v float32) LinkOption {
	return func(c *linkConfig) {
		if v > 0 {
			c.fontSize = v
		}
	}
}

// LinkBold renders the label in bold.
func LinkBold() LinkOption {
	return func(c *linkConfig) { c.bold = true }
}

// LinkUnderline keeps the underline visible at rest. By default the underline
// only appears on hover.
func LinkUnderline() LinkOption {
	return func(c *linkConfig) {
		c.underline = true
		c.noUnderline = false
	}
}

// LinkNoUnderline never draws an underline, even on hover.
func LinkNoUnderline() LinkOption {
	return func(c *linkConfig) {
		c.noUnderline = true
		c.underline = false
	}
}

// Link renders clickable text styled as a hyperlink.
//
// A nil onClick renders the link without interaction. The link highlights on
// hover, shows the pointer cursor, and can be activated with Enter or Space
// when focused.
//
//	component.Link(theme, "View deployment", func() { openDeployment() })
func Link(theme *tasteful.Theme, label string, onClick func(), opts ...LinkOption) widget.Widget {
	cs := colorsOf(theme)
	cfg := linkConfig{fontSize: tasteful.SizeBody}
	for _, opt := range opts {
		opt(&cfg)
	}
	if !cfg.hasColor {
		cfg.color = cs.Accent
	}
	if !cfg.hasHover {
		cfg.hoverColor = cs.AccentStrong
	}
	cfg.fontSize = theme.FontSize(cfg.fontSize)

	text := primitives.Text(label).FontSize(cfg.fontSize).Color(cfg.color)
	if cfg.bold {
		text = text.Bold()
	}

	l := &linkWidget{text: text, cfg: cfg, label: label, onClick: onClick}
	l.SetVisible(true)
	l.SetEnabled(true)
	return l
}

// linkWidget draws a text label and handles click, hover, and keyboard
// activation.
type linkWidget struct {
	widget.WidgetBase
	text    *primitives.TextWidget
	cfg     linkConfig
	label   string
	onClick func()
	hover   bool
	pressed bool
}

// Layout defers to the text widget for measuring.
func (l *linkWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := l.text.Layout(ctx, c)
	l.text.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return size
}

// Draw renders the label and, when applicable, an underline.
func (l *linkWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	b := l.Bounds()
	l.text.SetBounds(b)
	l.text.Draw(ctx, canvas)

	if l.IsFocused() || l.cfg.underline || (!l.cfg.noUnderline && l.hover) {
		canvas.DrawRect(geometry.NewRect(b.Min.X, b.Max.Y-1, b.Width(), 1), l.color())
	}
}

func (l *linkWidget) IsFocusable() bool {
	return l.IsVisible() && l.IsEnabled() && l.onClick != nil
}

// Event handles hover, click, and keyboard activation.
func (l *linkWidget) Event(ctx widget.Context, e event.Event) bool {
	switch ev := e.(type) {
	case *event.MouseEvent:
		return l.handleMouse(ctx, ev)
	case *event.KeyEvent:
		return l.handleKey(ev)
	}
	return false
}

func (l *linkWidget) handleMouse(ctx widget.Context, e *event.MouseEvent) bool {
	switch e.MouseType {
	case event.MouseEnter:
		l.setHover(ctx, true)
		ctx.SetCursor(widget.CursorPointer)
		return true
	case event.MouseLeave:
		l.setHover(ctx, false)
		l.pressed = false
		ctx.SetCursor(widget.CursorDefault)
		return true
	case event.MousePress:
		if e.Button != event.ButtonLeft || l.onClick == nil {
			return false
		}
		l.pressed = true
		ctx.RequestFocus(l)
		return true
	case event.MouseRelease:
		if e.Button != event.ButtonLeft || l.onClick == nil {
			return false
		}
		wasPressed := l.pressed
		l.pressed = false
		if wasPressed && l.Bounds().Contains(e.Position) {
			l.onClick()
		}
		return true
	}
	return false
}

func (l *linkWidget) handleKey(e *event.KeyEvent) bool {
	if l.onClick == nil || !l.IsFocused() {
		return false
	}
	if e.Key != event.KeyEnter && e.Key != event.KeySpace {
		return false
	}
	if e.IsPress() {
		l.onClick()
		return true
	}
	return false
}

// setHover updates the hover state, recolors the label, and requests a redraw.
func (l *linkWidget) setHover(ctx widget.Context, hover bool) {
	if l.hover == hover {
		return
	}
	l.hover = hover
	l.text.Color(l.color())
	l.SetNeedsRedraw(true)
	ctx.InvalidateRect(l.Bounds())
}

// color returns the text color for the current interaction state.
func (l *linkWidget) color() widget.Color {
	if l.hover || l.pressed {
		return l.cfg.hoverColor
	}
	return l.cfg.color
}

// AccessibilityRole reports a link to assistive technology.
func (l *linkWidget) AccessibilityRole() a11y.Role { return a11y.RoleLink }

// AccessibilityLabel returns the link text.
func (l *linkWidget) AccessibilityLabel() string { return l.label }

// AccessibilityHint describes what activating the link does.
func (l *linkWidget) AccessibilityHint() string { return "Opens the link target" }

// AccessibilityValue returns an empty string.
func (l *linkWidget) AccessibilityValue() string { return "" }

// AccessibilityState reports visibility.
func (l *linkWidget) AccessibilityState() a11y.State {
	return a11y.State{Hidden: !l.IsVisible()}
}

// AccessibilityActions reports the click action.
func (l *linkWidget) AccessibilityActions() []a11y.Action {
	return []a11y.Action{a11y.ActionClick}
}

var _ a11y.Accessible = (*linkWidget)(nil)
