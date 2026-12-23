package tasteful

import (
	"image"
	"strings"
	"testing"

	"github.com/gogpu/ui/geometry"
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

func TestRichTextLayoutCache(t *testing.T) {
	text := strings.Repeat("The quick brown fox jumps over the lazy dog. ", 20)
	r := RichText([]Run{{Text: text, HasColor: true}}, New(), BodySize, false).(*richText)
	ctx := widget.NewContext()

	// First layout at 400px computes and caches.
	size1 := r.Layout(ctx, geometry.Loose(geometry.Sz(400, 100000)))
	if !r.cacheValid {
		t.Fatal("first layout did not populate the cache")
	}
	lines1 := r.lines

	// Same width again must hit the cache and return the identical size/lines.
	size2 := r.Layout(ctx, geometry.Loose(geometry.Sz(400, 100000)))
	if size2 != size1 {
		t.Errorf("cached size = %v, want %v", size2, size1)
	}
	if len(r.lines) != len(lines1) {
		t.Errorf("cached line count = %d, want %d", len(r.lines), len(lines1))
	}
	for i := range lines1 {
		if lineText(r.lines[i]) != lineText(lines1[i]) {
			t.Errorf("cached line %d = %q, want %q", i, lineText(r.lines[i]), lineText(lines1[i]))
		}
	}

	// A different width must invalidate the cache and recompute.
	size3 := r.Layout(ctx, geometry.Loose(geometry.Sz(180, 100000)))
	if size3 == size1 {
		t.Errorf("narrow layout size %v should differ from wide %v", size3, size1)
	}
	if size3.Height <= size1.Height {
		t.Errorf("narrow height %v should exceed wide height %v (more wrapping)", size3.Height, size1.Height)
	}
	// The cache now reflects the narrow width.
	if !r.cacheValid || r.cacheWidth != 180 {
		t.Errorf("cache not updated to narrow width: valid=%v width=%v", r.cacheValid, r.cacheWidth)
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
