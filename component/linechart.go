package component

import (
	"github.com/gogpu/ui/core/linechart"

	"github.com/laetho/tasteful/theme"
)

// LineChart creates a line chart styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful LineChartPainter is installed as the default; a PainterOpt in
// opts overrides it.
func LineChart(theme *tasteful.Theme, opts ...linechart.Option) *linechart.Widget {
	painter := tasteful.LineChartPainter{Theme: theme}
	opts = append([]linechart.Option{linechart.PainterOpt(painter)}, opts...)
	return linechart.New(opts...)
}
