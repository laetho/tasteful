package component

import (
	"math"
	"time"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// StatusVariant selects the status colour of a [StatusDot].
type StatusVariant int

const (
	// StatusNeutral is a muted dot for idle or unknown state.
	StatusNeutral StatusVariant = iota
	// StatusOK marks a healthy, completed or connected state.
	StatusOK
	// StatusBusy marks in-progress work; its dot pulses by default.
	StatusBusy
	// StatusError marks a failed or disconnected state.
	StatusError
)

const (
	statusDotSize float32 = 6
	statusDotGap  float32 = 7
	statusDotFont float32 = 12
)

// statusDotConfig holds the resolved options for a [StatusDot].
type statusDotConfig struct {
	variant StatusVariant
	size    float32
	label   string
	pulse   *bool
}

// StatusDotOption configures a [StatusDot].
type StatusDotOption func(*statusDotConfig)

// StatusDotVariant sets the semantic colour of the dot.
func StatusDotVariant(v StatusVariant) StatusDotOption {
	return func(c *statusDotConfig) { c.variant = v }
}

// StatusDotSize overrides the dot diameter (default 6px).
func StatusDotSize(v float32) StatusDotOption {
	return func(c *statusDotConfig) { c.size = v }
}

// StatusDotLabel places text to the right of the dot.
func StatusDotLabel(s string) StatusDotOption {
	return func(c *statusDotConfig) { c.label = s }
}

// StatusDotPulse forces the pulse animation on or off. By default only
// [StatusBusy] pulses.
func StatusDotPulse(v bool) StatusDotOption {
	return func(c *statusDotConfig) { c.pulse = &v }
}

// StatusDot renders the small status indicator the design language uses next to sync
// state: a 6px circle whose colour encodes the state, optionally followed by
// a label. Busy dots pulse on the [tasteful.MotionLoop] cadence.
//
//	component.StatusDot(theme, component.StatusDotVariant(component.StatusBusy), component.StatusDotLabel("Saving…"))
func StatusDot(theme *tasteful.Theme, opts ...StatusDotOption) widget.Widget {
	cfg := statusDotConfig{variant: StatusNeutral, size: statusDotSize}
	for _, opt := range opts {
		opt(&cfg)
	}
	d := &statusDotWidget{theme: theme, cfg: cfg}
	if cfg.label != "" {
		d.label = primitives.Text(cfg.label).FontSize(theme.FontSize(statusDotFont))
	}
	return d
}

// statusDotWidget paints a coloured circle and an optional label.
type statusDotWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   statusDotConfig
	label *primitives.TextWidget

	labelSize geometry.Size
	started   time.Time
}

var _ a11y.Accessible = (*statusDotWidget)(nil)

// pulses reports whether the dot animates.
func (d *statusDotWidget) pulses() bool {
	if d.cfg.pulse != nil {
		return *d.cfg.pulse
	}
	return d.cfg.variant == StatusBusy
}

// Layout returns the dot plus the optional label.
func (d *statusDotWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	w := d.cfg.size
	h := d.cfg.size
	if d.label != nil {
		d.labelSize = d.label.Layout(ctx, geometry.Loose(geometry.Sz(c.MaxWidth, c.MaxHeight)))
		w += statusDotGap + d.labelSize.Width
		if d.labelSize.Height > h {
			h = d.labelSize.Height
		}
	}
	return c.Constrain(geometry.Sz(w, h))
}

// Draw paints the dot and the label.
func (d *statusDotWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	cs := colorsOf(d.theme)
	b := d.Bounds()

	color := cs.TextSecondary
	switch d.cfg.variant {
	case StatusOK:
		color = cs.SyncOK
	case StatusBusy:
		color = cs.SyncBusy
	case StatusError:
		color = cs.SyncError
	}

	if d.pulses() {
		if reducedMotion(d.theme) {
			// A busy dot still reads as busy without pulsing: render it at its
			// base colour and do not animate.
		} else {
			if d.started.IsZero() {
				d.started = ctx.Now()
			}
			// Triangle wave over the theme's loop period, alternating
			// 0.35..1 alpha.
			loopMS := int64(motionOf(d.theme).Loop / time.Millisecond)
			elapsed := float32(ctx.Now().Sub(d.started).Milliseconds() % loopMS)
			phase := elapsed / float32(loopMS)
			wave := 1 - float32(math.Abs(float64(2*phase-1)))
			color = color.WithAlpha(0.35 + 0.65*wave)
			d.schedule(ctx)
		}
	}

	diameter := d.cfg.size
	top := b.Min.Y + (b.Height()-diameter)/2
	canvas.DrawRoundRect(
		geometry.NewRect(b.Min.X, top, diameter, diameter),
		color,
		diameter/2,
	)

	if d.label != nil {
		d.label.SetBounds(geometry.NewRect(
			b.Min.X+diameter+statusDotGap,
			b.Min.Y+(b.Height()-d.labelSize.Height)/2,
			d.labelSize.Width,
			d.labelSize.Height,
		))
		d.label.Color(cs.TextSecondary).Draw(ctx, canvas)
	}
}

// schedule keeps frames coming while the dot pulses.
func (d *statusDotWidget) schedule(ctx widget.Context) {
	if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		ctx.InvalidateRect(d.Bounds())
	}
}

// Event ignores input.
func (d *statusDotWidget) Event(widget.Context, event.Event) bool { return false }

// AccessibilityRole reports a status bar when labelled, otherwise an image.
func (d *statusDotWidget) AccessibilityRole() a11y.Role {
	if d.cfg.label != "" {
		return a11y.RoleStatusBar
	}
	return a11y.RoleImage
}

// AccessibilityLabel returns the label or the variant name.
func (d *statusDotWidget) AccessibilityLabel() string {
	if d.cfg.label != "" {
		return d.cfg.label
	}
	switch d.cfg.variant {
	case StatusOK:
		return "OK"
	case StatusBusy:
		return "Busy"
	case StatusError:
		return "Error"
	}
	return "Idle"
}

// AccessibilityHint is empty: the dot conveys state on its own.
func (d *statusDotWidget) AccessibilityHint() string { return "" }

// AccessibilityValue is empty.
func (d *statusDotWidget) AccessibilityValue() string { return "" }

// AccessibilityState reports busy state while pulsing.
func (d *statusDotWidget) AccessibilityState() a11y.State {
	return a11y.State{Busy: d.pulses()}
}

// AccessibilityActions is empty: the dot is not interactive.
func (d *statusDotWidget) AccessibilityActions() []a11y.Action { return nil }
