package component

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gogpu/ui/core/treeview"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// FileViewer is a read-only directory browser: a file tree on the left and the
// selected file's content on the right, in the Tasteful design language. It is
// a composite of the [TreeView], [PanelSplit] and [tasteful.Code] widgets.
//
// The component owns the tree, selection and file-reading state, so a caller
// does not have to track them. Content is rendered by kind: plain text,
// syntax-highlighted code and pretty-printed JSON are handled natively; every
// other kind (markdown, images, CSV, HTML/SVG web previews) is delegated to the
// [FileViewerRenderer] hook so the component stays free of app-specific
// dependencies. When no renderer is set (or it returns nil) an unrecognized
// file falls back to plain text.
//
// The tree pane is sized and the content pane is flexible, so the split can be
// dragged to resize. The tree keeps its scroll and expansion state across
// selection changes; only a root change rebuilds it.
func FileViewer(theme *tasteful.Theme, root string, opts ...FileViewerOption) *FileViewerWidget {
	cfg := fileViewerConfig{
		maxBytes:  4 << 20, // 4 MiB
		maxDepth:  8,
		height:    480,
		a11yLabel: "Files",
	}
	for _, o := range opts {
		o(&cfg)
	}
	if cfg.treeWidth == nil {
		cfg.treeWidth = state.NewSignal[float32](240)
	}
	if cfg.languageFor == nil {
		cfg.languageFor = defaultLanguageFor
	}

	w := &FileViewerWidget{
		theme:     theme,
		cfg:       cfg,
		root:      root,
		selSig:    state.NewSignal[string](""),
		treeWidth: cfg.treeWidth,
		// contentVersion starts at 1 so the content pane's first layout (its
		// version is 0) always rebuilds its body, showing the empty-state hint
		// when nothing is selected.
		contentVersion: 1,
	}
	w.SetVisible(true)
	w.SetEnabled(true)
	w.SetSelf(w)
	w.tree = buildFileTree(root, 0, cfg.maxDepth, cfg.showHidden)
	w.buildSplit()
	return w
}

// FileViewerOption configures a [FileViewer].
type FileViewerOption func(*fileViewerConfig)

// FileViewerRenderer sets the content renderer for kinds the component does not
// handle natively (markdown, images, CSV, HTML/SVG). It receives the file path
// and its bytes and returns the widget to show, or nil to fall back to plain
// text.
func FileViewerRenderer(fn func(path string, data []byte) widget.Widget) FileViewerOption {
	return func(c *fileViewerConfig) { c.renderer = fn }
}

// FileViewerLanguageFor maps a file path to the syntax language used by the
// native code renderer. The default maps common source extensions; pass this to
// extend or override the mapping.
func FileViewerLanguageFor(fn func(path string) string) FileViewerOption {
	return func(c *fileViewerConfig) { c.languageFor = fn }
}

// FileViewerTreeWidth binds the tree pane's width to sig. Keep the signal
// outside the widget tree so the width survives rebuilding the widget. The
// default is a 240px pane.
func FileViewerTreeWidth(sig state.Signal[float32]) FileViewerOption {
	return func(c *fileViewerConfig) { c.treeWidth = sig }
}

// FileViewerMaxBytes caps the file size read into memory (default 4 MiB). A
// larger file is reported as "too large to preview" instead of being read.
func FileViewerMaxBytes(n int64) FileViewerOption {
	return func(c *fileViewerConfig) {
		if n > 0 {
			c.maxBytes = n
		}
	}
}

// FileViewerMaxDepth caps the tree depth (default 8). Deeper directories are
// shown as a branch with no children.
func FileViewerMaxDepth(n int) FileViewerOption {
	return func(c *fileViewerConfig) {
		if n > 0 {
			c.maxDepth = n
		}
	}
}

// FileViewerHeight sets the viewer's height (logical px) when it is laid out in
// an unbounded-height context, such as a scrollable page. In a bounded context
// the viewer fills the space it is given. The default is 480.
func FileViewerHeight(px float32) FileViewerOption {
	return func(c *fileViewerConfig) {
		if px > 0 {
			c.height = px
		}
	}
}

// FileViewerShowHidden includes dotfiles and dot-directories in the tree. The
// default hides them.
func FileViewerShowHidden() FileViewerOption {
	return func(c *fileViewerConfig) { c.showHidden = true }
}

// FileViewerA11yLabel sets the accessibility label for the file tree.
func FileViewerA11yLabel(s string) FileViewerOption {
	return func(c *fileViewerConfig) { c.a11yLabel = s }
}

// fileViewerConfig holds the resolved options for a [FileViewer].
type fileViewerConfig struct {
	renderer    func(path string, data []byte) widget.Widget
	languageFor func(path string) string
	treeWidth   state.Signal[float32]
	maxBytes    int64
	maxDepth    int
	height      float32
	showHidden  bool
	a11yLabel   string
}

// fileKind selects how a file's content is rendered.
type fileKind int

const (
	fileKindUnknown fileKind = iota // delegate to the renderer hook
	fileKindText
	fileKindCode
	fileKindJSON
)

// FileViewerWidget is the [FileViewer] implementation. It owns the tree,
// selection and content state and renders a [PanelSplit] of the file tree and
// the selected file's content.
type FileViewerWidget struct {
	widget.WidgetBase
	theme *tasteful.Theme
	cfg   fileViewerConfig

	root      string
	tree      *treeview.TreeNode
	selected  string
	content   []byte
	err       string
	selSig    state.Signal[string]
	treeWidth state.Signal[float32]

	// contentVersion is bumped whenever the selected file (or its content)
	// changes, so the content pane rebuilds its body.
	contentVersion uint64

	treeView    *treeview.Widget
	contentPane *fileViewerContent
	split       *PanelSplitWidget
}

// SetRoot points the viewer at a new directory. It rebuilds the tree and resets
// the selection and content. The tree's scroll and expansion state reset, which
// is expected when the browsed folder changes.
func (w *FileViewerWidget) SetRoot(dir string) {
	if dir == w.root {
		return
	}
	w.root = dir
	w.tree = buildFileTree(dir, 0, w.cfg.maxDepth, w.cfg.showHidden)
	w.selected = ""
	w.content = nil
	w.err = ""
	w.selSig.Set("")
	w.contentVersion++
	w.buildSplit()
	w.MarkNeedsLayout()
	w.SetNeedsRedraw(true)
}

// SelectedPath returns the path of the currently selected file, or "" when
// nothing is selected.
func (w *FileViewerWidget) SelectedPath() string { return w.selected }

// SelectFile selects the file at path (matched against the tree's node IDs) and
// loads its content for the preview. It is a no-op when the path is not in the
// tree or is a directory.
func (w *FileViewerWidget) SelectFile(path string) {
	if node := findNodeByID(w.tree, path); node != nil {
		w.selectFileNode(node)
	}
}

// SetTheme updates the theme used to paint the tree, split and content, and
// rebuilds the panes so the new palette is applied. Selection and content are
// preserved; the tree's scroll and expansion reset, which is acceptable when
// the app's theme changes.
func (w *FileViewerWidget) SetTheme(theme *tasteful.Theme) {
	if w.theme == theme {
		return
	}
	w.theme = theme
	w.buildSplit()
	w.MarkNeedsLayout()
	w.SetNeedsRedraw(true)
}

// buildSplit creates (or recreates) the tree view, content pane and the split
// that holds them. It is called on construction and on a root change.
func (w *FileViewerWidget) buildSplit() {
	if w.contentPane != nil {
		w.RemoveChild(w.split)
	}
	w.treeView = TreeView(w.theme,
		treeview.Root(w.tree),
		treeview.ItemHeight(24),
		treeview.IndentWidth(16),
		treeview.ShowLines(true),
		treeview.SelectionModeOpt(treeview.SelectionSingle),
		treeview.SelectedNodeSignal(w.selSig),
		treeview.OnSelect(func(node *treeview.TreeNode) { w.selectFileNode(node) }),
		treeview.A11yLabel(w.cfg.a11yLabel),
	)
	w.contentPane = newFileViewerContent(w)
	w.split = PanelSplit(w.theme,
		PanelSplitFirst(w.treeView),
		PanelSplitSecond(w.contentPane),
		PanelSplitSize(w.treeWidth),
		PanelSplitMinFirst(160),
		PanelSplitMinSecond(200),
	)
	w.AddChild(w.split)
}

// selectFileNode loads the selected node's content for the preview. Directories
// are not previewable; a file is read (bounded) and rendered by kind.
func (w *FileViewerWidget) selectFileNode(node *treeview.TreeNode) {
	if node == nil || !node.IsLeaf() {
		return
	}
	path, ok := node.Data.(string)
	if !ok {
		return
	}
	w.selected = path
	w.selSig.Set(path)
	w.err = ""
	w.content = nil
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		w.err = "This entry is not a readable file."
	} else if info.Size() > w.cfg.maxBytes {
		w.err = "This file is too large to preview."
	} else {
		data, err := os.ReadFile(path)
		if err != nil {
			w.err = "Could not read this file: " + err.Error()
		} else {
			w.content = data
		}
	}
	w.contentVersion++
	// Invalidate the content pane's layout (which propagates upward through the
	// split) so its Layout runs and rebuilds the body for the new selection. A
	// plain MarkNeedsLayout on the viewer would leave the split's cache valid,
	// so the content pane would never re-layout and would keep showing the
	// previous (or empty) body.
	if w.contentPane != nil {
		w.contentPane.MarkNeedsLayout()
	}
	w.MarkNeedsLayout()
	w.SetNeedsRedraw(true)
}

// kindFor returns how a file's content should be rendered, inferred from its
// extension. Code and JSON are native; markdown, CSV, images and HTML/SVG are
// delegated to the renderer hook; everything else is plain text.
func (w *FileViewerWidget) kindFor(path string) fileKind {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".json":
		return fileKindJSON
	case ".md", ".markdown", ".csv", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".ico", ".svg", ".html", ".htm":
		return fileKindUnknown
	}
	if w.languageFor(path) != "" {
		return fileKindCode
	}
	return fileKindText
}

// languageFor returns the syntax language for a file path.
func (w *FileViewerWidget) languageFor(path string) string {
	if w.cfg.languageFor == nil {
		return ""
	}
	return w.cfg.languageFor(path)
}

// buildContentPane renders the content pane for the current selection: a hint
// when nothing is selected (or on error/loading), else a header plus a
// scrollable body.
func (w *FileViewerWidget) buildContentPane() widget.Widget {
	if w.selected == "" {
		return w.contentHint("Select a file to preview it.")
	}
	if w.err != "" {
		return w.contentHint(w.err)
	}
	if w.content == nil {
		return w.contentHint("Loading…")
	}
	header := w.contentHeader(w.selected)
	body := w.renderBody(w.selected, w.content)
	return primitives.VBox(header, primitives.Expanded(ScrollArea(w.theme, body))).Gap(tasteful.SpaceS)
}

// contentHeader is the content pane's header: the file name and its path.
func (w *FileViewerWidget) contentHeader(path string) widget.Widget {
	return primitives.VBox(
		primitives.Text(filepath.Base(path)).FontSize(w.theme.FontSize(tasteful.SizeBody)).Bold().Color(w.theme.Colors.Text),
		primitives.Text(path).FontSize(w.theme.FontSize(tasteful.SizeHint)).Color(w.theme.Colors.TextSecondary),
	).Gap(tasteful.SpaceXXS)
}

// contentHint is a centred muted message shown when there is nothing to preview
// (or a preview cannot be produced).
func (w *FileViewerWidget) contentHint(text string) widget.Widget {
	return primitives.VBox(
		primitives.Expanded(primitives.Box()),
		primitives.Text(text).FontSize(w.theme.FontSize(tasteful.SizeBody)).Color(w.theme.Colors.TextSecondary),
		primitives.Expanded(primitives.Box()),
	).CrossAlign(primitives.CrossAxisCenter)
}

// renderBody renders a file's content by kind. Text, code and JSON are native;
// other kinds are delegated to the renderer hook, falling back to plain text.
func (w *FileViewerWidget) renderBody(path string, data []byte) widget.Widget {
	base := w.theme.FontSize(tasteful.SizeBody)
	switch w.kindFor(path) {
	case fileKindCode:
		return tasteful.CodeBare(string(data), w.languageFor(path), w.theme, base*0.87)
	case fileKindJSON:
		pretty, perr := prettyJSON(data)
		if perr != nil {
			pretty = string(data)
		}
		return tasteful.CodeBare(pretty, "json", w.theme, base*0.87)
	default:
		if w.cfg.renderer != nil {
			if body := w.cfg.renderer(path, data); body != nil {
				return body
			}
		}
		return primitives.Text(string(data)).FontSize(base).FontFamily(w.theme.Mono()).Color(w.theme.Colors.Text)
	}
}

// Layout lays out the split to fill the viewer's bounds. In an unbounded-height
// context (a scrollable page) the split has no natural height, so it falls back
// to the configured height so the panes render rather than collapsing to zero.
func (w *FileViewerWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	if w.split == nil {
		return c.Constrain(geometry.Sz(0, 0))
	}
	cons := c
	if c.MaxHeight >= geometry.Infinity {
		cons.MinHeight = w.cfg.height
		cons.MaxHeight = w.cfg.height
	}
	size := widget.LayoutChild(w.split, ctx, cons)
	w.split.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	w.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return size
}

// Draw paints the split in the viewer's local space.
func (w *FileViewerWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !w.IsVisible() || w.split == nil {
		return
	}
	canvas.PushTransform(w.Bounds().Min)
	widget.StampScreenOrigin(w.split, canvas)
	widget.DrawChild(w.split, ctx, canvas)
	canvas.PopTransform()
}

// Event forwards input to the split, translating pointer positions.
func (w *FileViewerWidget) Event(ctx widget.Context, e event.Event) bool {
	if !w.IsVisible() || !w.IsEnabled() || w.split == nil {
		return false
	}
	local := e
	switch ev := e.(type) {
	case *event.MouseEvent:
		l := *ev
		l.Position = ev.Position.Sub(w.Bounds().Min)
		local = &l
	case *event.WheelEvent:
		l := *ev
		l.Position = ev.Position.Sub(w.Bounds().Min)
		local = &l
	}
	return w.split.Event(ctx, local)
}

// fileViewerContent is the content pane of a [FileViewer]. It holds the current
// body (header + scrollable content, or a hint) and rebuilds it when the
// viewer's selection or content changes. It is a container so the body is
// mounted and unmounted with the pane.
type fileViewerContent struct {
	widget.WidgetBase
	fv      *FileViewerWidget
	version uint64
}

func newFileViewerContent(fv *FileViewerWidget) *fileViewerContent {
	c := &fileViewerContent{fv: fv}
	c.SetVisible(true)
	c.SetEnabled(true)
	c.SetSelf(c)
	return c
}

// Layout rebuilds the body when the viewer's content changed, then lays it out
// to fill the pane.
func (c *fileViewerContent) Layout(ctx widget.Context, cons geometry.Constraints) geometry.Size {
	if c.fv.contentVersion != c.version {
		c.rebuild()
		c.version = c.fv.contentVersion
	}
	if c.ChildCount() == 0 {
		return cons.Constrain(geometry.Sz(0, 0))
	}
	body := c.ChildAt(0)
	size := widget.LayoutChild(body, ctx, cons)
	if setter, ok := body.(interface{ SetBounds(geometry.Rect) }); ok {
		setter.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	}
	c.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return size
}

// rebuild replaces the pane's body with the viewer's current content pane.
func (c *fileViewerContent) rebuild() {
	c.ClearChildren()
	if body := c.fv.buildContentPane(); body != nil {
		c.AddChild(body)
	}
}

// Draw paints the body in the pane's local space.
func (c *fileViewerContent) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !c.IsVisible() || c.ChildCount() == 0 {
		return
	}
	body := c.ChildAt(0)
	canvas.PushTransform(c.Bounds().Min)
	widget.StampScreenOrigin(body, canvas)
	widget.DrawChild(body, ctx, canvas)
	canvas.PopTransform()
}

// Event forwards input to the body, translating pointer positions.
func (c *fileViewerContent) Event(ctx widget.Context, e event.Event) bool {
	if !c.IsVisible() || !c.IsEnabled() || c.ChildCount() == 0 {
		return false
	}
	body := c.ChildAt(0)
	local := e
	switch ev := e.(type) {
	case *event.MouseEvent:
		l := *ev
		l.Position = ev.Position.Sub(c.Bounds().Min)
		local = &l
	case *event.WheelEvent:
		l := *ev
		l.Position = ev.Position.Sub(c.Bounds().Min)
		local = &l
	}
	return body.Event(ctx, local)
}

// findNodeByID returns the node with the given ID in the tree, or nil.
func findNodeByID(node *treeview.TreeNode, id string) *treeview.TreeNode {
	if node == nil {
		return nil
	}
	if node.ID == id {
		return node
	}
	for _, c := range node.Children {
		if n := findNodeByID(c, id); n != nil {
			return n
		}
	}
	return nil
}

// buildFileTree reads a directory (bounded depth) into a treeview.TreeNode.
// Directories are branches; regular files are leaves. Hidden entries are
// skipped unless showHidden is set, symlinks are never followed, and the tree is
// sorted with directories first.
func buildFileTree(dir string, depth, maxDepth int, showHidden bool) *treeview.TreeNode {
	node := &treeview.TreeNode{ID: dir, Label: filepath.Base(dir), Expanded: depth == 0}
	if depth >= maxDepth {
		return node
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return node
	}
	var dirs, files []*treeview.TreeNode
	for _, entry := range entries {
		name := entry.Name()
		if !showHidden && strings.HasPrefix(name, ".") {
			continue
		}
		path := filepath.Join(dir, name)
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		if entry.IsDir() {
			dirs = append(dirs, buildFileTree(path, depth+1, maxDepth, showHidden))
			continue
		}
		if entry.Type().IsRegular() {
			files = append(files, &treeview.TreeNode{ID: path, Label: name, Data: path})
		}
	}
	sort.Slice(dirs, func(i, j int) bool { return strings.ToLower(dirs[i].Label) < strings.ToLower(dirs[j].Label) })
	sort.Slice(files, func(i, j int) bool { return strings.ToLower(files[i].Label) < strings.ToLower(files[j].Label) })
	node.Children = append(dirs, files...)
	return node
}

// defaultLanguageFor maps a file extension to a code language hint for the
// native code renderer. An empty result means the file is not treated as code.
func defaultLanguageFor(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go":
		return "go"
	case ".py":
		return "python"
	case ".js", ".mjs", ".cjs":
		return "javascript"
	case ".ts":
		return "typescript"
	case ".rs":
		return "rust"
	case ".sh", ".bash":
		return "bash"
	case ".yaml", ".yml":
		return "yaml"
	case ".toml":
		return "toml"
	case ".c", ".h":
		return "c"
	case ".cpp", ".cc", ".hpp":
		return "cpp"
	case ".java":
		return "java"
	case ".rb":
		return "ruby"
	case ".php":
		return "php"
	case ".swift":
		return "swift"
	case ".kt", ".kts":
		return "kotlin"
	case ".sql":
		return "sql"
	case ".xml":
		return "xml"
	default:
		return ""
	}
}

// prettyJSON reformats JSON bytes with two-space indentation. It returns the
// original bytes when the input is not valid JSON.
func prettyJSON(raw []byte) (string, error) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", err
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// Compile-time interface checks.
var (
	_ widget.Widget = (*FileViewerWidget)(nil)
	_ widget.Widget = (*fileViewerContent)(nil)
)
