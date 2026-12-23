package tasteful

import (
	"strings"
	"unicode"

	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// Run is one styled inline text segment. Markdown inline emphasis (bold,
// italic, code, links) is flattened into these so a piece of text can be drawn
// span-by-span with its own style, since the gogpu canvas only draws a single
// color/bold per DrawText call.
type Run struct {
	Text     string
	Bold     bool
	Italic   bool
	Code     bool
	Link     bool
	Color    widget.Color
	HasColor bool
}

// richText draws styled runs with word wrapping, drawing each run with its own
// color and weight.
type richText struct {
	widget.WidgetBase
	runs  []Run
	theme *Theme
	size  float32
	bold  bool // forces every run bold (used for headings)
	lines [][]Run
	lineH float32

	// layout cache: the wrapped lines and size for the last maxWidth, so a
	// repaint that lays out with the same width does not re-wrap and re-measure
	// the runs. runs/size/bold are immutable after construction, so maxWidth is
	// the only input that varies between layouts.
	cacheWidth float32
	cacheLines [][]Run
	cacheSize  geometry.Size
	cacheValid bool
}

// RichText builds a richtext widget from inline runs. When bold is true, every
// run is drawn bold (used for headings).
func RichText(runs []Run, theme *Theme, size float32, bold bool) widget.Widget {
	r := &richText{runs: runs, theme: theme, size: size, bold: bold, lineH: size * 1.45}
	r.SetVisible(true)
	r.SetEnabled(true)
	return r
}

func (r *richText) runBold(run Run) bool { return r.bold || run.Bold }

func (r *richText) runColor(run Run) widget.Color {
	if run.HasColor {
		return run.Color
	}
	c := r.colors()
	switch {
	case run.Code, run.Link:
		return c.Accent
	case run.Italic:
		return c.TextSecondary
	default:
		return c.Text
	}
}

// colors returns the theme colours, falling back to the light palette when
// the theme is nil.
func (r *richText) colors() ColorScheme {
	if r.theme == nil {
		return Light()
	}
	return r.theme.Colors
}

func (r *richText) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	maxW := c.MaxWidth
	if r.cacheValid && r.cacheWidth == maxW {
		r.lines = r.cacheLines
		size := r.cacheSize
		r.SetBounds(geometry.FromPointSize(r.Position(), size))
		return size
	}
	var width float32
	var lines [][]Run
	withMetrics(func(metrics widget.Canvas) {
		measure := func(s string, bold bool) float32 { return metrics.MeasureText(s, r.size, bold) }
		lines = r.wrapWords(tokenizeRuns(r.runs), maxW, measure)
		for _, line := range lines {
			var lw float32
			for _, run := range line {
				lw += measure(run.Text, r.runBold(run))
			}
			if lw > width {
				width = lw
			}
		}
	})
	size := c.Constrain(geometry.Sz(width, float32(len(lines))*r.lineH))
	r.lines = lines
	r.cacheLines = lines
	r.cacheWidth = maxW
	r.cacheSize = size
	r.cacheValid = true
	r.SetBounds(geometry.FromPointSize(r.Position(), size))
	return size
}

func (r *richText) Draw(_ widget.Context, canvas widget.Canvas) {
	bounds := r.Bounds()
	if bounds.IsEmpty() || !r.IsVisible() {
		return
	}
	canvas.PushClip(bounds)
	defer canvas.PopClip()
	var metrics widget.Canvas
	withMetrics(func(m widget.Canvas) { metrics = m })
	measure := func(s string, bold bool) float32 { return metrics.MeasureText(s, r.size, bold) }
	for i, line := range r.lines {
		y := bounds.Min.Y + float32(i)*r.lineH
		if y >= bounds.Max.Y {
			break
		}
		x := bounds.Min.X
		for _, run := range line {
			w := measure(run.Text, r.runBold(run))
			if run.Code {
				canvas.DrawRect(geometry.NewRect(x, y, w, r.lineH), r.colors().SurfaceVariant)
			}
			canvas.DrawText(run.Text, geometry.NewRect(x, y, w, r.lineH), r.size, r.runColor(run), r.runBold(run), widget.TextAlignLeft)
			x += w
		}
	}
}

func (r *richText) Event(ctx widget.Context, e event.Event) bool {
	return false
}

// tokenizeRuns splits each run into word and whitespace tokens, preserving the
// run's style, so wrapping can break at word boundaries across runs. A newline
// becomes its own token and forces a line break.
func tokenizeRuns(runs []Run) []Run {
	var tokens []Run
	for _, r := range runs {
		styled := func(text string) Run {
			t := r
			t.Text = text
			return t
		}
		var word, space strings.Builder
		flushWord := func() {
			if word.Len() > 0 {
				tokens = append(tokens, styled(word.String()))
				word.Reset()
			}
		}
		flushSpace := func() {
			if space.Len() > 0 {
				tokens = append(tokens, styled(space.String()))
				space.Reset()
			}
		}
		for _, ch := range r.Text {
			switch {
			case ch == '\n':
				flushWord()
				space.Reset() // trailing spaces before a break are dropped
				tokens = append(tokens, styled("\n"))
			case unicode.IsSpace(ch):
				flushWord()
				space.WriteRune(ch)
			default:
				flushSpace()
				word.WriteRune(ch)
			}
		}
		flushWord()
		flushSpace()
	}
	return tokens
}

func isSpacesRunText(s string) bool {
	for _, ch := range s {
		if !unicode.IsSpace(ch) {
			return false
		}
	}
	return true
}

// wrapWords wraps word/space tokens into lines that fit maxWidth, breaking at
// word boundaries and splitting any single token wider than maxWidth.
func (r *richText) wrapWords(tokens []Run, maxWidth float32, measure func(string, bool) float32) [][]Run {
	var lines [][]Run
	var cur []Run
	var curW float32
	for _, tok := range tokens {
		if tok.Text == "\n" {
			// Hard break: end the current line, keeping blank lines.
			lines = append(lines, cur)
			cur = nil
			curW = 0
			continue
		}
		if isSpacesRunText(tok.Text) {
			// Trim leading spaces; drop a trailing space that would overflow.
			if len(cur) == 0 {
				continue
			}
			w := measure(tok.Text, r.runBold(tok))
			if curW+w <= maxWidth {
				cur = append(cur, tok)
				curW += w
			}
			continue
		}
		w := measure(tok.Text, r.runBold(tok))
		if curW+w > maxWidth && len(cur) > 0 {
			lines = append(lines, cur)
			cur = nil
			curW = 0
		}
		if w > maxWidth {
			for _, piece := range r.splitToken(tok, maxWidth, measure) {
				cur = append(cur, piece)
				curW += measure(piece.Text, r.runBold(piece))
				if curW >= maxWidth {
					lines = append(lines, cur)
					cur = nil
					curW = 0
				}
			}
		} else {
			cur = append(cur, tok)
			curW += w
		}
	}
	if len(cur) > 0 {
		lines = append(lines, cur)
	}
	return lines
}

// splitToken splits a single token (a word) that is wider than maxWidth into
// pieces that each fit, preserving the token's style.
func (r *richText) splitToken(tok Run, maxWidth float32, measure func(string, bool) float32) []Run {
	runes := []rune(tok.Text)
	var pieces []Run
	for len(runes) > 0 {
		n := fitTextRunes(runes, maxWidth, func(s string) float32 { return measure(s, r.runBold(tok)) })
		if n <= 0 {
			n = 1
		}
		piece := tok
		piece.Text = string(runes[:n])
		pieces = append(pieces, piece)
		runes = runes[n:]
	}
	return pieces
}
