package tasteful

import (
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// SliderPainter renders sliders using the Tasteful design tokens.
//
// The active track and thumb use the accent violet; the inactive track uses
// a subtle input border. If Theme is nil, SliderPainter falls back to the
// default Tasteful palette.
type SliderPainter struct {
	Theme *Theme
}

// resolveColors returns the SliderColorScheme derived from the painter's Theme.
func (p SliderPainter) resolveColors() slider.SliderColorScheme {
	if p.Theme == nil {
		return defaultSliderColors
	}
	c := p.Theme.Colors
	return slider.SliderColorScheme{
		ActiveTrack:   c.Accent,
		InactiveTrack: c.InputBorder,
		Thumb:         c.Accent,
		ThumbBorder:   c.Accent,
		FocusRing:     c.Accent.WithAlpha(0.7),
		DisabledTrack: c.Text.WithAlpha(0.12),
		DisabledThumb: c.Text.WithAlpha(0.38),
		MarkColor:     c.TextSecondary,
	}
}

// PaintSlider renders the slider.
func (p SliderPainter) PaintSlider(canvas widget.Canvas, ps slider.PaintState) {
	if ps.Bounds.IsEmpty() {
		return
	}

	hasScheme := ps.ColorScheme != (slider.SliderColorScheme{})
	colors := ps.ColorScheme
	if !hasScheme {
		colors = p.resolveColors()
	}

	if ps.Orientation == slider.Vertical {
		p.paintVertical(canvas, ps, colors)
	} else {
		p.paintHorizontal(canvas, ps, colors)
	}
}

func (p SliderPainter) paintHorizontal(canvas widget.Canvas, ps slider.PaintState, colors slider.SliderColorScheme) {
	bounds := ps.Bounds
	trackY := bounds.Min.Y + bounds.Height()/2
	trackLeft := bounds.Min.X + sliderThumbR
	trackRight := bounds.Max.X - sliderThumbR
	trackWidth := trackRight - trackLeft
	if trackWidth <= 0 {
		return
	}

	thumbX := trackLeft + ps.Progress*trackWidth
	trackRect := geometry.NewRect(trackLeft, trackY-sliderTrackHeight/2, trackWidth, sliderTrackHeight)

	inactiveColor := sliderInactiveTrack(ps, colors)
	canvas.DrawRoundRect(trackRect, inactiveColor, sliderTrackHeight/2)

	activeWidth := thumbX - trackLeft
	if activeWidth > 0 {
		activeColor := sliderActiveTrack(ps, colors)
		activeRect := geometry.NewRect(trackLeft, trackY-sliderTrackHeight/2, activeWidth, sliderTrackHeight)
		canvas.DrawRoundRect(activeRect, activeColor, sliderTrackHeight/2)
	}

	p.paintMarks(canvas, ps, colors, trackLeft, trackWidth, trackY)
	p.paintThumb(canvas, ps, colors, geometry.Pt(thumbX, trackY))
}

func (p SliderPainter) paintVertical(canvas widget.Canvas, ps slider.PaintState, colors slider.SliderColorScheme) {
	bounds := ps.Bounds
	trackX := bounds.Min.X + bounds.Width()/2
	trackTop := bounds.Min.Y + sliderThumbR
	trackBottom := bounds.Max.Y - sliderThumbR
	trackLen := trackBottom - trackTop
	if trackLen <= 0 {
		return
	}

	thumbY := trackBottom - ps.Progress*trackLen
	trackRect := geometry.NewRect(trackX-sliderTrackHeight/2, trackTop, sliderTrackHeight, trackLen)

	inactiveColor := sliderInactiveTrack(ps, colors)
	canvas.DrawRoundRect(trackRect, inactiveColor, sliderTrackHeight/2)

	activeLen := trackBottom - thumbY
	if activeLen > 0 {
		activeColor := sliderActiveTrack(ps, colors)
		activeRect := geometry.NewRect(trackX-sliderTrackHeight/2, thumbY, sliderTrackHeight, activeLen)
		canvas.DrawRoundRect(activeRect, activeColor, sliderTrackHeight/2)
	}

	p.paintThumb(canvas, ps, colors, geometry.Pt(trackX, thumbY))
}

func (p SliderPainter) paintThumb(canvas widget.Canvas, ps slider.PaintState, colors slider.SliderColorScheme, center geometry.Point) {
	thumbColor := sliderThumbColor(ps, colors)
	borderColor := sliderThumbBorder(ps, colors)

	canvas.DrawCircle(center, sliderThumbR, thumbColor)
	canvas.StrokeCircle(center, sliderThumbR, borderColor, sliderThumbBorderWidth)

	if ps.Focused && !ps.Disabled {
		canvas.StrokeCircle(center, sliderThumbR+sliderFocusRingOffset, colors.FocusRing, sliderFocusRingStrokeWidth)
	}
}

func (p SliderPainter) paintMarks(canvas widget.Canvas, ps slider.PaintState, colors slider.SliderColorScheme, trackLeft, trackWidth, trackY float32) {
	if len(ps.Marks) == 0 {
		return
	}
	rangeVal := ps.Max - ps.Min
	if rangeVal <= 0 {
		return
	}
	markColor := colors.MarkColor
	for _, m := range ps.Marks {
		progress := (m.Value - ps.Min) / rangeVal
		if progress < 0 || progress > 1 {
			continue
		}
		markX := trackLeft + progress*trackWidth
		top := geometry.Pt(markX, trackY+sliderTrackHeight/2+sliderMarkGap)
		bottom := geometry.Pt(markX, trackY+sliderTrackHeight/2+sliderMarkGap+sliderMarkLength)
		canvas.DrawLine(top, bottom, markColor, sliderMarkStrokeWidth)
	}
}

func sliderActiveTrack(ps slider.PaintState, colors slider.SliderColorScheme) widget.Color {
	if ps.Disabled {
		return colors.DisabledTrack
	}
	return colors.ActiveTrack
}

func sliderInactiveTrack(ps slider.PaintState, colors slider.SliderColorScheme) widget.Color {
	if ps.Disabled {
		return colors.DisabledTrack
	}
	return colors.InactiveTrack
}

func sliderThumbColor(ps slider.PaintState, colors slider.SliderColorScheme) widget.Color {
	if ps.Disabled {
		return colors.DisabledThumb
	}
	return applySliderState(colors.Thumb, ps.Hovered, ps.Dragging)
}

func sliderThumbBorder(ps slider.PaintState, colors slider.SliderColorScheme) widget.Color {
	if ps.Disabled {
		return colors.DisabledTrack
	}
	return colors.ThumbBorder
}

func applySliderState(base widget.Color, hovered, pressed bool) widget.Color {
	if pressed {
		return base.Lerp(widget.ColorBlack, sliderPressedDarkenFactor)
	}
	if hovered {
		return base.Lerp(widget.ColorWhite, sliderHoverLightenFactor)
	}
	return base
}

// Tasteful slider constants.
const (
	sliderTrackHeight      float32 = 4
	sliderThumbR           float32 = 10 // thumb circle radius (geometry, not a corner radius)
	sliderThumbBorderWidth float32 = 2

	sliderFocusRingOffset      float32 = 2
	sliderFocusRingStrokeWidth float32 = 2
	sliderHoverLightenFactor   float32 = 0.1
	sliderPressedDarkenFactor  float32 = 0.15

	sliderMarkGap         float32 = 2
	sliderMarkLength      float32 = 6
	sliderMarkStrokeWidth float32 = 1
)

// defaultSliderColors holds the default Tasteful color scheme for sliders.
var defaultSliderColors = slider.SliderColorScheme{
	ActiveTrack:   widget.Hex(0x6965DB),
	InactiveTrack: widget.RGBA(0, 0, 0, 0.18),
	Thumb:         widget.Hex(0x6965DB),
	ThumbBorder:   widget.Hex(0x6965DB),
	FocusRing:     widget.Hex(0x6965DB).WithAlpha(0.7),
	DisabledTrack: widget.RGBA(0.106, 0.106, 0.122, 0.12),
	DisabledThumb: widget.RGBA(0.106, 0.106, 0.122, 0.38),
	MarkColor:     widget.Hex(0x5C5C5C),
}

// SliderThumbRadius returns the thumb circle radius.
func (SliderPainter) SliderThumbRadius() float32 { return sliderThumbR }

// SliderTrackHeight returns the track bar height.
func (SliderPainter) SliderTrackHeight() float32 { return sliderTrackHeight }

// Compile-time checks.
var (
	_ slider.Painter       = SliderPainter{}
	_ slider.LayoutMetrics = SliderPainter{}
)
