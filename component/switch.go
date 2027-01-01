package component

import (
	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/animation"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// Switch geometry. The knob slides inside the track, leaving a 2px inset on
// every side.
const (
	switchTrackWidth  float32 = 36
	switchTrackHeight float32 = 20
	switchThumbInset  float32 = 2
	switchLabelGap    float32 = 9
)

// switchConfig holds the resolved options for a [Switch].
type switchConfig struct {
	on         bool
	controlled bool
	onChange   func(bool)
	label      string
	fontSize   float32
	disabled   bool
}

// SwitchOption configures a [Switch].
type SwitchOption func(*switchConfig)

// SwitchControlled requests changes without committing them locally. The owner
// supplies the confirmed state via SwitchOn when rebuilding the control.
func SwitchControlled() SwitchOption {
	return func(c *switchConfig) { c.controlled = true }
}

// SwitchOn sets the initial on/off state.
func SwitchOn(v bool) SwitchOption {
	return func(c *switchConfig) { c.on = v }
}

// SwitchOnChange sets the callback invoked with the new state whenever the
// user toggles the switch. Toggling programmatically does not fire it.
func SwitchOnChange(fn func(bool)) SwitchOption {
	return func(c *switchConfig) { c.onChange = fn }
}

// SwitchLabel places a clickable text label to the right of the track.
func SwitchLabel(s string) SwitchOption {
	return func(c *switchConfig) { c.label = s }
}

// SwitchFontSize sets the label font size (default 13).
func SwitchFontSize(v float32) SwitchOption {
	return func(c *switchConfig) { c.fontSize = v }
}

// SwitchDisabled disables the switch: it draws muted and ignores input.
func SwitchDisabled(v bool) SwitchOption {
	return func(c *switchConfig) { c.disabled = v }
}

// Switch renders a sliding on/off toggle, styled like a settings panel
// switches: a pill track that fills with the accent colour when on, and a
// knob that slides across it over [tasteful.MotionFast].
//
//	switch := component.Switch(theme,
//		component.SwitchLabel("Dark mode"),
//		component.SwitchOn(theme.IsDark()),
//		component.SwitchOnChange(func(on bool) { /* ... */ }),
//	)
//
// The switch is focusable and responds to the pointer as well as Enter and
// Space, and exposes itself to assistive technology as a switch.
func Switch(theme *tasteful.Theme, opts ...SwitchOption) widget.Widget {
	cfg := switchConfig{fontSize: tasteful.SizeBody}
	for _, opt := range opts {
		opt(&cfg)
	}
	cfg.fontSize = theme.FontSize(cfg.fontSize)

	s := &switchWidget{theme: theme, cfg: cfg}
	s.SetVisible(true)
	s.SetEnabled(!cfg.disabled)
	if cfg.on {
		s.pos = 1
	}
	if cfg.label != "" {
		s.label = primitives.Text(cfg.label).FontSize(cfg.fontSize)
	}
	return s
}

// switchWidget is the switch implementation. It is a leaf widget: it lays out
// its optional label itself and paints the track and knob directly.
type switchWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   switchConfig

	label     *primitives.TextWidget
	labelSize geometry.Size

	// pos is the knob position, 0 (off) to 1 (on).
	pos float32
}

var _ a11y.Accessible = (*switchWidget)(nil)

// Layout returns the track plus the optional label.
func (s *switchWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	w := switchTrackWidth
	h := switchTrackHeight
	if s.label != nil {
		s.labelSize = s.label.Layout(ctx, geometry.Loose(geometry.Sz(c.MaxWidth, c.MaxHeight)))
		w += switchLabelGap + s.labelSize.Width
		if s.labelSize.Height > h {
			h = s.labelSize.Height
		}
	}
	return c.Constrain(geometry.Sz(w, h))
}

// Draw paints the track, the knob and the label.
func (s *switchWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	cs := colorsOf(s.theme)
	s.advance(ctx)

	b := s.Bounds()
	top := b.Min.Y + (b.Height()-switchTrackHeight)/2
	track := geometry.NewRect(b.Min.X, top, switchTrackWidth, switchTrackHeight)

	// Ease the slide visually with the theme's shared standard curve.
	t := motionOf(s.theme).Standard(s.pos)

	trackColor := animation.LerpColor(cs.SwitchOff, cs.Accent, t)
	thumbColor := animation.LerpColor(cs.SwitchThumb, cs.AccentText, t)
	if s.cfg.disabled {
		trackColor = trackColor.WithAlpha(trackColor.A * 0.45)
		thumbColor = thumbColor.WithAlpha(thumbColor.A * 0.45)
	}
	canvas.DrawRoundRect(track, trackColor, switchTrackHeight/2)

	d := switchTrackHeight - 2*switchThumbInset
	knobX := track.Min.X + switchThumbInset + t*(switchTrackWidth-2*switchThumbInset-d)
	knob := geometry.NewRect(knobX, track.Min.Y+switchThumbInset, d, d)
	canvas.DrawRoundRect(knob, thumbColor, d/2)

	if s.IsFocused() && !s.cfg.disabled {
		ring := geometry.NewRect(track.Min.X-2, track.Min.Y-2, track.Width()+4, track.Height()+4)
		canvas.StrokeRoundRect(ring, cs.Accent.WithAlpha(0.55), switchTrackHeight/2+2, 1.5)
	}

	if s.label != nil {
		color := cs.Text
		if s.cfg.disabled {
			color = cs.TextSecondary
		}
		s.label.SetBounds(geometry.NewRect(
			track.Max.X+switchLabelGap,
			b.Min.Y+(b.Height()-s.labelSize.Height)/2,
			s.labelSize.Width,
			s.labelSize.Height,
		))
		s.label.Color(color).Draw(ctx, canvas)
	}
}

// advance steps the knob towards its target and keeps frames coming while it
// is still moving.
func (s *switchWidget) advance(ctx widget.Context) {
	if inStampPass(ctx) {
		return
	}
	target := float32(0)
	if s.cfg.on {
		target = 1
	}
	if s.pos == target {
		return
	}
	if reducedMotion(s.theme) {
		s.pos = target
		return
	}

	dt := float32(ctx.DeltaTime().Seconds())
	if dt <= 0 {
		dt = 1.0 / 60.0
	}
	step := dt / float32(motionOf(s.theme).Fast.Seconds())
	if s.cfg.on {
		s.pos += step
		if s.pos > 1 {
			s.pos = 1
		}
	} else {
		s.pos -= step
		if s.pos < 0 {
			s.pos = 0
		}
	}
	if s.pos != target {
		s.schedule(ctx)
	}
}

// Event handles pointer and keyboard interaction.
func (s *switchWidget) Event(ctx widget.Context, e event.Event) bool {
	if s.cfg.disabled {
		return false
	}

	switch ev := e.(type) {
	case *event.MouseEvent:
		switch ev.MouseType {
		case event.MouseEnter:
			ctx.SetCursor(widget.CursorPointer)
			return true
		case event.MouseLeave:
			ctx.SetCursor(widget.CursorDefault)
			return true
		case event.MousePress:
			if !s.Bounds().Contains(ev.Position) || ev.Button != event.ButtonLeft {
				return false
			}
			ctx.RequestFocus(s)
			s.toggle(ctx)
			return true
		}
	case *event.KeyEvent:
		if !s.IsFocused() || !ev.IsPress() {
			return false
		}
		if ev.Key == event.KeyEnter || ev.Key == event.KeySpace {
			s.toggle(ctx)
			return true
		}
	}
	return false
}

func (s *switchWidget) IsFocusable() bool {
	return s.IsVisible() && s.IsEnabled() && !s.cfg.disabled
}

// toggle flips the state and notifies the listener.
func (s *switchWidget) toggle(ctx widget.Context) {
	next := !s.cfg.on
	if !s.cfg.controlled {
		s.cfg.on = next
		s.schedule(ctx)
	}
	if s.cfg.onChange != nil {
		s.cfg.onChange(next)
	}
}

// schedule asks for another frame so the knob keeps sliding.
func (s *switchWidget) schedule(ctx widget.Context) {
	s.SetNeedsRedraw(true)
	if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		ctx.InvalidateRect(s.Bounds())
	}
}

// AccessibilityRole reports the switch role.
func (s *switchWidget) AccessibilityRole() a11y.Role { return a11y.RoleSwitch }

// AccessibilityLabel returns the label, falling back to a generic name.
func (s *switchWidget) AccessibilityLabel() string {
	if s.cfg.label != "" {
		return s.cfg.label
	}
	return "Toggle"
}

// AccessibilityHint describes the effect of activating the switch.
func (s *switchWidget) AccessibilityHint() string { return "Toggles on or off" }

// AccessibilityValue reports "on" or "off".
func (s *switchWidget) AccessibilityValue() string {
	if s.cfg.on {
		return "on"
	}
	return "off"
}

// AccessibilityState exposes the checked and disabled state.
func (s *switchWidget) AccessibilityState() a11y.State {
	checked := a11y.CheckedFalse
	if s.cfg.on {
		checked = a11y.CheckedTrue
	}
	return a11y.State{Checked: checked, Disabled: s.cfg.disabled}
}

// AccessibilityActions lists the supported action.
func (s *switchWidget) AccessibilityActions() []a11y.Action {
	return []a11y.Action{a11y.ActionClick}
}
