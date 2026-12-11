package tasteful

import (
	"image"
	"strings"
	"testing"

	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/widget"
)

// testMeasure returns a measure function backed by the same measurement
// canvas the draw path uses, so tests agree with what is rendered.
func testMeasure(size float32) func(string, bool) float32 {
	var m widget.Canvas
	withMetrics(func(c widget.Canvas) { m = c })
	return func(s string, bold bool) float32 { return m.MeasureText(s, size, bold) }
}

func TestRichTextTokensKeepColorAfterWrap(t *testing.T) {
	red := widget.Hex(0xFF3B30)
	r := RichText([]Run{{Text: "hello luminous world", Color: red, HasColor: true}}, New(), BodySize, false).(*richText)

	measure := testMeasure(BodySize)
	tokens := tokenizeRuns(r.runs)
	lines := r.wrapWords(tokens, 400, measure)

	var sawWord bool
	for _, line := range lines {
		for _, run := range line {
			if strings.TrimSpace(run.Text) == "" {
				continue
			}
			sawWord = true
			if !run.HasColor {
				t.Fatalf("word %q lost HasColor after wrapping", run.Text)
			}
			if run.Text != "hello" && run.Text != "luminous" && run.Text != "world" {
				t.Fatalf("unexpected token %q", run.Text)
			}
		}
	}
	if !sawWord {
		t.Fatal("no words produced")
	}
}

func TestRichTextNewlineBreaksKeepBlankLines(t *testing.T) {
	r := RichText([]Run{{Text: "abc\ndef\n\nghi"}}, New(), BodySize, false).(*richText)
	lines := r.wrapWords(tokenizeRuns(r.runs), 400, testMeasure(BodySize))

	if len(lines) != 4 {
		t.Fatalf("lines = %d, want 4 (abc, def, blank, ghi)", len(lines))
	}
	if got := lineText(lines[0]); got != "abc" {
		t.Errorf("line 0 = %q, want abc", got)
	}
	if got := lineText(lines[1]); got != "def" {
		t.Errorf("line 1 = %q, want def", got)
	}
	if len(lines[2]) != 0 {
		t.Errorf("line 2 = %q, want a blank line", lineText(lines[2]))
	}
	if got := lineText(lines[3]); got != "ghi" {
		t.Errorf("line 3 = %q, want ghi", got)
	}
}

func TestRichTextLongWordSplits(t *testing.T) {
	word := "supercalifragilisticexpialidocious"
	r := RichText([]Run{{Text: word}}, New(), BodySize, false).(*richText)

	lines := r.wrapWords(tokenizeRuns(r.runs), 40, testMeasure(BodySize))
	if len(lines) < 2 {
		t.Fatalf("long word did not split: %d line(s)", len(lines))
	}

	var joined strings.Builder
	for _, line := range lines {
		for _, run := range line {
			joined.WriteString(run.Text)
		}
	}
	if joined.String() != word {
		t.Errorf("split pieces do not reconstruct the word: %q", joined.String())
	}
}

func TestRichTextNilThemeDoesNotPanic(t *testing.T) {
	r := RichText([]Run{{Text: "A paragraph with a nil theme."}}, nil, BodySize, false)
	rd := offscreen.NewRenderer(400, 200)
	rd.Render(r)
	if isBlankImage(rd.Image()) {
		t.Error("nil-theme richtext rendered blank")
	}
}

// lineText joins a line's run texts for assertions.
func lineText(line []Run) string {
	var b strings.Builder
	for _, run := range line {
		b.WriteString(run.Text)
	}
	return b.String()
}

// isBlankImage reports whether the image is entirely transparent.
func isBlankImage(img *image.RGBA) bool {
	if img == nil {
		return true
	}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				return false
			}
		}
	}
	return true
}
