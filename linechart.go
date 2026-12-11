package tasteful

import (
	"strconv"

	"github.com/gogpu/ui/core/linechart"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// LineChartPainter renders line charts using the Tasteful design tokens.
//
// The chart background uses the surface color, grid lines use the divider
// color, and series lines use their own per-series colors. If Theme is nil,
// LineChartPainter falls back to the default Tasteful palette.
type LineChartPainter struct {
	Theme *Theme
}

// PaintChart renders the chart.
func (p LineChartPainter) PaintChart(canvas widget.Canvas, cs linechart.PaintState) {
	bounds := cs.Bounds
	if bounds.IsEmpty() {
		return
	}

	bg := cs.Background
	if bg == (widget.Color{}) {
		bg = p.backgroundColor()
	}
	canvas.DrawRect(bounds, bg)

	plotArea := cs.PlotArea
	if plotArea.IsEmpty() {
		plotArea = lineChartComputePlotArea(bounds, cs.ShowLabels)
	}
	if plotArea.Width() <= 0 || plotArea.Height() <= 0 {
		return
	}

	canvas.PushClip(bounds)
	defer canvas.PopClip()

	gridColor := cs.GridColor
	if gridColor == (widget.Color{}) {
		gridColor = p.gridColor()
	}

	if cs.ShowGrid {
		if len(cs.GridLines) > 0 {
			lineChartDrawPrecomputedGrid(canvas, plotArea, cs.GridLines, gridColor)
		} else {
			lineChartDrawGrid(canvas, plotArea, gridColor)
		}
	}

	if cs.ShowLabels {
		labelColor := p.labelColor()
		if len(cs.GridLines) > 0 {
			lineChartDrawPrecomputedLabels(canvas, bounds, cs.GridLines, labelColor)
		} else {
			lineChartDrawLabels(canvas, bounds, plotArea, cs, labelColor)
		}
	}

	if len(cs.SeriesLines) == len(cs.Series) {
		for i, series := range cs.Series {
			lineChartDrawPrecomputedSeries(canvas, cs.SeriesLines[i], series.Color)
		}
	} else {
		for _, series := range cs.Series {
			lineChartDrawSeriesLine(canvas, plotArea, series, cs)
		}
	}
}

func (p LineChartPainter) backgroundColor() widget.Color {
	if p.Theme == nil {
		return defaultLineChartBg
	}
	return p.Theme.Colors.Surface
}

func (p LineChartPainter) gridColor() widget.Color {
	if p.Theme == nil {
		return defaultLineChartGrid
	}
	return p.Theme.Colors.Divider
}

func (p LineChartPainter) labelColor() widget.Color {
	if p.Theme == nil {
		return defaultLineChartLabel
	}
	return p.Theme.Colors.TextSecondary
}

func lineChartComputePlotArea(bounds geometry.Rect, showLabels bool) geometry.Rect {
	if showLabels {
		return geometry.NewRect(bounds.Min.X+lineChartLabelAreaWidth, bounds.Min.Y, bounds.Width()-lineChartLabelAreaWidth, bounds.Height())
	}
	return bounds
}

func lineChartDrawGrid(canvas widget.Canvas, plotArea geometry.Rect, gridColor widget.Color) {
	for i := 0; i <= lineChartGridDivisions; i++ {
		t := float32(i) / float32(lineChartGridDivisions)
		y := plotArea.Max.Y - t*plotArea.Height()
		canvas.DrawLine(geometry.Pt(plotArea.Min.X, y), geometry.Pt(plotArea.Max.X, y), gridColor, lineChartGridLineWidth)
	}
}

func lineChartDrawLabels(canvas widget.Canvas, bounds geometry.Rect, plotArea geometry.Rect, cs linechart.PaintState, color widget.Color) {
	yRange := cs.YMax - cs.YMin
	for i := 0; i <= lineChartGridDivisions; i++ {
		t := float64(i) / float64(lineChartGridDivisions)
		value := cs.YMin + t*yRange
		y := plotArea.Max.Y - float32(t)*plotArea.Height()
		labelBounds := geometry.NewRect(bounds.Min.X, y-lineChartLabelFontSize/2, lineChartLabelAreaWidth-lineChartLabelPadding, lineChartLabelFontSize)
		canvas.DrawText(lineChartFormatLabel(value, cs.YMin, cs.YMax), labelBounds, lineChartLabelFontSize, color, false, widget.TextAlignLeft)
	}
}

func lineChartDrawSeriesLine(canvas widget.Canvas, plotArea geometry.Rect, s linechart.Series, cs linechart.PaintState) {
	pointCount := len(s.Points)
	if pointCount < 2 {
		return
	}
	yRange := cs.YMax - cs.YMin
	if yRange <= lineChartZeroThreshold && yRange >= -lineChartZeroThreshold {
		return
	}
	slots := cs.MaxPoints - 1
	if slots < 1 {
		slots = 1
	}
	xStep := plotArea.Width() / float32(slots)
	startX := plotArea.Max.X - float32(pointCount-1)*xStep
	for i := 1; i < pointCount; i++ {
		x1 := startX + float32(i-1)*xStep
		x2 := startX + float32(i)*xStep
		y1 := lineChartYForValue(s.Points[i-1].Value, plotArea, cs.YMin, yRange)
		y2 := lineChartYForValue(s.Points[i].Value, plotArea, cs.YMin, yRange)
		canvas.DrawLine(geometry.Pt(x1, y1), geometry.Pt(x2, y2), s.Color, lineChartLineWidth)
	}
}

func lineChartYForValue(value float64, plotArea geometry.Rect, yMin, yRange float64) float32 {
	t := (value - yMin) / yRange
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return plotArea.Max.Y - float32(t)*plotArea.Height()
}

func lineChartDrawPrecomputedGrid(canvas widget.Canvas, plotArea geometry.Rect, gridLines []linechart.GridLine, gridColor widget.Color) {
	for _, gl := range gridLines {
		canvas.DrawLine(geometry.Pt(plotArea.Min.X, gl.Y), geometry.Pt(plotArea.Max.X, gl.Y), gridColor, lineChartGridLineWidth)
	}
}

func lineChartDrawPrecomputedLabels(canvas widget.Canvas, bounds geometry.Rect, gridLines []linechart.GridLine, color widget.Color) {
	for _, gl := range gridLines {
		labelBounds := geometry.NewRect(bounds.Min.X, gl.Y-lineChartLabelFontSize/2, lineChartLabelAreaWidth-lineChartLabelPadding, lineChartLabelFontSize)
		canvas.DrawText(gl.Label, labelBounds, lineChartLabelFontSize, color, false, widget.TextAlignLeft)
	}
}

func lineChartDrawPrecomputedSeries(canvas widget.Canvas, points []geometry.Point, color widget.Color) {
	for i := 1; i < len(points); i++ {
		canvas.DrawLine(points[i-1], points[i], color, lineChartLineWidth)
	}
}

func lineChartFormatLabel(value, yMin, yMax float64) string {
	// Compact label: use one decimal place for small ranges, integers for large.
	abs := value
	if abs < 0 {
		abs = -abs
	}
	if abs >= 1000 {
		return strconv.FormatInt(int64(value), 10)
	}
	if abs >= 100 {
		return strconv.FormatFloat(value, 'f', 0, 64)
	}
	return strconv.FormatFloat(value, 'f', 1, 64)
}

// Tasteful linechart constants.
const (
	lineChartLabelAreaWidth float32 = 48
	lineChartLabelPadding   float32 = SpaceXS
	lineChartLabelFontSize  float32 = SizeHint
	lineChartGridDivisions  int     = 4
	lineChartGridLineWidth  float32 = 1
	lineChartLineWidth      float32 = 2
	lineChartZeroThreshold  float64 = 1e-9
)

// defaultLineChart colors (fallback when Theme is nil).
var (
	defaultLineChartBg    = widget.Hex(0xFFFFFF)
	defaultLineChartGrid  = widget.RGBA(0, 0, 0, 0.12)
	defaultLineChartLabel = widget.Hex(0x5C5C5C)
)

// Compile-time check.
var _ linechart.Painter = LineChartPainter{}
