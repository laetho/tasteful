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
		Track:      c.Text.WithAlpha(OpacitySubtle),
		Thumb:      c.Text.WithAlpha(scrollThumbAlpha),
		ThumbHover: c.Text.WithAlpha(scrollThumbHoverAlpha),
		ThumbDrag:  c.Text.WithAlpha(scrollThumbDragAlpha),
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
	xr := radiiOf(p.Theme).XS

	if ps.VScrollVisible {
		scrollViewPaintTrack(canvas, ps.VTrackRect, colors.Track, xr)
		scrollViewPaintThumb(canvas, ps.VThumbRect, ps, colors, xr)
	}
	if ps.HScrollVisible {
		scrollViewPaintTrack(canvas, ps.HTrackRect, colors.Track, xr)
		scrollViewPaintThumb(canvas, ps.HThumbRect, ps, colors, xr)
	}
}

func scrollViewPaintTrack(canvas widget.Canvas, trackRect geometry.Rect, color widget.Color, xr float32) {
	canvas.DrawRoundRect(trackRect, color, xr)
}

func scrollViewPaintThumb(canvas widget.Canvas, thumbRect geometry.Rect, ps scrollview.PaintState, colors scrollview.ScrollbarColorScheme, xr float32) {
	color := colors.Thumb
	if ps.Dragging {
		color = colors.ThumbDrag
	} else if ps.Hovered {
		color = colors.ThumbHover
	}
	canvas.DrawRoundRect(thumbRect, color, xr)
}

// Tasteful scrollview constants.
const (
	scrollViewWidth       float32 = 8
	scrollViewPadding     float32 = SpaceXXS
	minThumbSize          float32 = 20
	scrollThumbAlpha      float32 = 0.30 // scrollbar thumb
	scrollThumbHoverAlpha float32 = 0.40 // scrollbar thumb on hover
	scrollThumbDragAlpha  float32 = 0.50 // scrollbar thumb while dragging
)

// ScrollbarGutter is the width a vertical scrollbar occupies at the right edge
// of a scroll view (track plus padding). [component.ScrollArea] reserves it
// beside its content; align fixed content above or below a scroll area by
// padding it with the same width.
const ScrollbarGutter = scrollViewWidth + 2*scrollViewPadding

// defaultScrollView colors (fallback when Theme is nil).
var defaultScrollViewColors = scrollview.ScrollbarColorScheme{
	Track:      widget.RGBA(0.106, 0.106, 0.122, 0.06),
	Thumb:      widget.RGBA(0.106, 0.106, 0.122, 0.30),
	ThumbHover: widget.RGBA(0.106, 0.106, 0.122, 0.40),
	ThumbDrag:  widget.RGBA(0.106, 0.106, 0.122, 0.50),
}

// Compile-time check.
var _ scrollview.Painter = ScrollViewPainter{}
