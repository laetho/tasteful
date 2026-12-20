package component

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

func TestParseUnifiedDiffModifyTwoHunks(t *testing.T) {
	patch := `diff --git a/main.go b/main.go
index 1111111..2222222 100644
--- a/main.go
+++ b/main.go
@@ -1,3 +1,3 @@
-foo
+bar
 baz
 qux
@@ -10,2 +10,3 @@
 old line
+new line
 context
`
	files := ParseUnifiedDiff(patch)
	if len(files) != 1 {
		t.Fatalf("got %d files, want 1", len(files))
	}
	f := files[0]
	if f.Change != "M" {
		t.Errorf("Change = %q, want M", f.Change)
	}
	if f.OldPath != "main.go" || f.NewPath != "main.go" {
		t.Errorf("paths = %q/%q, want main.go/main.go", f.OldPath, f.NewPath)
	}
	if f.Added != 2 || f.Removed != 1 {
		t.Errorf("Added/Removed = %d/%d, want 2/1", f.Added, f.Removed)
	}
	if len(f.Hunks) != 2 {
		t.Fatalf("got %d hunks, want 2", len(f.Hunks))
	}
	h := f.Hunks[0]
	if h.OldStart != 1 || h.OldLines != 3 || h.NewStart != 1 || h.NewLines != 3 {
		t.Errorf("hunk1 = -%d,%d +%d,%d, want -1,3 +1,3", h.OldStart, h.OldLines, h.NewStart, h.NewLines)
	}
	if len(h.Lines) != 4 {
		t.Fatalf("hunk1 lines = %d, want 4", len(h.Lines))
	}
	if got := h.Lines[0]; got.Kind != '-' || got.Old != 1 || got.New != 0 {
		t.Errorf("line0 = (%q old=%d new=%d), want '-' 1 0", got.Kind, got.Old, got.New)
	}
	if got := h.Lines[1]; got.Kind != '+' || got.Old != 0 || got.New != 1 {
		t.Errorf("line1 = (%q old=%d new=%d), want '+' 0 1", got.Kind, got.Old, got.New)
	}
	if got := h.Lines[2]; got.Kind != ' ' || got.Old != 2 || got.New != 2 {
		t.Errorf("line2 = (%q old=%d new=%d), want ' ' 2 2", got.Kind, got.Old, got.New)
	}
	h2 := f.Hunks[1]
	if h2.OldStart != 10 || h2.NewStart != 10 {
		t.Errorf("hunk2 = -%d,.. +%d,.., want -10 +10", h2.OldStart, h2.NewStart)
	}
	if len(h2.Lines) != 3 {
		t.Fatalf("hunk2 lines = %d, want 3", len(h2.Lines))
	}
	if got := h2.Lines[1]; got.Kind != '+' || got.Old != 0 || got.New != 11 {
		t.Errorf("hunk2 line1 = (%q old=%d new=%d), want '+' 0 11", got.Kind, got.Old, got.New)
	}
}

func TestParseUnifiedDiffAddedFile(t *testing.T) {
	patch := `diff --git a/newfile.txt b/newfile.txt
new file mode 100644
index 0000000..1111111
--- /dev/null
+++ b/newfile.txt
@@ -0,0 +1,2 @@
+line one
+line two
`
	files := ParseUnifiedDiff(patch)
	if len(files) != 1 {
		t.Fatalf("got %d files, want 1", len(files))
	}
	f := files[0]
	if f.Change != "A" {
		t.Errorf("Change = %q, want A", f.Change)
	}
	if f.OldPath != "/dev/null" || f.NewPath != "newfile.txt" {
		t.Errorf("paths = %q/%q, want /dev/null/newfile.txt", f.OldPath, f.NewPath)
	}
	if f.Added != 2 || f.Removed != 0 {
		t.Errorf("Added/Removed = %d/%d, want 2/0", f.Added, f.Removed)
	}
	if len(f.Hunks) != 1 {
		t.Fatalf("hunks = %d, want 1", len(f.Hunks))
	}
}

func TestParseUnifiedDiffDeletedFile(t *testing.T) {
	patch := `diff --git a/oldfile.txt b/oldfile.txt
deleted file mode 100644
index 1111111..0000000
--- a/oldfile.txt
+++ /dev/null
@@ -1,2 +0,0 @@
-line one
-line two
`
	files := ParseUnifiedDiff(patch)
	if len(files) != 1 {
		t.Fatalf("got %d files, want 1", len(files))
	}
	f := files[0]
	if f.Change != "D" {
		t.Errorf("Change = %q, want D", f.Change)
	}
	if f.NewPath != "/dev/null" || f.OldPath != "oldfile.txt" {
		t.Errorf("paths = %q/%q, want oldfile.txt//dev/null", f.OldPath, f.NewPath)
	}
	if f.Added != 0 || f.Removed != 2 {
		t.Errorf("Added/Removed = %d/%d, want 0/2", f.Added, f.Removed)
	}
}

func TestParseUnifiedDiffRename(t *testing.T) {
	patch := `diff --git a/oldname.go b/newname.go
similarity index 100%
rename from oldname.go
rename to newname.go
index 1111111..2222222 100644
--- a/oldname.go
+++ b/newname.go
@@ -1,2 +1,2 @@
 package x
 func y
`
	files := ParseUnifiedDiff(patch)
	if len(files) != 1 {
		t.Fatalf("got %d files, want 1", len(files))
	}
	f := files[0]
	if f.Change != "R" {
		t.Errorf("Change = %q, want R", f.Change)
	}
	if f.OldPath != "oldname.go" || f.NewPath != "newname.go" {
		t.Errorf("paths = %q/%q, want oldname.go/newname.go", f.OldPath, f.NewPath)
	}
}

func TestParseUnifiedDiffBinary(t *testing.T) {
	patch := `diff --git a/img.png b/img.png
index 1111111..2222222 100644
Binary files a/img.png and b/img.png differ
`
	files := ParseUnifiedDiff(patch)
	if len(files) != 1 {
		t.Fatalf("got %d files, want 1", len(files))
	}
	f := files[0]
	if !f.Binary {
		t.Error("Binary = false, want true")
	}
	if f.Change != "M" {
		t.Errorf("Change = %q, want M", f.Change)
	}
	if f.Added != 0 || f.Removed != 0 {
		t.Errorf("Added/Removed = %d/%d, want 0/0", f.Added, f.Removed)
	}
	if len(f.Hunks) != 0 {
		t.Errorf("hunks = %d, want 0", len(f.Hunks))
	}
}

func TestParseUnifiedDiffNoNewline(t *testing.T) {
	patch := `diff --git a/foo.txt b/foo.txt
index 1111111..2222222 100644
--- a/foo.txt
+++ b/foo.txt
@@ -1,2 +1,2 @@
 old
-new
\ No newline at end of file
+new
\ No newline at end of file
`
	files := ParseUnifiedDiff(patch)
	if len(files) != 1 {
		t.Fatalf("got %d files, want 1", len(files))
	}
	f := files[0]
	h := f.Hunks[0]
	if len(h.Lines) != 3 {
		t.Fatalf("lines = %d, want 3", len(h.Lines))
	}
	if !h.Lines[1].NoNewline {
		t.Error("removed line NoNewline = false, want true")
	}
	if !h.Lines[2].NoNewline {
		t.Error("added line NoNewline = false, want true")
	}
}

func TestParseUnifiedDiffGarbage(t *testing.T) {
	cases := []string{
		"",
		"not a diff at all",
		"random line\ngarbage\ntext",
		"diff --git",
		"@@ -nope @@",
	}
	for _, c := range cases {
		files := ParseUnifiedDiff(c) // must not panic
		if len(files) != 0 {
			t.Errorf("ParseUnifiedDiff(%q) = %d files, want 0", c, len(files))
		}
	}
	// A bare "diff --git" header (no paths) must be skipped, so no bogus file.
	if got := len(ParseUnifiedDiff("diff --git")); got != 0 {
		t.Errorf("bare diff --git produced %d files, want 0", got)
	}
}

func TestParseUnifiedDiffSpacesInPath(t *testing.T) {
	patch := `diff --git "a/my file.go" "b/my file.go"
index 1111111..2222222 100644
--- "a/my file.go"
+++ "b/my file.go"
@@ -1,1 +1,1 @@
-package x
+package y
`
	files := ParseUnifiedDiff(patch)
	if len(files) != 1 {
		t.Fatalf("got %d files, want 1", len(files))
	}
	f := files[0]
	if f.OldPath != "my file.go" || f.NewPath != "my file.go" {
		t.Errorf("paths = %q/%q, want %q/%q", f.OldPath, f.NewPath, "my file.go", "my file.go")
	}
}

func layoutHeight(w *DiffViewWidget, width float32) float32 {
	return w.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(width, geometry.Infinity))).Height
}

func TestDiffViewHeightGrowsWithLines(t *testing.T) {
	theme := tasteful.New()
	small := `diff --git a/a.go b/a.go
index 1111111..2222222 100644
--- a/a.go
+++ b/a.go
@@ -1,1 +1,1 @@
-a
+b
`
	large := `diff --git a/a.go b/a.go
index 1111111..2222222 100644
--- a/a.go
+++ b/a.go
@@ -1,5 +1,5 @@
-a
+b
 c
 d
 e
 f
`
	smallH := layoutHeight(DiffView(theme, small), 400)
	largeH := layoutHeight(DiffView(theme, large), 400)
	if largeH <= smallH {
		t.Errorf("height did not grow: small=%v large=%v", smallH, largeH)
	}
}

func TestDiffViewCollapseCreatesUnchangedRow(t *testing.T) {
	theme := tasteful.New()
	patch := `diff --git a/a.go b/a.go
index 1111111..2222222 100644
--- a/a.go
+++ b/a.go
@@ -1,13 +1,13 @@
 context 1
 context 2
 context 3
 context 4
 context 5
 context 6
 context 7
 context 8
-old
+new
`
	// Default context 3 -> a run of 8 context lines collapses.
	w := DiffView(theme, patch)
	if !hasRowKind(w.rows, diffRowCollapse) {
		t.Fatalf("expected a collapsed 'unchanged' row, rows = %d", len(w.rows))
	}
	collapsed := 0
	for _, r := range w.rows {
		if r.kind == diffRowCollapse && r.count > 0 {
			collapsed = r.count
		}
	}
	if collapsed != 8 {
		t.Errorf("collapse count = %d, want 8", collapsed)
	}

	// A large context keeps the lines, so no collapse row.
	big := DiffView(theme, patch, DiffViewContext(10))
	if hasRowKind(big.rows, diffRowCollapse) {
		t.Error("with context=10 an 8-line run should not collapse")
	}
}

func TestDiffViewFileFilters(t *testing.T) {
	theme := tasteful.New()
	patch := `diff --git a/one.go b/one.go
index 1111111..2222222 100644
--- a/one.go
+++ b/one.go
@@ -1,1 +1,1 @@
-a
+b
diff --git a/two.go b/two.go
index 3333333..4444444 100644
--- a/two.go
+++ b/two.go
@@ -1,1 +1,1 @@
-x
+y
`
	w := DiffView(theme, patch, DiffViewFile("two.go"))
	if len(w.files) != 1 {
		t.Fatalf("files = %d, want 1", len(w.files))
	}
	if w.files[0].NewPath != "two.go" {
		t.Errorf("NewPath = %q, want two.go", w.files[0].NewPath)
	}
	if got := w.AccessibilityLabel(); got != "Diff of 1 files" {
		t.Errorf("label = %q, want %q", got, "Diff of 1 files")
	}
}

func TestDiffViewMaxLinesTruncates(t *testing.T) {
	theme := tasteful.New()
	patch := `diff --git a/a.go b/a.go
index 1111111..2222222 100644
--- a/a.go
+++ b/a.go
@@ -1,6 +1,6 @@
-a
+b
 c
 d
 e
 f
 g
`
	full := DiffView(theme, patch)
	w := DiffView(theme, patch, DiffViewMaxLines(5))
	if len(w.rows) != 6 {
		t.Fatalf("rows = %d, want 6 (5 + 'more' row)", len(w.rows))
	}
	last := w.rows[len(w.rows)-1]
	if last.kind != diffRowMore {
		t.Fatalf("last row kind = %v, want diffRowMore", last.kind)
	}
	if want := len(full.rows) - 5; last.count != want {
		t.Errorf("more row count = %d, want %d", last.count, want)
	}

	// Untruncated view has no 'more' row.
	if hasRowKind(full.rows, diffRowMore) {
		t.Error("untruncated view should not have a 'more' row")
	}
}

func TestDiffViewNotBlankRender(t *testing.T) {
	patch := `diff --git a/main.go b/main.go
index 1111111..2222222 100644
--- a/main.go
+++ b/main.go
@@ -1,4 +1,5 @@
-package main
+package main
 import "fmt"
 
 func main() {
+	fmt.Println("hi")
 }
diff --git a/README.md b/README.md
new file mode 100644
index 0000000..1111111
--- /dev/null
+++ b/README.md
@@ -0,0 +1,2 @@
+# Title
+Some text.
`
	for _, th := range []*tasteful.Theme{tasteful.New(), tasteful.NewDark()} {
		w := DiffView(th, patch)
		r := offscreen.NewRenderer(480, 320, offscreen.WithTheme(th.AsTheme()))
		r.Render(primitives.HBox(primitives.Expanded(w)))
		if imageBlank(r.Image()) {
			t.Fatalf("rendered diff view is blank for a %s theme", asThemeName(th))
		}
	}
}

func TestDiffViewRenderPNG(t *testing.T) {
	dir := os.Getenv("DIFFVIEW_PNG_DIR")
	if dir == "" {
		t.Skip("set DIFFVIEW_PNG_DIR to write the sample render PNGs there")
	}
	patch := `diff --git a/main.go b/main.go
index 1111111..2222222 100644
--- a/main.go
+++ b/main.go
@@ -1,4 +1,5 @@
-package main
+package main
 import "fmt"
 
 func main() {
+	fmt.Println("hi")
 }
diff --git a/README.md b/README.md
new file mode 100644
index 0000000..1111111
--- /dev/null
+++ b/README.md
@@ -0,0 +1,2 @@
+# Title
+Some text.
`
	names := map[string]*tasteful.Theme{"light": tasteful.New(), "dark": tasteful.NewDark()}
	for name, th := range names {
		w := DiffView(th, patch)
		r := offscreen.NewRenderer(480, 320, offscreen.WithTheme(th.AsTheme()))
		r.Render(primitives.HBox(primitives.Expanded(w)))
		path := filepath.Join(dir, "diffview-"+name+".png")
		f, err := os.Create(path)
		if err != nil {
			t.Fatalf("create %s: %v", path, err)
		}
		if err := png.Encode(f, r.Image()); err != nil {
			f.Close()
			t.Fatalf("encode %s: %v", path, err)
		}
		f.Close()
	}
}

func hasRowKind(rows []diffViewRow, kind diffRowKind) bool {
	for _, r := range rows {
		if r.kind == kind {
			return true
		}
	}
	return false
}

func imageBlank(img *image.RGBA) bool {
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

func asThemeName(th *tasteful.Theme) string {
	if th.IsDark() {
		return "dark"
	}
	return "light"
}

func TestDiffViewHideFileHeader(t *testing.T) {
	patch := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-x\n+y\n"
	shown := DiffView(tasteful.New(), patch)
	hidden := DiffView(tasteful.New(), patch, DiffViewHideFileHeader())
	ctx := widget.NewContext()
	shown.Layout(ctx, geometry.Loose(geometry.Sz(400, 1000)))
	hidden.Layout(ctx, geometry.Loose(geometry.Sz(400, 1000)))
	if !hasRowKind(shown.rows, diffRowFile) || hasRowKind(hidden.rows, diffRowFile) {
		t.Fatal("DiffViewHideFileHeader does not drop the file header row")
	}
	if !hasRowKind(hidden.rows, diffRowLine) {
		t.Fatal("hiding the header dropped the lines")
	}
}

const wrapPatch = `diff --git a/a.md b/a.md
--- a/a.md
+++ b/a.md
@@ -1,1 +1,1 @@
-This is a long body paragraph that must wrap onto several visual lines at a narrow width rather than being clipped into a single hard horizontal edge.
+This is a long body paragraph that must wrap onto several visual lines at a narrow width rather than being clipped into a single hard horizontal edge.
`

func firstDiffLineRow(w *DiffViewWidget) *diffViewRow {
	for i := range w.rows {
		if w.rows[i].kind == diffRowLine {
			return &w.rows[i]
		}
	}
	return nil
}

func TestDiffViewWrapHeightGrowsNarrower(t *testing.T) {
	theme := tasteful.New()
	wrap := func(width float32) float32 {
		return layoutHeight(DiffView(theme, wrapPatch, DiffViewWrap()), width)
	}
	narrow := wrap(160)
	wide := wrap(900)
	if narrow <= wide {
		t.Errorf("wrapped narrow height = %v, want > wide %v (should wrap more)", narrow, wide)
	}

	// Without the option the height is width-independent: no wrapping.
	plain := func(width float32) float32 {
		return layoutHeight(DiffView(theme, wrapPatch), width)
	}
	plainNarrow, plainWide := plain(160), plain(900)
	if plainNarrow != plainWide {
		t.Errorf("unwrapped heights differ by width (%v vs %v), should be equal", plainNarrow, plainWide)
	}
	if narrow <= plainNarrow {
		t.Errorf("wrapped narrow height = %v, want > unwrapped %v", narrow, plainNarrow)
	}
}

func TestDiffViewWrapSegments(t *testing.T) {
	theme := tasteful.New()
	ctx := widget.NewContext()

	// A narrow view wraps the long body into several segments.
	narrow := DiffView(theme, wrapPatch, DiffViewWrap())
	narrow.Layout(ctx, geometry.Loose(geometry.Sz(160, 1000)))
	r := firstDiffLineRow(narrow)
	if r == nil || len(r.wrapped) < 2 {
		t.Fatalf("narrow wrapped line has %d segments, want >= 2 (%d rows)", len(r.wrapped), len(narrow.rows))
	}
	if body := strings.TrimPrefix(r.line.Text, string(r.line.Kind)); strings.Join(r.wrapped, "") != body {
		t.Errorf("wrapped segments %q do not rejoin to the body %q", r.wrapped, body)
	}

	// A wide enough view keeps the line as one segment.
	wide := DiffView(theme, wrapPatch, DiffViewWrap())
	wide.Layout(ctx, geometry.Loose(geometry.Sz(4000, 1000)))
	rw := firstDiffLineRow(wide)
	if rw == nil || len(rw.wrapped) != 1 {
		t.Fatalf("wide wrapped line has %d segments, want 1", len(rw.wrapped))
	}
}

func TestDiffViewWrapSegmentsFitWidth(t *testing.T) {
	// No segment may be wider than the space the body is drawn into, so a
	// wrapped view clips nothing horizontally.
	theme := tasteful.New()
	const width = 160
	w := DiffView(theme, wrapPatch, DiffViewWrap())
	w.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(width, 1000)))
	lineH := w.lineH
	for i := range w.rows {
		r := &w.rows[i]
		if r.kind != diffRowLine || len(r.wrapped) < 2 {
			continue
		}
		// Recompute the body column exactly as the draw path does.
		sign := r.line.Text[0]
		signW := float32(0)
		if sign == '+' || sign == '-' || sign == ' ' {
			signW = w.measure(string(sign))
		}
		bodyW := width - w.gutterW - signW - tasteful.SpaceXS
		for _, seg := range r.wrapped {
			if got := w.measure(seg); got > bodyW+0.5 {
				t.Errorf("segment %q measures %v, exceeds body width %v", seg, got, bodyW)
			}
		}
		// The row height must match the wrapped line count.
		if want := float32(len(r.wrapped)) * lineH; r.height != want {
			t.Errorf("row height = %v, want %v for %d wrapped lines", r.height, want, len(r.wrapped))
		}
	}
}

func TestDiffViewWrapNotBlankRender(t *testing.T) {
	theme := tasteful.New()
	w := DiffView(theme, wrapPatch, DiffViewWrap())
	r := offscreen.NewRenderer(220, 200, offscreen.WithTheme(theme.AsTheme()))
	r.Render(primitives.HBox(primitives.Expanded(w)))
	if imageBlank(r.Image()) {
		t.Fatal("rendered wrapped diff view is blank")
	}
}

func TestDiffViewWrapRenderPNG(t *testing.T) {
	dir := os.Getenv("DIFFVIEW_PNG_DIR")
	if dir == "" {
		t.Skip("set DIFFVIEW_PNG_DIR to write the wrapped sample render PNG there")
	}
	names := map[string]*tasteful.Theme{"light": tasteful.New(), "dark": tasteful.NewDark()}
	for name, th := range names {
		w := DiffView(th, wrapPatch, DiffViewWrap())
		r := offscreen.NewRenderer(260, 220, offscreen.WithTheme(th.AsTheme()))
		r.Render(primitives.HBox(primitives.Expanded(w)))
		path := filepath.Join(dir, "diffview-wrap-"+name+".png")
		f, err := os.Create(path)
		if err != nil {
			t.Fatalf("create %s: %v", path, err)
		}
		if err := png.Encode(f, r.Image()); err != nil {
			f.Close()
			t.Fatalf("encode %s: %v", path, err)
		}
		f.Close()
	}
}

func TestSplitDiffTokens(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"word", "hello", []string{"hello"}},
		{"words spaces punctuation", "Hello, world!", []string{"Hello", ",", " ", "world", "!"}},
		{"runs", "  two  words ", []string{"  ", "two", "  ", "words", " "}},
		{"identifier and number", "snake_case + 42", []string{"snake_case", " ", "+", " ", "42"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := splitDiffTokens(c.in)
			if len(got) != len(c.want) {
				t.Fatalf("splitDiffTokens(%q) = %q, want %q", c.in, got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Fatalf("token %d = %q, want %q (all: %q)", i, got[i], c.want[i], got)
				}
			}
		})
	}
}

func joinWordSegs(segs []diffWordSeg) string {
	var sb strings.Builder
	for _, s := range segs {
		sb.WriteString(s.text)
	}
	return sb.String()
}

func changedWordText(segs []diffWordSeg) string {
	var sb strings.Builder
	for _, s := range segs {
		if s.changed {
			sb.WriteString(s.text)
		}
	}
	return sb.String()
}

func diffLineRow(w *DiffViewWidget, kind byte) *diffViewRow {
	for i := range w.rows {
		if w.rows[i].kind == diffRowLine && w.rows[i].line.Kind == kind {
			return &w.rows[i]
		}
	}
	return nil
}

func TestDiffViewWordsMarksChangedWords(t *testing.T) {
	theme := tasteful.New()
	const oldBody = "The quick brown fox jumps over the lazy dog."
	const newBody = "The quick red fox jumps over the lazy dog."
	patch := "diff --git a/notes.md b/notes.md\n--- a/notes.md\n+++ b/notes.md\n" +
		"@@ -1,1 +1,1 @@\n-" + oldBody + "\n+" + newBody + "\n"

	w := DiffView(theme, patch, DiffViewHideFileHeader(), DiffViewWords())
	oldRow := diffLineRow(w, '-')
	newRow := diffLineRow(w, '+')
	if oldRow == nil || newRow == nil {
		t.Fatal("missing diff line rows")
	}
	if got := joinWordSegs(oldRow.wordSegs); got != oldBody {
		t.Errorf("old segments rejoin to %q, want %q", got, oldBody)
	}
	if got := joinWordSegs(newRow.wordSegs); got != newBody {
		t.Errorf("new segments rejoin to %q, want %q", got, newBody)
	}
	if got := changedWordText(oldRow.wordSegs); got != "brown" {
		t.Errorf("changed old words = %q, want brown", got)
	}
	if got := changedWordText(newRow.wordSegs); got != "red" {
		t.Errorf("changed new words = %q, want red", got)
	}
	if len(oldRow.wordSegs) != 3 {
		t.Errorf("old segments = %d, want 3 merged runs (unchanged/changed/unchanged)", len(oldRow.wordSegs))
	}

	// Without the option there are no word segments.
	plain := DiffView(theme, patch, DiffViewHideFileHeader())
	for _, r := range plain.rows {
		if r.kind == diffRowLine && len(r.wordSegs) != 0 {
			t.Error("plain DiffView populated word segments without DiffViewWords")
		}
	}
}

func TestDiffViewWordsPairsRemovedAndAddedRuns(t *testing.T) {
	theme := tasteful.New()
	patch := `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -1,2 +1,1 @@
-first line alpha
-second line beta
+first line gamma
`
	w := DiffView(theme, patch, DiffViewHideFileHeader(), DiffViewWords())
	var rem, add []*diffViewRow
	for i := range w.rows {
		r := &w.rows[i]
		if r.kind != diffRowLine {
			continue
		}
		if r.line.Kind == '-' {
			rem = append(rem, r)
		} else if r.line.Kind == '+' {
			add = append(add, r)
		}
	}
	if len(rem) != 2 || len(add) != 1 {
		t.Fatalf("rows = %d removed, %d added; want 2 and 1", len(rem), len(add))
	}
	if got := changedWordText(rem[0].wordSegs); got != "alpha" {
		t.Errorf("paired removed changed words = %q, want alpha", got)
	}
	if got := changedWordText(add[0].wordSegs); got != "gamma" {
		t.Errorf("paired added changed words = %q, want gamma", got)
	}
	if len(rem[1].wordSegs) != 0 {
		t.Errorf("unpaired removed line has %d word segments, want none", len(rem[1].wordSegs))
	}

	// Lines that are not a contiguous -run immediately followed by a +run are
	// not paired.
	unpaired := diffWordSegsForHunk([]DiffLine{
		{Kind: '-', Text: "-old one"},
		{Kind: ' ', Text: " same"},
		{Kind: '+', Text: "+new one"},
	})
	for i, segs := range unpaired {
		if len(segs) != 0 {
			t.Errorf("line %d got unexpected word segments %v", i, segs)
		}
	}
}

func TestSplitWordSegsByLinesAcrossWrap(t *testing.T) {
	segs := []diffWordSeg{
		{text: "same ", changed: false},
		{text: "changed words", changed: true},
		{text: " tail", changed: false},
	}
	lines := []string{"same cha", "nged wo", "rds tail"}
	got := splitWordSegsByLines(segs, lines)
	if len(got) != len(lines) {
		t.Fatalf("got %d lines, want %d", len(got), len(lines))
	}
	for i := range lines {
		if join := joinWordSegs(got[i]); join != lines[i] {
			t.Errorf("line %d = %q, want %q", i, join, lines[i])
		}
	}
	var changed strings.Builder
	for _, lineSegs := range got {
		changed.WriteString(changedWordText(lineSegs))
	}
	if changed.String() != "changed words" {
		t.Errorf("changed text across wrapped lines = %q, want %q", changed.String(), "changed words")
	}
}

func TestDiffViewWordsWithWrap(t *testing.T) {
	theme := tasteful.New()
	const oldBody = "This is a fairly long paragraph that will wrap over several visual lines at the narrow width used in the test, and it ends with oldword."
	const newBody = "This is a fairly long paragraph that will wrap over several visual lines at the narrow width used in the test, and it ends with newword."
	patch := "diff --git a/a.md b/a.md\n--- a/a.md\n+++ b/a.md\n" +
		"@@ -1,1 +1,1 @@\n-" + oldBody + "\n+" + newBody + "\n"

	const width = 180
	w := DiffView(theme, patch, DiffViewHideFileHeader(), DiffViewWrap(), DiffViewWords())
	w.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(width, 1000)))
	oldRow, newRow := diffLineRow(w, '-'), diffLineRow(w, '+')
	if oldRow == nil || newRow == nil {
		t.Fatal("missing diff line rows")
	}
	if len(oldRow.wrapped) < 2 || len(newRow.wrapped) < 2 {
		t.Fatalf("expected wrapped lines: old=%d new=%d", len(oldRow.wrapped), len(newRow.wrapped))
	}
	check := func(name string, r *diffViewRow, wantChanged string) {
		t.Helper()
		if len(r.wordLines) != len(r.wrapped) {
			t.Fatalf("%s: %d word lines, want %d wrapped", name, len(r.wordLines), len(r.wrapped))
		}
		var all strings.Builder
		changedLine := -1
		for i, line := range r.wordLines {
			joined := joinWordSegs(line)
			if joined != r.wrapped[i] {
				t.Errorf("%s line %d segments rejoin to %q, want %q", name, i, joined, r.wrapped[i])
			}
			all.WriteString(joined)
			if changedWordText(line) != "" {
				changedLine = i
			}
		}
		if all.String() != joinWordSegs(r.wordSegs) {
			t.Errorf("%s wrapped word lines rejoin to %q, want %q", name, all.String(), joinWordSegs(r.wordSegs))
		}
		var changed strings.Builder
		for _, line := range r.wordLines {
			changed.WriteString(changedWordText(line))
		}
		if changed.String() != wantChanged {
			t.Errorf("%s changed words = %q, want %q", name, changed.String(), wantChanged)
		}
		if changedLine <= 0 {
			t.Errorf("%s changed word is on visual line %d, want a continuation line", name, changedLine)
		}
	}
	check("old", oldRow, "oldword")
	check("new", newRow, "newword")
}

type tintRect struct {
	rect  geometry.Rect
	color widget.Color
}

type tintRecordingCanvas struct {
	*recordingCanvas
	rects []tintRect
}

func (c *tintRecordingCanvas) DrawRect(r geometry.Rect, col widget.Color) {
	c.rects = append(c.rects, tintRect{rect: r, color: col})
	c.recordingCanvas.DrawRect(r, col)
}

func alphaNear(got, want float32) bool {
	d := got - want
	if d < 0 {
		d = -d
	}
	return d < 0.001
}

func TestDiffViewWordsDrawsStrongerWordTint(t *testing.T) {
	patch := `diff --git a/notes.md b/notes.md
--- a/notes.md
+++ b/notes.md
@@ -1,1 +1,1 @@
-The quick brown fox.
+The quick red fox.
`
	for _, tc := range []struct {
		name string
		th   *tasteful.Theme
	}{
		{"light", tasteful.New()},
		{"dark", tasteful.NewDark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := DiffView(tc.th, patch, DiffViewHideFileHeader(), DiffViewWords())
			ctx := widget.NewContext()
			const width = 360
			w.Layout(ctx, geometry.Loose(geometry.Sz(width, 1000)))
			cv := &tintRecordingCanvas{recordingCanvas: &recordingCanvas{}}
			w.Draw(ctx, cv)

			lineRects, wordRects := 0, 0
			for _, r := range cv.rects {
				switch {
				case alphaNear(r.color.A, diffWordTintAlpha):
					wordRects++
					if r.rect.Width() <= 0 || r.rect.Width() >= width {
						t.Errorf("word tint width = %v, want between 0 and the view width %d", r.rect.Width(), width)
					}
				case alphaNear(r.color.A, diffLineTintAlpha):
					lineRects++
				}
			}
			if lineRects < 2 {
				t.Errorf("line tint rects = %d, want at least 2 (removed and added lines)", lineRects)
			}
			if wordRects < 2 {
				t.Errorf("word tint rects = %d, want at least 2 (changed word on each line)", wordRects)
			}
			if diffWordTintAlpha <= diffLineTintAlpha {
				t.Errorf("word tint alpha %v not stronger than line tint alpha %v", diffWordTintAlpha, diffLineTintAlpha)
			}
		})
	}
}

func TestTruncateDiffText(t *testing.T) {
	measure := func(s string) float32 { return float32(len([]rune(s))) * 10 }
	cases := []struct {
		name string
		in   string
		maxW float32
		want string
	}{
		{"empty", "", 100, ""},
		{"fits", "abcdef", 60, "abcdef"},
		{"truncates", "abcdef", 55, "abcd…"},
		{"ellipsis only", "abcdef", 10, "…"},
		{"not even ellipsis", "abcdef", 9, ""},
		{"zero width", "abcdef", 0, ""},
		{"trims trailing space", "abc def", 50, "abc…"},
		{"rune boundary", "aé中b", 31, "aé…"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := truncateDiffText(c.in, c.maxW, measure)
			if got != c.want {
				t.Fatalf("truncateDiffText(%q, %v) = %q, want %q", c.in, c.maxW, got, c.want)
			}
			if measure(got) > c.maxW {
				t.Fatalf("result %q measures %v, exceeds max width %v", got, measure(got), c.maxW)
			}
		})
	}
}

func hunkRow(w *DiffViewWidget) *diffViewRow {
	for i := range w.rows {
		if w.rows[i].kind == diffRowHunk {
			return &w.rows[i]
		}
	}
	return nil
}

func TestDiffViewHunkHeaderTruncatesAtNarrowWidth(t *testing.T) {
	theme := tasteful.New()
	const header = "@@ -12,34 +56,78 @@ func reviewPanel(ctx context.Context, request string) error {"
	patch := "diff --git a/main.go b/main.go\n--- a/main.go\n+++ b/main.go\n" + header + "\n-old\n+new\n"

	for _, width := range []float32{90, 140, 220, 292} {
		w := DiffView(theme, patch, DiffViewHideFileHeader())
		w.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(width, 1000)))
		r := hunkRow(w)
		if r == nil {
			t.Fatalf("width %v: no hunk row", width)
		}
		avail := width - 2*tasteful.SpaceS
		got := r.headerText
		if got == header {
			t.Fatalf("width %v: header was not truncated", width)
		}
		if !strings.HasSuffix(got, "…") {
			t.Errorf("width %v: header %q does not end with an ellipsis", width, got)
		}
		if !strings.HasPrefix(header, strings.TrimSuffix(got, "…")) {
			t.Errorf("width %v: header %q is not a rune prefix of the full header", width, got)
		}
		if width >= 292 && !strings.HasPrefix(got, "@@ -12,34 +56,78 @@") {
			t.Errorf("width %v: truncated header lost the hunk range: %q", width, got)
		}
		if m := w.measure(got); m > avail+0.01 {
			t.Errorf("width %v: truncated header measures %v, exceeds available %v", width, m, avail)
		}
	}

	// The draw path paints the fitted header, never the overflowing original.
	w := DiffView(theme, patch, DiffViewHideFileHeader())
	ctx := widget.NewContext()
	w.Layout(ctx, geometry.Loose(geometry.Sz(292, 1000)))
	r := hunkRow(w)
	cv := &recordingCanvas{}
	w.Draw(ctx, cv)
	truncated, full := false, false
	for _, s := range cv.drawTexts {
		if s == r.headerText {
			truncated = true
		}
		if s == header {
			full = true
		}
	}
	if !truncated {
		t.Error("draw path did not paint the truncated hunk header")
	}
	if full {
		t.Error("draw path painted the full overflowing hunk header")
	}
}

func TestDiffViewHunkHeaderUnchangedWhenWide(t *testing.T) {
	theme := tasteful.New()
	const header = "@@ -1,3 +1,3 @@ func short()"
	patch := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n" + header + "\n-old\n+new\n"
	w := DiffView(theme, patch, DiffViewHideFileHeader())
	w.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(1600, 1000)))
	r := hunkRow(w)
	if r == nil {
		t.Fatal("no hunk row")
	}
	if r.headerText != header {
		t.Errorf("wide width header = %q, want unchanged %q", r.headerText, header)
	}
}

func TestDiffViewWordsRenderPNG(t *testing.T) {
	dir := os.Getenv("DIFFVIEW_PNG_DIR")
	if dir == "" {
		t.Skip("set DIFFVIEW_PNG_DIR to write the word-diff sample render PNG there")
	}
	const patch = `diff --git a/notes.md b/notes.md
--- a/notes.md
+++ b/notes.md
@@ -1,2 +1,2 @@ notes section heading that is long enough to truncate at narrow width
-The quick brown fox jumps over the lazy dog in a long paragraph that wraps across a narrow review panel.
+The quick red fox leaps over the lazy dog in a long paragraph that wraps across a narrow review panel.
`
	names := map[string]*tasteful.Theme{"light": tasteful.New(), "dark": tasteful.NewDark()}
	for name, th := range names {
		w := DiffView(th, patch, DiffViewHideFileHeader(), DiffViewWrap(), DiffViewWords())
		r := offscreen.NewRenderer(292, 240, offscreen.WithTheme(th.AsTheme()))
		r.Render(primitives.HBox(primitives.Expanded(w)))
		path := filepath.Join(dir, "diffview-words-"+name+".png")
		f, err := os.Create(path)
		if err != nil {
			t.Fatalf("create %s: %v", path, err)
		}
		if err := png.Encode(f, r.Image()); err != nil {
			f.Close()
			t.Fatalf("encode %s: %v", path, err)
		}
		f.Close()
	}
}

// TestDiffWordSegsBridgesSpacesInChangedPhrases: a changed run of words is one
// highlight, including the spaces between them; unchanged text stays plain.
func TestDiffWordSegsBridgesSpacesInChangedPhrases(t *testing.T) {
	_, added := diffWordSegs("You check code.", "You review pull requests code.")
	var changed []string
	for _, s := range added {
		if s.changed {
			changed = append(changed, s.text)
		}
	}
	if len(changed) != 1 || strings.TrimSpace(changed[0]) != "review pull requests" {
		t.Fatalf("changed segments = %q, want one \"review pull requests\"", changed)
	}
}
