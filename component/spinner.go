package component

import (
	"math"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

const (
	spinnerDefaultSize float32 = 20
	spinnerDots                = 8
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
	s := &spinnerWidget{cfg: cfg, theme: theme}
	// The spinner is a RepaintBoundary so its per-frame dirty state stays local
	// (Flutter markNeedsPaint): re-rendering the spinner never repaints the
	// whole parent tree. TickAnimation re-dirties it each frame.
	s.SetRepaintBoundary(true)
	s.SetVisible(true)
	s.SetEnabled(true)
	return s
}

type spinnerWidget struct {
	widget.WidgetBase
	cfg   spinnerConfig
	theme *tasteful.Theme
}

func (s *spinnerWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	return c.Constrain(geometry.Sz(s.cfg.size, s.cfg.size))
}

func (s *spinnerWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	b := s.Bounds()
	dot := b.Width() / 7
	ring := b.Width()/2 - dot/2
	center := geometry.Pt(b.Min.X+b.Width()/2, b.Min.Y+b.Height()/2)

	// With reduced motion the spinner renders a single, static snapshot of
	// the dot cycle (phase 0) instead of rotating.
	phase := float64(0)
	if !reducedMotion(s.theme) {
		loop := motionOf(s.theme).Loop
		phase = float64(ctx.Now().UnixNano()%int64(loop)) / float64(loop)
	}
	for i := 0; i < spinnerDots; i++ {
		angle := phase*2*math.Pi + float64(i)*2*math.Pi/spinnerDots
		x := center.X + float32(math.Cos(angle))*ring
		y := center.Y + float32(math.Sin(angle))*ring
		alpha := 0.15 + 0.85*float64(i)/float64(spinnerDots-1)
		if reducedMotion(s.theme) {
			// A paused snapshot still shows the trailing fade, so it reads as
			// an indeterminate progress marker rather than a static ring.
			alpha = 0.35 + 0.65*(1-float64(i)/float64(spinnerDots-1))
		}
		canvas.DrawRoundRect(
			geometry.NewRect(x-dot/2, y-dot/2, dot, dot),
			s.cfg.color.WithAlpha(float32(alpha)),
			dot/2,
		)
	}
}

// TickAnimation is called by the framework every frame BEFORE layout. It
// re-dirties the spinner's RepaintBoundary and requests the next animation
// frame, so the dots rotate continuously. This is the gogpu pattern for
// continuous animation (see core/collapsible); scheduling from Draw via
// InvalidateRect does not work because the dirty collector reuses the
// boundary's cached scene unless the boundary is explicitly invalidated.
func (s *spinnerWidget) TickAnimation(ctx widget.Context) {
	// With reduced motion the spinner renders a single static frame; do not
	// keep the animation pumper alive or re-dirty the boundary.
	if reducedMotion(s.theme) || !s.IsVisible() || s.outsideViewport() {
		return
	}
	s.SetNeedsRedraw(true)
	s.InvalidateScene()
	s.schedule(ctx)
}

// Animation ticks run before layout, even for widgets the compositor culled.
// Use live scroll offsets, not the last painted screen origin, so scrolling
// back into view resumes the animation. Unknown geometry errs toward ticking.
func (s *spinnerWidget) outsideViewport() bool {
	b := s.Bounds()
	if b.IsEmpty() {
		return false
	}
	for parent := s.Parent(); parent != nil; {
		p, ok := parent.(interface {
			Bounds() geometry.Rect
			Parent() widget.Widget
		})
		if !ok {
			break
		}
		if v, ok := parent.(interface {
			ScrollOffset() (float32, float32)
			ViewportSize() geometry.Size
		}); ok {
			x, y := v.ScrollOffset()
			b = b.TranslateXY(-x, -y)
			view := geometry.FromPointSize(geometry.Point{}, v.ViewportSize())
			if !view.IsEmpty() && !view.Intersects(b) {
				return true
			}
		}
		b = b.Translate(p.Bounds().Min)
		parent = p.Parent()
	}
	return false
}

func (s *spinnerWidget) schedule(ctx widget.Context) {
	if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		// Fallback: no animation scheduler wired (headless tests) — request an
		// immediate redraw of the spinner's region.
		ctx.InvalidateRect(s.Bounds())
	}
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
