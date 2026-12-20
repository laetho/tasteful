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
