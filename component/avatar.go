package component

import (
	"strings"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful/theme"
)

const avatarDefaultSize float32 = 32

// AvatarOption configures an [Avatar].
type AvatarOption func(*avatarConfig)

type avatarConfig struct {
	initials   string
	size       float32
	background widget.Color
	foreground widget.Color
	label      string
}

// AvatarInitials sets the initials rendered in the circle.
func AvatarInitials(s string) AvatarOption {
	return func(c *avatarConfig) { c.initials = s }
}

// AvatarSize sets the diameter of the circle in logical pixels.
func AvatarSize(v float32) AvatarOption {
	return func(c *avatarConfig) { c.size = v }
}

// AvatarBackground overrides the circle fill.
func AvatarBackground(color widget.Color) AvatarOption {
	return func(c *avatarConfig) { c.background = color }
}

// AvatarForeground overrides the initials color.
func AvatarForeground(color widget.Color) AvatarOption {
	return func(c *avatarConfig) { c.foreground = color }
}

// AvatarLabel sets the accessibility label. It defaults to the initials.
func AvatarLabel(s string) AvatarOption {
	return func(c *avatarConfig) { c.label = s }
}

// Avatar renders a circular identity chip with initials.
func Avatar(theme *tasteful.Theme, opts ...AvatarOption) widget.Widget {
	cs := colorsOf(theme)
	cfg := avatarConfig{size: avatarDefaultSize, background: cs.Accent, foreground: cs.AccentText}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.size <= 0 {
		cfg.size = avatarDefaultSize
	}
	cfg.initials = strings.ToUpper(initialsOf(cfg.initials))
	if cfg.label == "" {
		cfg.label = cfg.initials
	}
	return &avatarWidget{cfg: cfg}
}

// initialsOf reduces a name to at most two uppercase initials.
func initialsOf(name string) string {
	fields := strings.Fields(name)
	if len(fields) == 0 {
		return ""
	}
	var b strings.Builder
	for i, field := range fields {
		if i == 2 {
			break
		}
		r := []rune(field)
		if len(r) > 0 {
			b.WriteRune(r[0])
		}
	}
	return b.String()
}

type avatarWidget struct {
	widget.WidgetBase
	cfg avatarConfig
}

func (a *avatarWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	return c.Constrain(geometry.Sz(a.cfg.size, a.cfg.size))
}

func (a *avatarWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	b := a.Bounds()
	canvas.DrawRoundRect(b, a.cfg.background, b.Width()/2)
	if a.cfg.initials == "" {
		return
	}
	size := b.Width() * 0.4
	canvas.DrawText(a.cfg.initials, b, size, a.cfg.foreground, true, widget.TextAlignCenter)
}

func (a *avatarWidget) Event(widget.Context, event.Event) bool { return false }

func (a *avatarWidget) AccessibilityRole() a11y.Role   { return a11y.RoleImage }
func (a *avatarWidget) AccessibilityLabel() string     { return a.cfg.label }
func (a *avatarWidget) AccessibilityHint() string      { return "" }
func (a *avatarWidget) AccessibilityValue() string     { return "" }
func (a *avatarWidget) AccessibilityState() a11y.State { return a11y.State{} }
func (a *avatarWidget) AccessibilityActions() []a11y.Action {
	return nil
}

var _ a11y.Accessible = (*avatarWidget)(nil)
