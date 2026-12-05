package component

import (
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful/theme"
)

// SkeletonOption configures a [Skeleton].
type SkeletonOption func(*skeletonConfig)

// skeletonConfig holds the resolved skeleton settings.
type skeletonConfig struct {
	width    float32
	height   float32
	size     float32
	radius   float32
	lines    int
	gap      float32
	circle   bool
	color    widget.Color
	hasColor bool
}

// SkeletonWidth sets the placeholder width. Zero (the default) fills the
// available width.
func SkeletonWidth(v float32) SkeletonOption {
	return func(c *skeletonConfig) { c.width = v }
}

// SkeletonHeight sets the height of each placeholder line (default 10).
func SkeletonHeight(v float32) SkeletonOption {
	return func(c *skeletonConfig) { c.height = v }
}

// SkeletonSize sets the diameter of a circular placeholder.
func SkeletonSize(v float32) SkeletonOption {
	return func(c *skeletonConfig) { c.size = v }
}

// SkeletonRadius sets the corner radius. Zero derives it from the height
// (fully rounded lines).
func SkeletonRadius(v float32) SkeletonOption {
	return func(c *skeletonConfig) { c.radius = v }
}

// SkeletonLines sets how many stacked lines to draw (default 1).
func SkeletonLines(n int) SkeletonOption {
	return func(c *skeletonConfig) { c.lines = n }
}

// SkeletonGap sets the spacing between stacked lines (default 8).
func SkeletonGap(v float32) SkeletonOption {
	return func(c *skeletonConfig) { c.gap = v }
}

// SkeletonCircle draws a circular placeholder (typically an avatar), whose
// diameter comes from [SkeletonSize] or [SkeletonWidth].
func SkeletonCircle() SkeletonOption {
	return func(c *skeletonConfig) { c.circle = true }
}

// SkeletonColor overrides the placeholder color (default: the theme's
// surface-variant color).
func SkeletonColor(color widget.Color) SkeletonOption {
	return func(c *skeletonConfig) {
		c.color = color
		c.hasColor = true
	}
}

// Skeleton renders a static placeholder block for content that is still
// loading.
//
//	component.Skeleton(theme, component.SkeletonLines(3))
//	component.Skeleton(theme, component.SkeletonCircle(), component.SkeletonSize(40))
func Skeleton(theme *tasteful.Theme, opts ...SkeletonOption) widget.Widget {
	cfg := skeletonConfig{lines: 1, gap: 8, height: 10}
	for _, opt := range opts {
		opt(&cfg)
	}
	if !cfg.hasColor {
		// A translucent text tone stays visible on both the light and dark
		// surfaces, where SurfaceVariant and Divider collapse into the card.
		cfg.color = colorsOf(theme).TextSecondary.WithAlpha(0.35)
	}
	return &skeletonWidget{cfg: cfg}
}

// skeletonWidget paints one or more rounded placeholder blocks.
type skeletonWidget struct {
	widget.WidgetBase
	cfg skeletonConfig
}

// Layout sizes the placeholder blocks.
func (s *skeletonWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	if s.cfg.circle {
		d := s.cfg.size
		if d <= 0 {
			d = s.cfg.width
		}
		if d <= 0 {
			d = 40
		}
		return c.Constrain(geometry.Sz(d, d))
	}

	w := s.cfg.width
	if w <= 0 {
		w = bounded(c.MaxWidth, 120)
	}

	lines := s.cfg.lines
	if lines < 1 {
		lines = 1
	}
	total := float32(lines)*s.cfg.height + float32(lines-1)*s.cfg.gap
	return c.Constrain(geometry.Sz(w, total))
}

// Draw paints the placeholder blocks.
func (s *skeletonWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	b := s.Bounds()
	if s.cfg.circle {
		d := b.Width()
		if b.Height() < d {
			d = b.Height()
		}
		canvas.DrawRoundRect(b, s.cfg.color, d/2)
		return
	}

	lines := s.cfg.lines
	if lines < 1 {
		lines = 1
	}
	radius := s.cfg.radius
	if radius <= 0 {
		radius = s.cfg.height / 2
	}
	for i := 0; i < lines; i++ {
		y := b.Min.Y + float32(i)*(s.cfg.height+s.cfg.gap)
		canvas.DrawRoundRect(geometry.NewRect(b.Min.X, y, b.Width(), s.cfg.height), s.cfg.color, radius)
	}
}

// Event ignores input; a skeleton is decorative.
func (s *skeletonWidget) Event(widget.Context, event.Event) bool { return false }
