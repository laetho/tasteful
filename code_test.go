package tasteful

import (
	"testing"

	"github.com/gogpu/ui/geometry"
)

// TestCodeGutterGap guards the line-number gutter: the number's right edge, plus
// the reserved gap, must never pass the x where the code text begins, so the
// numbers cannot touch the code.
func TestCodeGutterGap(t *testing.T) {
	c := &codeWidget{gutterW: 2*14*0.6 + codeGutterGap, lineH: 17.4}
	bounds := geometry.NewRect(0, 0, 200, 60)

	for _, y := range []float32{0, c.lineH, 2 * c.lineH} {
		numRight := c.numRect(bounds, y).Max.X
		if numRight+codeGutterGap > c.codeX(bounds) {
			t.Fatalf("number right edge %v + gap %v exceeds code x %v", numRight, codeGutterGap, c.codeX(bounds))
		}
	}
}

// TestCodeVariantsBuild exercises Code and CodeBare, ensuring both construct a
// block without panicking and that the new option path keeps the historical
// Code signature working.
func TestCodeVariantsBuild(t *testing.T) {
	theme := New()
	if Code("package main\n", "go", theme, 14) == nil {
		t.Fatal("Code returned nil")
	}
	if CodeBare("package main\n", "go", theme, 14) == nil {
		t.Fatal("CodeBare returned nil")
	}
	if CodeWith("package main\n", "go", theme, 14, CodeWithHeader(false)) == nil {
		t.Fatal("CodeWith header=false returned nil")
	}
}

// TestHighlightInConstruct verifies that Highlight reports, per line, whether it
// begins inside a multi-line comment or string. The editor uses this to decide
// whether it can re-highlight incrementally from a changed line.
func TestHighlightInConstruct(t *testing.T) {
	th := New()
	code := "package main\n" + // 0: root
		"// single comment\n" + // 1: root
		"/* multi\n" + // 2: root (opens)
		"   line */\n" + // 3: in construct
		"var x = `raw\n" + // 4: root (opens string)
		"string`\n" + // 5: in construct
		"func f() {}\n" // 6: root
	res := CodeHighlighter.Highlight(code, "go", th)
	want := []bool{false, false, false, true, false, true, false}
	if len(res.InConstruct) != len(want) {
		t.Fatalf("InConstruct len = %d, want %d", len(res.InConstruct), len(want))
	}
	for i, w := range want {
		if res.InConstruct[i] != w {
			t.Errorf("InConstruct[%d] = %v, want %v", i, res.InConstruct[i], w)
		}
	}
}
