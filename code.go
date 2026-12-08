package tasteful

import (
	"strconv"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

// CodeHighlighter is the syntax highlighter used by [Code]. It is a package
// variable so a caller can substitute a different tokenizer; the default is the
// chroma-backed [ChromaHighlighter].
var CodeHighlighter Highlighter = ChromaHighlighter{}

// Highlighter produces the styled, per-line code for a source block. The
// implementation maps language to token colors using the theme; returning nil
// lines renders the raw code.
type Highlighter interface {
	Highlight(code, lang string, theme *Theme) [][]Run
}

// ChromaHighlighter tokenizes code with chroma and maps each token type to the
// theme's colors.
type ChromaHighlighter struct{}

// Highlight implements Highlighter.
func (ChromaHighlighter) Highlight(code, lang string, theme *Theme) [][]Run {
	fallback := [][]Run{{Run{Text: code, Code: true, Color: theme.Colors.Text, HasColor: true}}}
	lexer := lexers.Get(lang)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)
	iterator, err := lexer.Tokenise(nil, code)
	if err != nil {
		return fallback
	}
	var lines [][]Run
	var cur []Run
	for tok := iterator(); tok != chroma.EOF; tok = iterator() {
		val := tok.Value
		if strings.Contains(val, "\n") {
			parts := strings.Split(val, "\n")
			for i, part := range parts {
				if i > 0 {
					lines = append(lines, cur)
					cur = nil
				}
				if part != "" {
					cur = append(cur, Run{Text: part, Code: true, Color: chromaTokenColor(tok.Type, theme.Colors), HasColor: true})
				}
			}
		} else if val != "" {
			cur = append(cur, Run{Text: val, Code: true, Color: chromaTokenColor(tok.Type, theme.Colors), HasColor: true})
		}
	}
	if len(cur) > 0 {
		lines = append(lines, cur)
	}
	if len(lines) == 0 {
		lines = append(lines, nil)
	}
	return lines
}

// chromaTokenColor maps a chroma token type to a theme color. The palette is
// limited (no green/blue/yellow), so tokens are mapped to the existing accent
// and text colors.
func chromaTokenColor(t chroma.TokenType, cs ColorScheme) widget.Color {
	switch {
	case t.InCategory(chroma.Keyword):
		return cs.AccentStrong
	case t.InCategory(chroma.String):
		return cs.Accent
	case t.InCategory(chroma.Comment):
		return cs.TextSecondary
	case t.InCategory(chroma.Number):
		return cs.AccentStrong
	case t.InCategory(chroma.Name):
		return cs.AccentStrong
	default:
		return cs.Text
	}
}

// codeWidget draws highlighted code with a line-number gutter.
type codeWidget struct {
	widget.WidgetBase
	theme   *Theme
	size    float32
	lines   [][]Run
	lineH   float32
	gutterW float32
}

// Code builds a syntax-highlighted code block card: a header with the language
// and a copy label, and a body with a line-number gutter. The block is themed
// via the provided theme; a nil/invalid language renders as plain text.
func Code(code, lang string, theme *Theme, size float32) widget.Widget {
	if lang == "" {
		lang = "code"
	}
	lines := CodeHighlighter.Highlight(code, lang, theme)

	// Use the lexer's canonical language name for the header label.
	label := lang
	if lexer := lexers.Get(lang); lexer != nil {
		if name := lexer.Config().Name; name != "" {
			label = name
		}
	}

	c := &codeWidget{theme: theme, size: size, lines: lines, lineH: size * 1.45}
	c.SetVisible(true)
	c.SetEnabled(true)
	n := len(lines)
	digits := 1
	for n >= 10 {
		n /= 10
		digits++
	}
	c.gutterW = float32(digits)*size*0.6 + 14

	header := primitives.HBox(
		primitives.Text(strings.ToLower(label)).FontSize(12).Color(theme.Colors.TextSecondary),
		primitives.Expanded(primitives.Box()),
		primitives.Text("copy").FontSize(12).Color(theme.Colors.TextSecondary),
	).PaddingXY(10, 6).Gap(8).Background(theme.Colors.SurfaceVariant)
	body := primitives.Box(c).PaddingXY(12, 10).Background(theme.Colors.Surface)
	return primitives.Box(primitives.VBox(header, body).Gap(0)).
		Rounded(10).BorderStyle(1, theme.Colors.InputBorder).Background(theme.Colors.Surface)
}

func (c *codeWidget) Layout(_ widget.Context, constraints geometry.Constraints) geometry.Size {
	var width float32
	withMetrics(func(metrics widget.Canvas) {
		for _, line := range c.lines {
			var lw float32
			for _, run := range line {
				lw += metrics.MeasureText(run.Text, c.size, false)
			}
			if lw > width {
				width = lw
			}
		}
	})
	width += c.gutterW
	size := constraints.Constrain(geometry.Sz(width, float32(len(c.lines))*c.lineH))
	c.SetBounds(geometry.FromPointSize(c.Position(), size))
	return size
}

func (c *codeWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	bounds := c.Bounds()
	if bounds.IsEmpty() || !c.IsVisible() {
		return
	}
	canvas.PushClip(bounds)
	defer canvas.PopClip()
	var metrics widget.Canvas
	withMetrics(func(m widget.Canvas) { metrics = m })
	for i, line := range c.lines {
		y := bounds.Min.Y + float32(i)*c.lineH
		if y >= bounds.Max.Y {
			break
		}
		num := strconv.Itoa(i + 1)
		canvas.DrawText(num, geometry.NewRect(bounds.Min.X, y, c.gutterW, c.lineH), c.size, c.theme.Colors.TextSecondary, false, widget.TextAlignRight)
		x := bounds.Min.X + c.gutterW
		for _, run := range line {
			w := metrics.MeasureText(run.Text, c.size, false)
			canvas.DrawText(run.Text, geometry.NewRect(x, y, w, c.lineH), c.size, run.Color, false, widget.TextAlignLeft)
			x += w
		}
	}
}

func (c *codeWidget) Event(ctx widget.Context, e event.Event) bool {
	return false
}
