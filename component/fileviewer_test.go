package component

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gogpu/ui/core/treeview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// findLeaf returns the first leaf node in the tree whose label matches name.
func findLeaf(node *treeview.TreeNode, name string) *treeview.TreeNode {
	if node == nil {
		return nil
	}
	if node.IsLeaf() && node.Label == name {
		return node
	}
	for _, c := range node.Children {
		if n := findLeaf(c, name); n != nil {
			return n
		}
	}
	return nil
}

func TestFileViewerBuildsTree(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "main.go"), "package main\n")
	writeFile(t, filepath.Join(dir, "data.json"), `{"a": 1}`)
	writeFile(t, filepath.Join(dir, "readme.md"), "# Title\n")
	writeFile(t, filepath.Join(dir, "notes.txt"), "hello\n")
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "sub", "x.py"), "print(1)\n")

	fv := FileViewer(tasteful.New(), dir)
	runApp(t, primitives.VBox(fv), 900, 600)

	// The root node is expanded, so its children (the sub dir and the files)
	// are visible rows.
	if got := fv.treeView.RowCount(); got < 4 {
		t.Fatalf("expected at least 4 visible rows, got %d", got)
	}
	// Hidden dotfiles are skipped by default.
	writeFile(t, filepath.Join(dir, ".hidden"), "x\n")
	fv2 := FileViewer(tasteful.New(), dir)
	runApp(t, primitives.VBox(fv2), 900, 600)
	if findLeaf(fv2.tree, ".hidden") != nil {
		t.Fatalf("hidden file should be skipped by default")
	}
}

func TestFileViewerSelectsFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "main.go"), "package main\nfunc main() {}\n")
	writeFile(t, filepath.Join(dir, "data.json"), `{"a": 1}`)

	fv := FileViewer(tasteful.New(), dir)
	runApp(t, primitives.VBox(fv), 900, 600)

	node := findLeaf(fv.tree, "main.go")
	if node == nil {
		t.Fatalf("main.go node not found")
	}
	fv.selectFileNode(node)
	if got := fv.SelectedPath(); got != filepath.Join(dir, "main.go") {
		t.Fatalf("selected path = %q, want %q", got, filepath.Join(dir, "main.go"))
	}
	if fv.content == nil {
		t.Fatalf("expected content to be loaded for main.go")
	}
}

func TestFileViewerKindFor(t *testing.T) {
	fv := FileViewer(tasteful.New(), t.TempDir())
	cases := []struct {
		path string
		want fileKind
	}{
		{"main.go", fileKindCode},
		{"data.json", fileKindJSON},
		{"readme.md", fileKindUnknown},
		{"data.csv", fileKindUnknown},
		{"img.png", fileKindUnknown},
		{"page.html", fileKindUnknown},
		{"notes.txt", fileKindText},
		{"noext", fileKindText},
	}
	for _, c := range cases {
		if got := fv.kindFor(c.path); got != c.want {
			t.Errorf("kindFor(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestFileViewerRenderBodyNative(t *testing.T) {
	fv := FileViewer(tasteful.New(), t.TempDir())
	if body := fv.renderBody("main.go", []byte("package main\n")); body == nil {
		t.Fatalf("renderBody returned nil for code")
	}
	if body := fv.renderBody("data.json", []byte(`{"a": 1}`)); body == nil {
		t.Fatalf("renderBody returned nil for JSON")
	}
	if body := fv.renderBody("notes.txt", []byte("hello\n")); body == nil {
		t.Fatalf("renderBody returned nil for text")
	}
}

func TestFileViewerRenderBodyHook(t *testing.T) {
	called := false
	fv := FileViewer(tasteful.New(), t.TempDir(), FileViewerRenderer(func(path string, data []byte) widget.Widget {
		called = true
		return primitives.Text("RENDERED")
	}))
	if body := fv.renderBody("readme.md", []byte("# Title\n")); body == nil {
		t.Fatalf("renderBody returned nil for markdown")
	}
	if !called {
		t.Fatalf("renderer hook not called for markdown")
	}
}

func TestFileViewerRendererFallsBackToText(t *testing.T) {
	// With no renderer, an unrecognized kind falls back to plain text.
	fv := FileViewer(tasteful.New(), t.TempDir())
	if body := fv.renderBody("readme.md", []byte("# Title\n")); body == nil {
		t.Fatalf("renderBody returned nil for markdown without a renderer")
	}
}

func TestFileViewerSetRoot(t *testing.T) {
	dirA := t.TempDir()
	dirB := t.TempDir()
	writeFile(t, filepath.Join(dirA, "a.go"), "package a\n")
	writeFile(t, filepath.Join(dirB, "b.go"), "package b\n")

	fv := FileViewer(tasteful.New(), dirA)
	runApp(t, primitives.VBox(fv), 900, 600)
	if findLeaf(fv.tree, "a.go") == nil {
		t.Fatalf("a.go should be in the initial tree")
	}

	fv.SetRoot(dirB)
	if findLeaf(fv.tree, "b.go") == nil {
		t.Fatalf("b.go should be in the tree after SetRoot")
	}
	if findLeaf(fv.tree, "a.go") != nil {
		t.Fatalf("a.go should not be in the tree after SetRoot")
	}
	if fv.SelectedPath() != "" {
		t.Fatalf("selection should reset after SetRoot")
	}
}

// TestFileViewerClickSelectsFile drives a real click through the window event
// path and verifies the tree selects the row and loads its content. It guards
// against the tree defaulting to SelectionNone, which would render the tree but
// never select a file on click.
func TestFileViewerClickSelectsFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "main.go"), "package main\n")

	fv := FileViewer(tasteful.New(), dir)
	a := runApp(t, primitives.VBox(fv), 900, 600)

	// Row 0 is the expanded root dir; row 1 is the only file. itemHeight is 24,
	// so row 1's centre is 24 + 12 = 36px below the tree's top.
	sb := fv.treeView.ScreenBounds()
	p := geometry.Pt(sb.Min.X+sb.Width()/2, sb.Min.Y+24+12)
	click(a, p)
	// The click selects the row and marks the content pane for re-layout; frame
	// again so the layout pass rebuilds the body (the app's render loop does this
	// on the next frame).
	a.Window().Frame()

	if got := fv.SelectedPath(); got != filepath.Join(dir, "main.go") {
		t.Fatalf("selected path = %q, want %q", got, filepath.Join(dir, "main.go"))
	}
	if fv.content == nil {
		t.Fatalf("expected content to be loaded after clicking a file")
	}
	// The content pane must have re-laid out (its version tracks the viewer's
	// contentVersion) so the body reflects the selection rather than the hint.
	if fv.contentPane == nil || fv.contentPane.version != fv.contentVersion {
		t.Fatalf("content pane did not rebuild after click: version=%d contentVersion=%d", fv.contentPane.version, fv.contentVersion)
	}
}
