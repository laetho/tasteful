package tasteful

import (
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// ScrollViewPainter renders scrollbars using the Tasteful design tokens.
//
// The track uses a subtle text tint and the thumb uses a stronger tint that
// deepens on hover/drag. If Theme is nil, ScrollViewPainter falls back to the
// default Tasteful palette.
type ScrollViewPainter struct {
	Theme *Theme
}

// resolveColors returns the ScrollbarColorScheme derived from the painter's Theme.
func (p ScrollViewPainter) resolveColors() scrollview.ScrollbarColorScheme {
	if p.Theme == nil {
		return defaultScrollViewColors
	}
	c := p.Theme.Colors
	return scrollview.ScrollbarColorScheme{
		Track:      c.Text.WithAlpha(0.06),
		Thumb:      c.Text.WithAlpha(0.30),
		ThumbHover: c.Text.WithAlpha(0.40),
		ThumbDrag:  c.Text.WithAlpha(0.50),
	}
}

// PaintScrollbar renders the scrollbars.
func (p ScrollViewPainter) PaintScrollbar(canvas widget.Canvas, ps scrollview.PaintState) {
	if ps.Bounds.IsEmpty() {
		return
	}

	colors := ps.ColorScheme
	if colors == (scrollview.ScrollbarColorScheme{}) {
		colors = p.resolveColors()
	}

	if ps.VScrollVisible {
		scrollViewPaintTrack(canvas, ps.VTrackRect, colors.Track)
		scrollViewPaintThumb(canvas, ps.VThumbRect, ps, colors)
	}
	if ps.HScrollVisible {
		scrollViewPaintTrack(canvas, ps.HTrackRect, colors.Track)
		scrollViewPaintThumb(canvas, ps.HThumbRect, ps, colors)
	}
}

func scrollViewPaintTrack(canvas widget.Canvas, trackRect geometry.Rect, color widget.Color) {
	canvas.DrawRoundRect(trackRect, color, scrollViewRadius)
}

func scrollViewPaintThumb(canvas widget.Canvas, thumbRect geometry.Rect, ps scrollview.PaintState, colors scrollview.ScrollbarColorScheme) {
	color := colors.Thumb
	if ps.Dragging {
		color = colors.ThumbDrag
	} else if ps.Hovered {
		color = colors.ThumbHover
	}
	canvas.DrawRoundRect(thumbRect, color, scrollViewRadius)
}

// Tasteful scrollview constants.
const (
	scrollViewWidth   float32 = 8
	scrollViewPadding float32 = 2
	scrollViewRadius  float32 = 4
	minThumbSize      float32 = 20
)

// defaultScrollView colors (fallback when Theme is nil).
var defaultScrollViewColors = scrollview.ScrollbarColorScheme{
	Track:      widget.RGBA(0.106, 0.106, 0.122, 0.06),
	Thumb:      widget.RGBA(0.106, 0.106, 0.122, 0.30),
	ThumbHover: widget.RGBA(0.106, 0.106, 0.122, 0.40),
	ThumbDrag:  widget.RGBA(0.106, 0.106, 0.122, 0.50),
}

// Compile-time check.
var _ scrollview.Painter = ScrollViewPainter{}
