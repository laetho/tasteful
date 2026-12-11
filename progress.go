package tasteful

import (
	"math"

	"github.com/gogpu/ui/core/progress"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// ProgressPainter renders circular progress indicators using the Tasteful
// design tokens. The progress arc uses the accent violet and the track uses
// a subtle surface tint.
//
// If Theme is nil, ProgressPainter falls back to the default Tasteful palette.
type ProgressPainter struct {
	Theme *Theme // nil uses the default Tasteful fallback
}

// resolveColors returns the ProgressColorScheme derived from the painter's Theme.
// If Theme is nil, it returns the default Tasteful color scheme.
func (p ProgressPainter) resolveColors() progress.ProgressColorScheme {
	if p.Theme == nil {
		return defaultProgressColors
	}
	c := p.Theme.Colors
	return progress.ProgressColorScheme{
		Indicator:         c.Accent,
		Track:             c.Text.WithAlpha(progressTrackAlpha),
		Label:             c.Text,
		DisabledIndicator: c.Text.WithAlpha(OpacityDisabledFg),
		DisabledTrack:     c.Text.WithAlpha(OpacityDisabledBg),
	}
}

// PaintProgress renders the circular progress indicator.
func (p ProgressPainter) PaintProgress(canvas widget.Canvas, ps progress.PaintState) {
	if ps.Bounds.IsEmpty() {
		return
	}

	colors := ps.ColorScheme
	if colors == (progress.ProgressColorScheme{}) {
		colors = p.resolveColors()
	}

	center := ps.Center
	radius := ps.Radius
	if radius <= 0 {
		center, radius = progress.ComputeCenterRadius(ps)
		if radius <= 0 {
			return
		}
	}

	if ps.Indeterminate {
		p.paintIndeterminate(canvas, ps, center, radius, colors)
	} else {
		p.paintDeterminate(canvas, ps, center, radius, colors)
	}
}

// paintDeterminate draws a track circle and a progress arc.
func (p ProgressPainter) paintDeterminate(canvas widget.Canvas, ps progress.PaintState, center geometry.Point, radius float32, colors progress.ProgressColorScheme) {
	trackColor := colors.Track
	indicatorColor := colors.Indicator
	labelColor := colors.Label
	if ps.Disabled {
		trackColor = colors.DisabledTrack
		indicatorColor = colors.DisabledIndicator
	}

	// Draw track circle (full 360 degrees).
	canvas.StrokeCircle(center, radius, trackColor, ps.StrokeWidth)

	// Draw progress arc (0 to value*360 degrees, starting from top).
	if ps.Value > 0 {
		startAngle := -math.Pi / 2
		sweepAngle := ps.Value * 2 * math.Pi
		drawArc(canvas, center, radius, startAngle, sweepAngle, indicatorColor, ps.StrokeWidth, widget.LineCapButt)
	}

	// Draw label centered if enabled.
	if ps.ShowLabel && ps.Label != "" {
		labelSize := ps.Diameter
		labelBounds := geometry.NewRect(
			center.X-labelSize/2,
			center.Y-labelSize/2,
			labelSize,
			labelSize,
		)
		canvas.DrawText(ps.Label, labelBounds, progressFontSize, labelColor, false, widget.TextAlignCenter)
	}
}

// paintIndeterminate draws a variable-length rotating arc.
func (p ProgressPainter) paintIndeterminate(canvas widget.Canvas, ps progress.PaintState, center geometry.Point, radius float32, colors progress.ProgressColorScheme) {
	trackColor := colors.Track
	indicatorColor := colors.Indicator
	if ps.Disabled {
		trackColor = colors.DisabledTrack
		indicatorColor = colors.DisabledIndicator
	}

	// Draw track circle.
	canvas.StrokeCircle(center, radius, trackColor, ps.StrokeWidth)

	arcStart := ps.ArcStartAngle
	arcSweep := ps.ArcSweepAngle
	if arcSweep == 0 {
		arcStart, arcSweep = progress.ComputeArcAngles(ps.AnimationPhase, ps.Rotation)
	}

	drawArc(canvas, center, radius, arcStart, arcSweep, indicatorColor, ps.StrokeWidth, widget.LineCapRound)
}

// drawArc draws an arc with the specified line cap, falling back to StrokeArc.
func drawArc(canvas widget.Canvas, center geometry.Point, radius float32,
	startAngle, sweepAngle float64, color widget.Color, strokeWidth float32, lineCap widget.LineCap) {
	if s, ok := canvas.(widget.ArcStroker); ok {
		s.StrokeArcStyled(center, radius, startAngle, sweepAngle, color, strokeWidth, lineCap)
		return
	}
	canvas.StrokeArc(center, radius, startAngle, sweepAngle, color, strokeWidth)
}

// defaultProgressColors holds the default Tasteful color scheme for progress.
var defaultProgressColors = progress.ProgressColorScheme{
	Indicator:         widget.Hex(0x6965DB), // accent
	Track:             widget.Hex(0xF4F4F8), // control-bg
	Label:             widget.Hex(0x1B1B1F), // text
	DisabledIndicator: widget.RGBA(0.106, 0.106, 0.122, 0.38),
	DisabledTrack:     widget.RGBA(0.106, 0.106, 0.122, 0.12),
}

// progressFontSize is the label font size and progressTrackAlpha the track tint.
const (
	progressFontSize   float32 = SizeEyebrow
	progressTrackAlpha float32 = 0.40 // progress track tint
)

// Compile-time check.
var _ progress.Painter = ProgressPainter{}
