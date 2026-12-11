package component

import (
	"strings"
	"sync"

	"github.com/gogpu/gg"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/render"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// EyebrowOption configures an [Eyebrow].
type EyebrowOption func(*eyebrowWidget)

// EyebrowColor overrides the label colour (default: TextSecondary).
func EyebrowColor(c widget.Color) EyebrowOption {
	return func(e *eyebrowWidget) { e.color = c }
}

// EyebrowSize overrides the font size (default: tasteful.SizeEyebrow).
func EyebrowSize(v float32) EyebrowOption {
	return func(e *eyebrowWidget) { e.size = v }
}

// Eyebrow renders a small uppercase section label with the letter spacing
// the design language uses for panel eyebrows (10px, weight 600, 0.4px tracking).
//
//	component.Eyebrow(theme, "Appearance")
//
// Letter spacing is drawn glyph by glyph because the gogpu/ui canvas has no
// tracking option of its own.
func Eyebrow(theme *tasteful.Theme, label string, opts ...EyebrowOption) widget.Widget {
	e := &eyebrowWidget{
		text:  strings.ToUpper(strings.TrimSpace(label)),
		color: colorsOf(theme).TextSecondary,
		size:  theme.FontSize(tasteful.SizeEyebrow),
	}
	for _, opt := range opts {
		opt(e)
	}
	e.measure = primitives.Text(e.text).FontSize(e.size).Bold()
	return e
}

// eyebrowWidget draws tracked uppercase text.
type eyebrowWidget struct {
	widget.WidgetBase

	text    string
	color   widget.Color
	size    float32
	measure *primitives.TextWidget
}

// Layout measures the tracked glyph advance. It ignores the font's kerning so
// the tracking is uniform (letter-spacing overrides kerning, as in CSS), and
// returns the sum of every glyph's advance plus the tracking between them.
func (e *eyebrowWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := e.measure.Layout(ctx, c)
	_, total := eyebrowGlyphs(e.text, e.size)
	size.Width = total
	return c.Constrain(size)
}

// Draw paints each glyph at a cumulative per-glyph advance plus a fixed
// tracking after every glyph but the last. Positioning from single-glyph
// advances (rather than the compositor's kerned prefix width) keeps the gaps
// even: the kerned advance makes certain letter pairs drift ("SYNC ST ATE").
func (e *eyebrowWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	b := e.Bounds()
	runes := []rune(e.text)
	x := float32(0)
	for _, r := range runes {
		glyph := string(r)
		w := canvas.MeasureText(glyph, e.size, true)
		canvas.DrawText(glyph, geometry.NewRect(b.Min.X+x, b.Min.Y, w, b.Height()),
			e.size, e.color, true, widget.TextAlignLeft)
		x += w + tasteful.EyebrowTracking
	}
}

// Event does not consume input.
func (e *eyebrowWidget) Event(widget.Context, event.Event) bool { return false }

// eyebrowMeasure is the reusable measurement canvas for eyebrow glyphs.
var eyebrowMeasure struct {
	sync.Mutex
	canvas widget.Canvas
}

func withEyebrowMetrics(fn func(widget.Canvas)) {
	eyebrowMeasure.Lock()
	defer eyebrowMeasure.Unlock()
	if eyebrowMeasure.canvas == nil {
		eyebrowMeasure.canvas = render.NewCanvas(gg.NewContext(1, 1), 1, 1)
	}
	fn(eyebrowMeasure.canvas)
}

// eyebrowGlyphs returns the x offset of each glyph (relative to the left edge)
// and the total tracked width. It sums single-glyph advances with a fixed
// tracking between them, so the gaps stay even regardless of the font's
// kerning pairs.
func eyebrowGlyphs(text string, size float32) (positions []float32, total float32) {
	runes := []rune(text)
	if len(runes) == 0 {
		return nil, 0
	}
	var m widget.Canvas
	withEyebrowMetrics(func(c widget.Canvas) { m = c })
	positions = make([]float32, len(runes))
	x := float32(0)
	for i, r := range runes {
		positions[i] = x
		x += m.MeasureText(string(r), size, true) + tasteful.EyebrowTracking
	}
	total = x - tasteful.EyebrowTracking
	return positions, total
}
