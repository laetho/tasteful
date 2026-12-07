package component

import (
	"math"
	"time"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

const (
	spinnerDefaultSize float32 = 20
	spinnerDots                = 8
	spinnerPeriod              = 900 * time.Millisecond
)

// SpinnerOption configures a [Spinner].
type SpinnerOption func(*spinnerConfig)

type spinnerConfig struct {
	size  float32
	color widget.Color
	label string
}

// SpinnerSize sets the outer diameter in logical pixels.
func SpinnerSize(v float32) SpinnerOption {
	return func(c *spinnerConfig) { c.size = v }
}

// SpinnerColor overrides the dot color.
func SpinnerColor(color widget.Color) SpinnerOption {
	return func(c *spinnerConfig) { c.color = color }
}

// SpinnerLabel sets the accessibility label. It defaults to "Loading".
func SpinnerLabel(s string) SpinnerOption {
	return func(c *spinnerConfig) { c.label = s }
}

// Spinner renders an indeterminate loading indicator: a ring of fading dots
// that rotates while the host schedules animation frames.
func Spinner(theme *tasteful.Theme, opts ...SpinnerOption) widget.Widget {
	cfg := spinnerConfig{size: spinnerDefaultSize, color: colorsOf(theme).Accent, label: "Loading"}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.size <= 0 {
		cfg.size = spinnerDefaultSize
	}
	return &spinnerWidget{cfg: cfg}
}

type spinnerWidget struct {
	widget.WidgetBase
	cfg spinnerConfig
}

func (s *spinnerWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	return c.Constrain(geometry.Sz(s.cfg.size, s.cfg.size))
}

func (s *spinnerWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	b := s.Bounds()
	dot := b.Width() / 7
	ring := b.Width()/2 - dot/2
	center := geometry.Pt(b.Min.X+b.Width()/2, b.Min.Y+b.Height()/2)

	phase := float64(ctx.Now().UnixNano()%int64(spinnerPeriod)) / float64(spinnerPeriod)
	for i := 0; i < spinnerDots; i++ {
		angle := phase*2*math.Pi + float64(i)*2*math.Pi/spinnerDots
		x := center.X + float32(math.Cos(angle))*ring
		y := center.Y + float32(math.Sin(angle))*ring
		alpha := 0.15 + 0.85*float64(i)/float64(spinnerDots-1)
		canvas.DrawRoundRect(
			geometry.NewRect(x-dot/2, y-dot/2, dot, dot),
			s.cfg.color.WithAlpha(float32(alpha)),
			dot/2,
		)
	}
	s.schedule(ctx)
}

func (s *spinnerWidget) schedule(ctx widget.Context) {
	// InvalidateRect marks the window dirty so the render loop re-renders this
	// frame. ScheduleAnimationFrame only keeps a pumper alive; in the current
	// gogpu render loop it does not re-dirty the boundary, so the spinner's
	// cached texture would be reused and it would appear static.
	ctx.InvalidateRect(s.Bounds())
}

func (s *spinnerWidget) Event(widget.Context, event.Event) bool { return false }

func (s *spinnerWidget) AccessibilityRole() a11y.Role   { return a11y.RoleProgressBar }
func (s *spinnerWidget) AccessibilityLabel() string     { return s.cfg.label }
func (s *spinnerWidget) AccessibilityHint() string      { return "" }
func (s *spinnerWidget) AccessibilityValue() string     { return "" }
func (s *spinnerWidget) AccessibilityState() a11y.State { return a11y.State{Busy: true} }
func (s *spinnerWidget) AccessibilityActions() []a11y.Action {
	return nil
}

var _ a11y.Accessible = (*spinnerWidget)(nil)
