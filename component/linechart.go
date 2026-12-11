package component

import (
	"github.com/gogpu/ui/core/linechart"

	"github.com/laetho/tasteful"
)

// LineChart creates a line chart styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful LineChartPainter is installed as the default; a PainterOpt in
// opts overrides it. The chart background and grid take the theme's surface
// and divider colours (the core chart otherwise pre-fills a near-black
// background that the painter cannot tell apart from a caller's choice);
// BackgroundColor and GridColor in opts override them.
func LineChart(theme *tasteful.Theme, opts ...linechart.Option) *linechart.Widget {
	c := colorsOf(theme)
	painter := tasteful.LineChartPainter{Theme: theme}
	opts = append([]linechart.Option{
		linechart.PainterOpt(painter),
		linechart.BackgroundColor(c.Surface),
		linechart.GridColor(c.Divider),
	}, opts...)
	return linechart.New(opts...)
}
