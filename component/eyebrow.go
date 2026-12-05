package component

import (
	"strings"

	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful/theme"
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
		size:  tasteful.SizeEyebrow,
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

// Layout measures the label plus the tracking after every glyph but the last.
func (e *eyebrowWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := e.measure.Layout(ctx, c)
	if n := len([]rune(e.text)); n > 1 {
		size.Width += tasteful.EyebrowTracking * float32(n-1)
	}
	return c.Constrain(size)
}

// Draw paints each glyph with the configured tracking.
func (e *eyebrowWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	b := e.Bounds()
	x := b.Min.X
	for _, r := range e.text {
		glyph := string(r)
		w := canvas.MeasureText(glyph, e.size, true)
		canvas.DrawText(glyph, geometry.NewRect(x, b.Min.Y, w, b.Height()),
			e.size, e.color, true, widget.TextAlignLeft)
		x += w + tasteful.EyebrowTracking
	}
}

// Event does not consume input.
func (e *eyebrowWidget) Event(widget.Context, event.Event) bool { return false }
