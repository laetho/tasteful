package component

import (
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful/theme"
)

// DividerOrientation selects a horizontal or vertical rule.
type DividerOrientation int

const (
	// DividerHorizontal draws a rule across the available width (default).
	DividerHorizontal DividerOrientation = iota

	// DividerVertical draws a rule down the available height.
	DividerVertical
)

// DividerOption configures a [Divider].
type DividerOption func(*dividerConfig)

// dividerConfig holds the resolved divider settings.
type dividerConfig struct {
	orientation DividerOrientation
	thickness   float32
	color       widget.Color
	inset       float32
	length      float32
}

// DividerThickness sets the rule thickness in logical pixels (default 1).
func DividerThickness(v float32) DividerOption {
	return func(c *dividerConfig) {
		if v > 0 {
			c.thickness = v
		}
	}
}

// DividerColor overrides the rule color (default: the theme divider color).
func DividerColor(color widget.Color) DividerOption {
	return func(c *dividerConfig) { c.color = color }
}

// DividerInset insets both ends of the rule by v logical pixels.
func DividerInset(v float32) DividerOption {
	return func(c *dividerConfig) {
		if v >= 0 {
			c.inset = v
		}
	}
}

// DividerOrientationOpt selects a vertical rule instead of a horizontal one.
func DividerOrientationOpt(o DividerOrientation) DividerOption {
	return func(c *dividerConfig) { c.orientation = o }
}

// DividerLength fixes the rule length. A zero length fills the available
// space along the rule's axis (the default).
func DividerLength(v float32) DividerOption {
	return func(c *dividerConfig) {
		if v >= 0 {
			c.length = v
		}
	}
}

// Divider draws a thin rule that fills the available space along its axis.
//
// A horizontal divider fills the width it is given and is one pixel tall; a
// vertical divider (see [DividerOrientationOpt]) fills the available height.
// Both are safe to use directly in a Box column or an HBox.
func Divider(theme *tasteful.Theme, opts ...DividerOption) widget.Widget {
	cfg := dividerConfig{
		thickness: 1,
		color:     colorsOf(theme).Divider,
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	return &dividerWidget{cfg: cfg}
}

// dividerWidget draws a single rule.
type dividerWidget struct {
	widget.WidgetBase
	cfg dividerConfig
}

// Layout fills the available space along the rule axis.
func (d *dividerWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	if d.cfg.orientation == DividerVertical {
		h := d.cfg.length
		if h <= 0 {
			h = bounded(c.MaxHeight, 24)
		}
		return c.Constrain(geometry.Sz(d.cfg.thickness, h))
	}
	w := d.cfg.length
	if w <= 0 {
		w = bounded(c.MaxWidth, 120)
	}
	return c.Constrain(geometry.Sz(w, d.cfg.thickness))
}

// bounded returns v when it is a usable length, otherwise fallback.
func bounded(v, fallback float32) float32 {
	if v <= 0 || v >= geometry.Infinity {
		return fallback
	}
	return v
}

// Draw paints the rule centered on its own bounds.
func (d *dividerWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	b := d.Bounds()
	t := d.cfg.thickness

	if d.cfg.orientation == DividerVertical {
		x := b.Min.X + (b.Width()-t)/2
		canvas.DrawRect(geometry.NewRect(x, b.Min.Y+d.cfg.inset, t, b.Height()-2*d.cfg.inset), d.cfg.color)
		return
	}

	y := b.Min.Y + (b.Height()-t)/2
	canvas.DrawRect(geometry.NewRect(b.Min.X+d.cfg.inset, y, b.Width()-2*d.cfg.inset, t), d.cfg.color)
}

// Event ignores input; a divider is decorative.
func (d *dividerWidget) Event(widget.Context, event.Event) bool { return false }
