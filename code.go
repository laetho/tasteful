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

// HighlightResult is the output of a [Highlighter]: the styled, per-line runs
// plus, for each line, whether it starts inside a multi-line construct (a
// comment or string that began on an earlier line). The latter lets an editor
// re-highlight incrementally from a changed line without starting the lexer in
// the wrong state.
type HighlightResult struct {
	Lines [][]Run
	// InConstruct[i] is true when line i begins inside a multi-line comment or
	// string, so a caller must re-highlight from the start of that construct
	// rather than from line i.
	InConstruct []bool
}

// Highlighter produces the styled, per-line code for a source block. The
// implementation maps language to token colors using the theme; returning nil
// lines renders the raw code.
type Highlighter interface {
	Highlight(code, lang string, theme *Theme) HighlightResult
}

// codeGutterGap is the horizontal gap between the line-number gutter and the
// code text, reserved so the numbers never touch the code.
const codeGutterGap float32 = 14

// CodeOption configures a code block built by [CodeWith].
type CodeOption func(*codeOptions)

type codeOptions struct {
	header bool
}

// CodeWithHeader controls whether the card header (language label and copy
// action) is rendered. The default is true.
func CodeWithHeader(v bool) CodeOption {
	return func(o *codeOptions) { o.header = v }
}

// ChromaHighlighter tokenizes code with chroma and maps each token type to the
// theme's colors.
type ChromaHighlighter struct{}

// Highlight implements Highlighter.
func (ChromaHighlighter) Highlight(code, lang string, theme *Theme) HighlightResult {
	fallback := HighlightResult{Lines: [][]Run{{Run{Text: code, Code: true, Color: theme.Colors.Text, HasColor: true}}}}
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
	var inConstruct []bool
	// construct is true while the line being built starts inside a multi-line
	// construct (a comment or string that began on an earlier line). It is set
	// for the continuation lines of a comment/string token whose value spans a
	// newline, and cleared when a line is not inside such a construct.
	construct := false
	for tok := iterator(); tok != chroma.EOF; tok = iterator() {
		val := tok.Value
		if strings.Contains(val, "\n") {
			// A token that spans a newline. For a comment/string token the lines
			// after the first are inside the construct; for any other token (e.g.
			// whitespace) the continuation lines are not.
			constructToken := tok.Type.InCategory(chroma.Comment) || tok.Type.InCategory(chroma.LiteralString)
			parts := strings.Split(val, "\n")
			for i, part := range parts {
				if i > 0 {
					lines = append(lines, cur)
					inConstruct = append(inConstruct, construct)
					cur = nil
					construct = constructToken
				}
				if part != "" {
					cur = append(cur, Run{Text: part, Code: true, Color: chromaTokenColor(tok.Type, theme.Colors), HasColor: true})
				}
			}
		} else if val != "" {
			cur = append(cur, Run{Text: val, Code: true, Color: chromaTokenColor(tok.Type, theme.Colors), HasColor: true})
			construct = false
		}
	}
	if len(cur) > 0 {
		lines = append(lines, cur)
		inConstruct = append(inConstruct, construct)
	}
	if len(lines) == 0 {
		lines = append(lines, nil)
		inConstruct = append(inConstruct, false)
	}
	return HighlightResult{Lines: lines, InConstruct: inConstruct}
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
	code    string
}

// Code builds a syntax-highlighted code block card: a header with the language
// and a copy action, and a body with a line-number gutter. The block is themed
// via the provided theme; a nil/invalid language renders as plain text.
//
// Code keeps its historical card-with-header behaviour; use [CodeWith] or
// [CodeBare] to render the body without the header.
func Code(code, lang string, theme *Theme, size float32) widget.Widget {
	return CodeWith(code, lang, theme, size, CodeWithHeader(true))
}

// CodeBare is [Code] without the card header (language label and copy action),
// for hosts that already show the title/language/copy outside the block.
func CodeBare(code, lang string, theme *Theme, size float32) widget.Widget {
	return CodeWith(code, lang, theme, size, CodeWithHeader(false))
}

// CodeWith builds a highlighted code block with the given options. The header
// (language label plus a copy action) is shown unless CodeWithHeader(false) is
// passed.
func CodeWith(code, lang string, theme *Theme, size float32, opts ...CodeOption) widget.Widget {
	opt := codeOptions{header: true}
	for _, o := range opts {
		o(&opt)
	}
	if lang == "" {
		lang = "code"
	}
	lines := CodeHighlighter.Highlight(code, lang, theme).Lines

	// Use the lexer's canonical language name for the header label.
	label := lang
	if lexer := lexers.Get(lang); lexer != nil {
		if name := lexer.Config().Name; name != "" {
			label = name
		}
	}

	c := &codeWidget{theme: theme, size: size, lines: lines, lineH: size * 1.45, code: code}
	c.SetVisible(true)
	c.SetEnabled(true)
	n := len(lines)
	digits := 1
	for n >= 10 {
		n /= 10
		digits++
	}
	c.gutterW = float32(digits)*size*0.6 + codeGutterGap

	children := []widget.Widget{}
	if opt.header {
		header := primitives.HBox(
			primitives.Text(strings.ToLower(label)).FontSize(12).Color(theme.Colors.TextSecondary),
			primitives.Expanded(primitives.Box()),
			newCodeCopy(theme, code),
		).PaddingXY(10, 6).Gap(8).Background(theme.Colors.SurfaceVariant)
		children = append(children, header)
	}
	body := primitives.Box(c).PaddingXY(12, 10).Background(theme.Colors.Surface)
	children = append(children, body)
	return primitives.Box(primitives.VBox(children...).Gap(0)).
		Rounded(10).BorderStyle(1, theme.Colors.InputBorder).Background(theme.Colors.Surface)
}

// numRect returns the rect a line number is drawn into. The number is
// right-aligned within gutterW-minus-gap so it never touches the code text.
func (c *codeWidget) numRect(bounds geometry.Rect, y float32) geometry.Rect {
	return geometry.NewRect(bounds.Min.X, y, c.gutterW-codeGutterGap, c.lineH)
}

// codeX is the x where the code text begins (after the gutter and its gap).
func (c *codeWidget) codeX(bounds geometry.Rect) float32 {
	return bounds.Min.X + c.gutterW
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
	codeX := c.codeX(bounds)
	for i, line := range c.lines {
		y := bounds.Min.Y + float32(i)*c.lineH
		if y >= bounds.Max.Y {
			break
		}
		num := strconv.Itoa(i + 1)
		canvas.DrawText(num, c.numRect(bounds, y), c.size, c.theme.Colors.TextSecondary, false, widget.TextAlignRight)
		x := codeX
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

// codeCopy is the clickable "copy" label in a code card header. Clicking it
// writes the code to the clipboard.
type codeCopy struct {
	widget.WidgetBase
	theme *Theme
	code  string
	hover bool
}

func newCodeCopy(theme *Theme, code string) *codeCopy {
	c := &codeCopy{theme: theme, code: code}
	c.SetVisible(true)
	c.SetEnabled(true)
	return c
}

func (c *codeCopy) Layout(_ widget.Context, constraints geometry.Constraints) geometry.Size {
	const size float32 = 12
	var w float32
	withMetrics(func(m widget.Canvas) { w = m.MeasureText("copy", size, false) })
	sz := constraints.Constrain(geometry.Sz(w, 16))
	c.SetBounds(geometry.FromPointSize(c.Position(), sz))
	return sz
}

func (c *codeCopy) Draw(_ widget.Context, canvas widget.Canvas) {
	b := c.Bounds()
	if b.IsEmpty() || !c.IsVisible() {
		return
	}
	col := c.theme.Colors.TextSecondary
	if c.hover {
		col = c.theme.Colors.Text
	}
	canvas.DrawText("copy", b, 12, col, false, widget.TextAlignLeft)
}

func (c *codeCopy) Event(_ widget.Context, e event.Event) bool {
	me, ok := e.(*event.MouseEvent)
	if !ok {
		return false
	}
	switch me.MouseType {
	case event.MouseEnter:
		c.hover = true
	case event.MouseLeave:
		c.hover = false
	case event.MouseRelease:
		if me.Button == event.ButtonLeft && c.Bounds().Contains(me.Position) {
			widget.ClipboardWrite(c.code)
			return true
		}
	}
	return false
}

func (c *codeCopy) Children() []widget.Widget { return nil }
