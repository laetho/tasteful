package component

import (
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/gogpu/gg"
	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/render"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// DiffFile is one file's change in a unified `git diff`.
type DiffFile struct {
	OldPath string
	NewPath string
	Change  string // "M", "A", "D" or "R"
	Binary  bool
	Added   int
	Removed int
	Hunks   []DiffHunk
}

// DiffHunk is a single `@@ -a,b +c,d @@` hunk within a DiffFile.
type DiffHunk struct {
	OldStart int
	OldLines int
	NewStart int
	NewLines int
	Header   string
	Lines    []DiffLine
}

// DiffLine is one line of a hunk body.
type DiffLine struct {
	Kind      byte // '+', '-' or ' '
	Text      string
	Old, New  int
	NoNewline bool
}

var hunkHeaderRe = regexp.MustCompile(`^@@ -([0-9]+)(?:,([0-9]+))? \+([0-9]+)(?:,([0-9]+))? @@(.*)$`)

// ParseUnifiedDiff parses `git diff` output into a slice of [DiffFile]. It is
// tolerant of malformed input: it never panics and skips anything it cannot
// parse.
func ParseUnifiedDiff(s string) (out []DiffFile) {
	defer func() { _ = recover() }()

	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}

	var (
		cur                                         *DiffFile
		hunkIdx                                     = -1
		oldLine, newLine                            int
		addedFlag, deletedFlag, renamed, binaryFlag bool
	)

	finalize := func(f *DiffFile) {
		if f == nil {
			return
		}
		f.Binary = binaryFlag
		f.Change = changeOf(f, addedFlag, deletedFlag, renamed)
		out = append(out, *f)
	}

	for _, ln := range lines {
		switch {
		case strings.HasPrefix(ln, "diff --git "):
			finalize(cur)
			rest := strings.TrimPrefix(ln, "diff --git ")
			toks := splitDiffHeader(rest)
			if len(toks) < 2 {
				cur = nil
				continue
			}
			oldP := stripDiffPath(toks[0])
			newP := stripDiffPath(toks[1])
			cur = &DiffFile{OldPath: oldP, NewPath: newP}
			hunkIdx = -1
			oldLine, newLine = 0, 0
			addedFlag, deletedFlag, renamed, binaryFlag = false, false, false, false

		case cur == nil:
			// Skip anything before the first diff header.

		case strings.HasPrefix(ln, "new file mode"):
			addedFlag = true

		case strings.HasPrefix(ln, "deleted file mode"):
			deletedFlag = true

		case strings.HasPrefix(ln, "rename from"):
			renamed = true
			cur.OldPath = stripDiffPath(strings.TrimPrefix(ln, "rename from "))

		case strings.HasPrefix(ln, "rename to"):
			renamed = true
			cur.NewPath = stripDiffPath(strings.TrimPrefix(ln, "rename to "))

		case strings.HasPrefix(ln, "similarity index"):
			renamed = true

		case strings.HasPrefix(ln, "Binary files "), strings.HasPrefix(ln, "GIT binary patch"):
			binaryFlag = true

		case strings.HasPrefix(ln, "--- "):
			cur.OldPath = stripDiffPath(unquoteToken(strings.TrimPrefix(ln, "--- ")))

		case strings.HasPrefix(ln, "+++ "):
			cur.NewPath = stripDiffPath(unquoteToken(strings.TrimPrefix(ln, "+++ ")))

		case strings.HasPrefix(ln, "@@ "):
			h, ok := parseHunkHeader(ln)
			if ok {
				cur.Hunks = append(cur.Hunks, h)
				hunkIdx = len(cur.Hunks) - 1
				oldLine = h.OldStart
				newLine = h.NewStart
			} else {
				hunkIdx = -1
			}

		case hunkIdx >= 0 && len(ln) > 0 && isHunkBody(ln[0]):
			h := &cur.Hunks[hunkIdx]
			line := DiffLine{Kind: ln[0], Text: ln}
			switch ln[0] {
			case '+':
				line.New = newLine
				newLine++
				cur.Added++
			case '-':
				line.Old = oldLine
				oldLine++
				cur.Removed++
			case ' ':
				line.Old = oldLine
				line.New = newLine
				oldLine++
				newLine++
			}
			h.Lines = append(h.Lines, line)

		case hunkIdx >= 0 && strings.HasPrefix(ln, "\\ No newline at end of file"):
			h := &cur.Hunks[hunkIdx]
			if len(h.Lines) > 0 {
				h.Lines[len(h.Lines)-1].NoNewline = true
			}
		}
	}
	finalize(cur)
	return out
}

func isHunkBody(b byte) bool {
	return b == '+' || b == '-' || b == ' '
}

func parseHunkHeader(ln string) (DiffHunk, bool) {
	m := hunkHeaderRe.FindStringSubmatch(ln)
	if m == nil {
		return DiffHunk{}, false
	}
	oStart := atoi(m[1])
	oLines := 1
	if m[2] != "" {
		oLines = atoi(m[2])
	}
	nStart := atoi(m[3])
	nLines := 1
	if m[4] != "" {
		nLines = atoi(m[4])
	}
	return DiffHunk{
		OldStart: oStart,
		OldLines: oLines,
		NewStart: nStart,
		NewLines: nLines,
		Header:   ln,
	}, true
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func changeOf(f *DiffFile, added, deleted, renamed bool) string {
	if renamed {
		return "R"
	}
	if added {
		return "A"
	}
	if deleted {
		return "D"
	}
	oldNull := f.OldPath == "/dev/null"
	newNull := f.NewPath == "/dev/null"
	if oldNull && !newNull {
		return "A"
	}
	if !oldNull && newNull {
		return "D"
	}
	return "M"
}

// stripDiffPath strips the `a/` or `b/` prefix (and any surrounding quotes)
// git adds to paths in a diff.
func stripDiffPath(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		body := s[1 : len(s)-1]
		body = strings.ReplaceAll(body, `\"`, `"`)
		s = body
	}
	s = strings.TrimPrefix(s, "a/")
	s = strings.TrimPrefix(s, "b/")
	return s
}

func unquoteToken(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return strings.ReplaceAll(s[1:len(s)-1], `\"`, `"`)
	}
	return s
}

// splitDiffHeader splits a `diff --git` argument list on unquoted whitespace,
// honouring the double quotes git adds around paths that contain spaces.
func splitDiffHeader(s string) []string {
	var toks []string
	var cur strings.Builder
	inQuote := false
	escaped := false
	flush := func() {
		if cur.Len() > 0 {
			toks = append(toks, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		switch {
		case escaped:
			cur.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"':
			inQuote = !inQuote
		case r == ' ' || r == '\t':
			if inQuote {
				cur.WriteRune(r)
			} else {
				flush()
			}
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return toks
}

// DiffViewOption configures a [DiffView].
type DiffViewOption func(*diffViewOptions)

type diffViewOptions struct {
	context    int
	file       string
	maxLines   int
	hideHeader bool
}

// DiffViewContext sets the context line count used when collapsing runs of
// unchanged lines. Runs longer than 2×context are collapsed into a single
// "N unchanged lines" row. The default is 3.
func DiffViewContext(n int) DiffViewOption {
	return func(o *diffViewOptions) {
		if n >= 0 {
			o.context = n
		}
	}
}

// DiffViewFile restricts the view to a single file (matched against the old or
// new path). The label reports the number of files actually shown.
func DiffViewFile(path string) DiffViewOption {
	return func(o *diffViewOptions) { o.file = path }
}

// DiffViewHideFileHeader omits the per-file header row, for a view embedded
// where the file is already named (a file list that shows the selected file's
// diff below it).
func DiffViewHideFileHeader() DiffViewOption {
	return func(o *diffViewOptions) { o.hideHeader = true }
}

// DiffViewMaxLines truncates the rendered rows to at most n rows, appending a
// final "… N more lines" row. A non-positive value disables truncation.
func DiffViewMaxLines(n int) DiffViewOption {
	return func(o *diffViewOptions) { o.maxLines = n }
}

const diffGutterGap float32 = 14 // gap between the line-number gutter and code

// DiffView renders a unified git diff: a header row per file (change letter,
// path, +N −M), the hunk headers, and the hunk lines with a line-number gutter.
// Added lines are tinted [tasteful.ColorScheme.SyncOK], removed lines
// [tasteful.ColorScheme.Danger]. It is a passive, non-focusable view; scrolling
// is handled by the parent. Long lines are clipped (never wrapped).
func DiffView(theme *tasteful.Theme, patch string, opts ...DiffViewOption) *DiffViewWidget {
	cfg := diffViewOptions{context: 3}
	for _, opt := range opts {
		opt(&cfg)
	}
	files := ParseUnifiedDiff(patch)
	if cfg.file != "" {
		files = filterFiles(files, cfg.file)
	}
	fontSize := theme.FontSize(tasteful.SizeSecondary)
	w := &DiffViewWidget{
		theme:    theme,
		opts:     cfg,
		files:    files,
		family:   theme.Mono(),
		fontSize: fontSize,
		lineH:    fontSize * 1.45,
	}
	w.measure = diffMeasureText(fontSize, w.family)
	w.SetVisible(true)
	w.SetEnabled(true)
	w.computeGutter()
	w.buildRows()
	return w
}

func filterFiles(files []DiffFile, path string) []DiffFile {
	if path == "" {
		return files
	}
	var out []DiffFile
	for _, f := range files {
		if f.OldPath == path || f.NewPath == path {
			out = append(out, f)
		}
	}
	return out
}

// DiffViewWidget is the rendered diff view (see [DiffView]).
type DiffViewWidget struct {
	widget.WidgetBase

	theme    *tasteful.Theme
	opts     diffViewOptions
	files    []DiffFile
	family   string
	fontSize float32
	lineH    float32
	measure  func(string) float32

	// Geometry cached after the diff is parsed.
	gutterW float32
	oldColW float32
	newColW float32
	digitW  float32

	// rows holds the flattened, collapsed and truncated rows to draw. It is
	// populated by buildRows.
	rows    []diffViewRow
	maxRowW float32
}

var _ a11y.Accessible = (*DiffViewWidget)(nil)

// diffRowKind selects how a row is drawn.
type diffRowKind int

const (
	diffRowFile diffRowKind = iota
	diffRowHunk
	diffRowLine
	diffRowCollapse
	diffRowMore
)

type diffViewRow struct {
	kind   diffRowKind
	file   *DiffFile
	hunk   *DiffHunk
	line   *DiffLine
	count  int
	height float32
	width  float32
}

// computeGutter measures the widest line numbers so the gutter width is stable
// across a hunk.
func (w *DiffViewWidget) computeGutter() {
	maxOld, maxNew := 0, 0
	for _, f := range w.files {
		for _, h := range f.Hunks {
			for _, l := range h.Lines {
				if l.Old > maxOld {
					maxOld = l.Old
				}
				if l.New > maxNew {
					maxNew = l.New
				}
			}
		}
	}
	w.digitW = w.fontSize * 0.6
	w.oldColW = float32(digitCount(maxOld)) * w.digitW
	w.newColW = float32(digitCount(maxNew)) * w.digitW
	w.gutterW = tasteful.SpaceS + w.oldColW + tasteful.SpaceXS + w.newColW + diffGutterGap
}

// buildRows flattens the parsed files into the rows that are drawn, applying
// context collapsing and MaxLines truncation.
func (w *DiffViewWidget) buildRows() {
	w.rows = w.rows[:0]
	lineH := w.lineH
	if lineH <= 0 {
		lineH = w.fontSize * 1.45
	}

	for fi := range w.files {
		f := &w.files[fi]
		if !w.opts.hideHeader {
			headerH := lineH + tasteful.SpaceS
			w.rows = append(w.rows, diffViewRow{kind: diffRowFile, file: f, height: headerH})
		}

		for hi := range f.Hunks {
			hh := &f.Hunks[hi]
			w.rows = append(w.rows, diffViewRow{kind: diffRowHunk, hunk: hh, height: lineH})
			lines := hh.Lines
			i, n := 0, len(lines)
			for i < n {
				if lines[i].Kind == ' ' {
					j := i
					for j < n && lines[j].Kind == ' ' {
						j++
					}
					run := j - i
					if run > 2*w.opts.context {
						w.rows = append(w.rows, diffViewRow{kind: diffRowCollapse, count: run, height: lineH})
					} else {
						for k := i; k < j; k++ {
							w.rows = append(w.rows, diffViewRow{kind: diffRowLine, line: &lines[k], height: lineH})
						}
					}
					i = j
				} else {
					w.rows = append(w.rows, diffViewRow{kind: diffRowLine, line: &lines[i], height: lineH})
					i++
				}
			}
		}
	}

	if w.opts.maxLines > 0 && len(w.rows) > w.opts.maxLines {
		remaining := len(w.rows) - w.opts.maxLines
		w.rows = w.rows[:w.opts.maxLines]
		w.rows = append(w.rows, diffViewRow{kind: diffRowMore, count: remaining, height: lineH})
	}

	w.maxRowW = 0
	for i := range w.rows {
		w.rows[i].width = w.rowWidth(&w.rows[i])
		if w.rows[i].width > w.maxRowW {
			w.maxRowW = w.rows[i].width
		}
	}
}

func (w *DiffViewWidget) rowWidth(r *diffViewRow) float32 {
	switch r.kind {
	case diffRowFile:
		f := r.file
		path := f.NewPath
		if path == "" {
			path = f.OldPath
		}
		counts := "+" + strconv.Itoa(f.Added) + " −" + strconv.Itoa(f.Removed)
		return tasteful.SpaceS*2 + w.measure(f.Change) + tasteful.SpaceXS + w.measure(path) + tasteful.SpaceXS + w.measure(counts)
	case diffRowHunk:
		return tasteful.SpaceS*2 + w.measure(r.hunk.Header)
	case diffRowLine:
		return w.gutterW + w.measure(r.line.Text) + tasteful.SpaceS
	case diffRowCollapse:
		return tasteful.SpaceS*2 + w.measure(collapseText(r.count))
	case diffRowMore:
		return tasteful.SpaceS*2 + w.measure(moreText(r.count))
	}
	return 0
}

// Layout reports the sum of the row heights for the given width, honouring the
// parent's width constraint (the view clips, never wraps).
func (w *DiffViewWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	height := float32(0)
	for _, r := range w.rows {
		height += r.height
	}
	width := c.MaxWidth
	if width <= 0 || width >= geometry.Infinity {
		width = w.maxRowW
	}
	size := c.Constrain(geometry.Sz(width, height))
	w.SetBounds(geometry.FromPointSize(w.Position(), size))
	return size
}

// Draw paints every row.
func (w *DiffViewWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	b := w.Bounds()
	if b.IsEmpty() || !w.IsVisible() {
		return
	}
	canvas.PushClip(b)
	defer canvas.PopClip()
	cs := colorsOf(w.theme)
	// The view owns its surface: the add/remove tints are translucent, so on
	// an unknown parent background they could leave the theme's text unreadable.
	canvas.DrawRect(b, cs.Background)

	y := b.Min.Y
	for i := range w.rows {
		r := &w.rows[i]
		switch r.kind {
		case diffRowFile:
			w.drawFileHeader(canvas, b, r, y, cs)
		case diffRowHunk:
			w.drawHunkHeader(canvas, b, r, y, cs)
		case diffRowLine:
			w.drawLine(canvas, b, r, y, cs)
		case diffRowCollapse:
			w.drawText(canvas, collapseText(r.count), geometry.NewRect(b.Min.X+tasteful.SpaceS, y, b.Width(), r.height), cs.TextSecondary, widget.TextAlignLeft)
		case diffRowMore:
			w.drawText(canvas, moreText(r.count), geometry.NewRect(b.Min.X+tasteful.SpaceS, y, b.Width(), r.height), cs.TextSecondary, widget.TextAlignLeft)
		}
		y += r.height
	}
}

func (w *DiffViewWidget) drawFileHeader(canvas widget.Canvas, b geometry.Rect, r *diffViewRow, y float32, cs tasteful.ColorScheme) {
	rect := geometry.NewRect(b.Min.X, y, b.Width(), r.height)
	canvas.DrawRect(rect, cs.SurfaceVariant)

	f := r.file
	letter := f.Change
	padX := tasteful.SpaceS

	x := b.Min.X + padX
	lw := w.measure(letter)
	w.drawText(canvas, letter, geometry.NewRect(x, y, lw, r.height), changeColor(cs, letter), widget.TextAlignLeft)
	x += lw + tasteful.SpaceXS

	path := f.NewPath
	if path == "" {
		path = f.OldPath
	}
	pw := w.measure(path)
	w.drawText(canvas, path, geometry.NewRect(x, y, pw, r.height), cs.Text, widget.TextAlignLeft)

	right := b.Min.X + b.Width() - padX
	removedStr := "−" + strconv.Itoa(f.Removed)
	remW := w.measure(removedStr)
	w.drawText(canvas, removedStr, geometry.NewRect(right-remW, y, remW, r.height), cs.Danger, widget.TextAlignRight)
	right -= remW + tasteful.SpaceXS
	addedStr := "+" + strconv.Itoa(f.Added)
	addW := w.measure(addedStr)
	w.drawText(canvas, addedStr, geometry.NewRect(right-addW, y, addW, r.height), cs.SyncOK, widget.TextAlignRight)

	canvas.DrawRect(geometry.NewRect(b.Min.X, y+r.height-1, b.Width(), 1), cs.Divider)
}

func (w *DiffViewWidget) drawHunkHeader(canvas widget.Canvas, b geometry.Rect, r *diffViewRow, y float32, cs tasteful.ColorScheme) {
	canvas.DrawRect(geometry.NewRect(b.Min.X, y, b.Width(), 1), cs.Divider)
	tw := w.measure(r.hunk.Header)
	w.drawText(canvas, r.hunk.Header, geometry.NewRect(b.Min.X+tasteful.SpaceS, y, tw, r.height), cs.TextSecondary, widget.TextAlignLeft)
}

func (w *DiffViewWidget) drawLine(canvas widget.Canvas, b geometry.Rect, r *diffViewRow, y float32, cs tasteful.ColorScheme) {
	rect := geometry.NewRect(b.Min.X, y, b.Width(), r.height)
	line := r.line

	bg := cs.Surface
	switch line.Kind {
	case '+':
		bg = cs.SyncOK.WithAlpha(0.12)
	case '-':
		bg = cs.Danger.WithAlpha(0.12)
	}
	canvas.DrawRect(rect, bg)

	// Gutter: old then new line numbers, right-aligned.
	gx := b.Min.X + tasteful.SpaceS
	if line.Old > 0 {
		s := strconv.Itoa(line.Old)
		sw := w.measure(s)
		w.drawText(canvas, s, geometry.NewRect(gx, y, sw, r.height), cs.TextSecondary, widget.TextAlignRight)
	}
	nx := gx + w.oldColW + tasteful.SpaceXS
	if line.New > 0 {
		s := strconv.Itoa(line.New)
		sw := w.measure(s)
		w.drawText(canvas, s, geometry.NewRect(nx, y, sw, r.height), cs.TextSecondary, widget.TextAlignRight)
	}

	// Sign marker then the body.
	codeX := b.Min.X + w.gutterW
	text := line.Text
	if text == "" {
		return
	}
	sign := text[0]
	body := text
	if sign == '+' || sign == '-' || sign == ' ' {
		body = text[1:]
		signColor := cs.Text
		switch sign {
		case '+':
			signColor = cs.SyncOK
		case '-':
			signColor = cs.Danger
		}
		sw := w.measure(string(sign))
		w.drawText(canvas, string(sign), geometry.NewRect(codeX, y, sw, r.height), signColor, widget.TextAlignLeft)
		codeX += sw
	}
	if body != "" {
		bw := w.measure(body)
		w.drawText(canvas, body, geometry.NewRect(codeX, y, bw, r.height), cs.Text, widget.TextAlignLeft)
	}
}

// drawText renders text in the theme's monospace family when the canvas
// supports styled text, falling back to the canvas default otherwise.
func (w *DiffViewWidget) drawText(canvas widget.Canvas, text string, rect geometry.Rect, color widget.Color, align widget.TextAlign) {
	if text == "" {
		return
	}
	if sd, ok := canvas.(widget.StyledTextDrawer); ok && w.family != "" {
		sd.DrawStyledText(text, rect, widget.TextStyle{
			FontFamily: w.family,
			FontSize:   w.fontSize,
			Color:      color,
			Align:      align,
		})
		return
	}
	canvas.DrawText(text, rect, w.fontSize, color, false, align)
}

func changeColor(cs tasteful.ColorScheme, change string) widget.Color {
	switch change {
	case "A":
		return cs.SyncOK
	case "M":
		return cs.SyncBusy
	case "D":
		return cs.Danger
	case "R":
		return cs.TextSecondary
	}
	return cs.TextSecondary
}

func collapseText(n int) string {
	if n == 1 {
		return "1 unchanged line"
	}
	return strconv.Itoa(n) + " unchanged lines"
}

func moreText(n int) string {
	return "… " + strconv.Itoa(n) + " more lines"
}

func digitCount(n int) int {
	if n <= 0 {
		return 1
	}
	c := 0
	for n > 0 {
		n /= 10
		c++
	}
	return c
}

// AccessibilityRole reports the group role.
func (w *DiffViewWidget) AccessibilityRole() a11y.Role { return a11y.RoleGroup }

// AccessibilityLabel reports "Diff of N files".
func (w *DiffViewWidget) AccessibilityLabel() string {
	return "Diff of " + strconv.Itoa(len(w.files)) + " files"
}

// AccessibilityHint is empty; the view is passive.
func (w *DiffViewWidget) AccessibilityHint() string { return "" }

// AccessibilityValue is empty.
func (w *DiffViewWidget) AccessibilityValue() string { return "" }

// AccessibilityState reports default accessibility state.
func (w *DiffViewWidget) AccessibilityState() a11y.State { return a11y.State{} }

// AccessibilityActions returns none; the view is not interactive.
func (w *DiffViewWidget) AccessibilityActions() []a11y.Action { return nil }

// Event ignores all input; the view is not focusable.
func (w *DiffViewWidget) Event(widget.Context, event.Event) bool { return false }

// Children returns nil; the view paints itself.
func (w *DiffViewWidget) Children() []widget.Widget { return nil }

// diffMeasure is the reusable measurement canvas for diff text.
var diffMeasure struct {
	sync.Mutex
	canvas widget.Canvas
}

// diffMeasureText returns a measure function for text at the given size and
// family, backed by the same canvas the draw path uses. When the family is
// non-empty and the canvas supports styled text, the monospace face is used so
// the measured widths agree with what is drawn.
func diffMeasureText(size float32, family string) func(string) float32 {
	diffMeasure.Lock()
	defer diffMeasure.Unlock()
	if diffMeasure.canvas == nil {
		diffMeasure.canvas = render.NewCanvas(gg.NewContext(1, 1), 1, 1)
	}
	c := diffMeasure.canvas
	if sd, ok := c.(widget.StyledTextDrawer); ok && family != "" {
		style := widget.TextStyle{FontFamily: family, FontSize: size}
		return func(s string) float32 { return sd.MeasureStyledText(s, style) }
	}
	return func(s string) float32 { return c.MeasureText(s, size, false) }
}
