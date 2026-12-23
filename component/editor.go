package component

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogpu/editor/document"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// The Editor is a multi-line, syntax-highlighted, editable code view in the
// Tasteful design language. Unlike the read-only [Code] block it takes keyboard
// input, and unlike [TextArea] it is backed by the gogpu/editor piece-table
// document model (undo/redo via ChangeSet.Invert) rather than a bare string.
//
// This is the first step toward a Monaco-style editor: it renders logical lines
// (one row per \n, a line-number gutter, no soft wrapping) and keeps the model
// as the source of truth so undo/redo is lossless.

const (
	// editorMinLines is the default minimum visible line count.
	editorMinLines = 6
	// editorMaxLines is the default visible line cap; content past it scrolls.
	editorMaxLines = 24
	// editorLineRatio sets the line height as a multiple of the font size.
	editorLineRatio = 1.45
	// editorGutterGap is the gap between the line-number gutter and the code.
	editorGutterGap float32 = 14
	// editorCaretBlinkPeriod is one full on/off cycle of the focused caret.
	editorCaretBlinkPeriod = tasteful.MotionLoop
)

// editorConfig holds the resolved options for an [Editor].
type editorConfig struct {
	value       state.Signal[string]
	placeholder string
	lang        string
	minLines    int
	maxLines    int
	paddingH    float32
	paddingV    float32
	readOnly    bool
	bare        bool
	label       string
	tabWidth    int
	onChange    func(string)
	onSubmit    func(string)
}

// EditorOption configures an [Editor].
type EditorOption func(*editorConfig)

// EditorValue binds the editor to a reactive signal for two-way data binding.
// When the user edits, the signal is updated; when set externally, the editor
// reflects the change.
func EditorValue(sig state.Signal[string]) EditorOption {
	return func(c *editorConfig) { c.value = sig }
}

// EditorPlaceholder sets the hint shown while the buffer is empty and unfocused.
func EditorPlaceholder(s string) EditorOption {
	return func(c *editorConfig) { c.placeholder = s }
}

// EditorLanguage selects the language passed to [tasteful.CodeHighlighter] for
// syntax colours. An empty language renders plain text. The gutter is always
// shown.
func EditorLanguage(lang string) EditorOption {
	return func(c *editorConfig) { c.lang = lang }
}

// EditorMinLines sets the minimum visible line count (default 6). The editor
// grows with the content up to [EditorMaxLines] and then scrolls.
func EditorMinLines(n int) EditorOption {
	return func(c *editorConfig) {
		if n > 0 {
			c.minLines = n
		}
	}
}

// EditorMaxLines caps the drawn line count (default 24); content past it scrolls.
func EditorMaxLines(n int) EditorOption {
	return func(c *editorConfig) {
		if n > 0 {
			c.maxLines = n
		}
	}
}

// EditorPadding sets the content padding in logical pixels. Default is SpaceSM
// (12) horizontal and SpaceS (8) vertical.
func EditorPadding(h, v float32) EditorOption {
	return func(c *editorConfig) { c.paddingH = h; c.paddingV = v }
}

// EditorReadOnly renders the editor as selectable but not editable: the text can
// be selected and copied yet typing, Backspace, Delete, Enter, paste and cut are
// ignored, and no caret is shown.
func EditorReadOnly() EditorOption {
	return func(c *editorConfig) { c.readOnly = true }
}

// EditorBare draws the editor without the surface fill, input border or focus
// ring, so it embeds into a surrounding surface instead of painting a second
// frame. Padding stays configurable.
func EditorBare() EditorOption {
	return func(c *editorConfig) { c.bare = true }
}

// EditorLabel sets the accessibility label for the editor.
func EditorLabel(s string) EditorOption {
	return func(c *editorConfig) { c.label = s }
}

// EditorTabWidth sets the number of spaces a tab is rendered as (default 4).
func EditorTabWidth(n int) EditorOption {
	return func(c *editorConfig) {
		if n > 1 {
			c.tabWidth = n
		}
	}
}

// EditorOnSubmit sets a callback invoked on Enter. When set, Enter submits and
// Shift+Enter inserts a newline; when unset (the default) Enter inserts a
// newline so the editor edits code without a submit.
func EditorOnSubmit(fn func(string)) EditorOption {
	return func(c *editorConfig) { c.onSubmit = fn }
}

// EditorOnChange sets a callback invoked with the buffer text after every edit.
func EditorOnChange(fn func(string)) EditorOption {
	return func(c *editorConfig) { c.onChange = fn }
}

// Editor is a syntax-highlighted, editable multi-line code view styled with the
// Tasteful design language. It supports typing, selection, clipboard, arrow /
// Home / End / Up / Down navigation and Ctrl+Z / Ctrl+Y (or Ctrl+Shift+Z)
// undo/redo backed by the gogpu/editor piece-table model.
//
// The buffer is the source of truth; a bound signal mirrors it. A nil theme uses
// the default light palette.
func Editor(theme *tasteful.Theme, opts ...EditorOption) *EditorWidget {
	cfg := editorConfig{minLines: editorMinLines, maxLines: editorMaxLines, paddingH: tasteful.SpaceSM, paddingV: tasteful.SpaceS, tabWidth: 4}
	for _, o := range opts {
		o(&cfg)
	}
	if cfg.value == nil {
		cfg.value = state.NewSignal[string]("")
	}
	initial := cfg.value.Get()
	ed := &EditorWidget{
		theme:     theme,
		cfg:       cfg,
		cs:        colorsOf(theme),
		fontSize:  0,
		model:     document.NewModel(document.NewText([]byte(initial))),
		selHead:   len(initial),
		selAnchor: len(initial),
	}
	ed.SetVisible(true)
	ed.SetEnabled(true)
	ed.version = ^uint64(0) // force the first sync to refresh.
	ed.install()
	return ed
}

// EditorWidget is the [Editor] implementation.
type EditorWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   editorConfig
	cs    tasteful.ColorScheme

	model *document.Model

	// Selection in UTF-8 byte offsets into the current snapshot. selHead is the
	// active end (the caret); selAnchor is the fixed end, equal to selHead when
	// the selection is collapsed.
	selHead   int
	selAnchor int
	cursorCol int // desired column (bytes) preserved across Up/Down

	// Scroll state.
	scrollTop int     // first visible line index
	scrollX   float32 // horizontal pixel offset into the current line

	// Layout cache, rebuilt when the model version changes.
	version   uint64
	lineCount int
	linePos   []int
	lines     [][]tasteful.Run
	gutterW   float32

	// lineInConstruct[i] records whether line i starts inside a multi-line
	// comment or string, from the last full highlight. It lets highlightLines
	// re-highlight incrementally from a changed line without starting the lexer
	// in the wrong state.
	lineInConstruct []bool

	// dirtyLine is the first line whose highlight is stale after an edit, or -1
	// when the whole buffer must be re-highlighted (a language/theme change or a
	// full buffer replacement). syncModel uses it to re-highlight only from that
	// line onward, reusing the cached lines before it, instead of re-tokenizing
	// the whole buffer on every keystroke.
	dirtyLine int

	undo []editorEdit
	redo []editorEdit

	hovered    bool
	fontSize   float32
	blinkFrom  time.Time
	caretShown bool
	dragging   bool
	syncing    bool

	keyPreHandler func(widget.Context, *event.KeyEvent) bool
	focusOwner    widget.Widget
	unsubModel    func()
}

// editorEdit records one applied change for undo/redo. before is the snapshot
// the change was built on and after is the result; changes maps before->after.
type editorEdit struct {
	before    *document.Text
	after     *document.Text
	changes   *document.ChangeSet
	selBefore [2]int // anchor, head
	selAfter  [2]int
}

// Compile-time interface checks.
var (
	_ widget.Widget          = (*EditorWidget)(nil)
	_ widget.Focusable       = (*EditorWidget)(nil)
	_ widget.AnimationTicker = (*EditorWidget)(nil)
)

// install binds the model-to-signal direction. The signal-to-model direction is
// lazy (syncFromSignal) so an external write is reflected without a subscription
// loop; model.Subscribe keeps the signal in sync with every real edit.
func (e *EditorWidget) install() {
	e.unsubModel = e.model.Subscribe(func(_ *document.Text, next *document.Text, tx document.Transaction) {
		if tx.Changes != nil && !tx.Changes.Empty() {
			e.publish(string(next.Bytes()))
		}
	})
}

// publish writes the current buffer to the bound signal and fires OnChange.
func (e *EditorWidget) publish(text string) {
	if e.cfg.value != nil && !e.syncing {
		e.syncing = true
		e.cfg.value.Set(text)
		e.syncing = false
	}
	if e.cfg.onChange != nil {
		e.cfg.onChange(text)
	}
}

// syncFromSignal reflects an external signal write into the model.
func (e *EditorWidget) syncFromSignal() {
	if e.cfg.value == nil || e.syncing {
		return
	}
	v := e.cfg.value.Get()
	if v == string(e.model.Text().Bytes()) {
		return
	}
	e.SetText(v)
}

// syncModel refreshes the layout cache from the model when its version changed.
func (e *EditorWidget) syncModel() {
	t := e.model.Text()
	if t.Version() == e.version {
		return
	}
	e.version = t.Version()
	e.lineCount = t.LineCount()
	if e.lineCount < 1 {
		e.lineCount = 1
	}
	if cap(e.linePos) < e.lineCount {
		e.linePos = make([]int, e.lineCount)
	}
	e.linePos = e.linePos[:e.lineCount]
	for i := 0; i < e.lineCount; i++ {
		e.linePos[i] = t.LineStart(i)
	}
	th := e.theme
	if th == nil {
		th = tasteful.New()
	}
	if e.cfg.lang != "" {
		e.highlightLines(th)
	} else {
		e.lines = e.lines[:0]
		for i := 0; i < e.lineCount; i++ {
			e.lines = append(e.lines, []tasteful.Run{{Text: string(t.Line(i)), Color: e.cs.Text, HasColor: true}})
		}
		e.lineInConstruct = e.lineInConstruct[:0]
		if cap(e.lineInConstruct) < e.lineCount {
			e.lineInConstruct = make([]bool, e.lineCount)
		}
		e.lineInConstruct = e.lineInConstruct[:e.lineCount]
		e.dirtyLine = -1
	}
	if len(e.lines) < e.lineCount {
		for len(e.lines) < e.lineCount {
			e.lines = append(e.lines, nil)
		}
	}
	if len(e.lineInConstruct) < e.lineCount {
		for len(e.lineInConstruct) < e.lineCount {
			e.lineInConstruct = append(e.lineInConstruct, false)
		}
	}
	e.gutterW = editorGutterWidth(e.lineCount, e.font())
	e.clampCaret()
}

// highlightLines fills e.lines with the syntax-highlighted code. When dirtyLine
// is >= 0 it re-highlights only from that line onward (reusing the cached lines
// before it), which keeps a keystroke from re-tokenizing the whole buffer. When
// dirtyLine is -1, or the change touches a line inside a multi-line construct,
// it re-highlights the whole buffer.
func (e *EditorWidget) highlightLines(th *tasteful.Theme) {
	code := string(e.model.Text().Bytes())
	start := e.dirtyLine
	if start < 0 {
		start = 0
	}
	if start > 0 && e.lineStartsInConstruct(start) {
		// The edit line begins inside a multi-line construct (a comment or
		// string that began on an earlier line), so re-highlighting from start
		// would begin the lexer in the wrong state. Fall back to the whole buffer
		// so the construct stays correct.
		start = 0
	}
	if start == 0 {
		res := tasteful.CodeHighlighter.Highlight(code, e.cfg.lang, th)
		e.lines = res.Lines
		e.lineInConstruct = res.InConstruct
		e.dirtyLine = -1
		return
	}
	// Re-highlight from start onward using a fresh tokenise on the substring,
	// which begins in the lexer's root state (correct because line start does not
	// begin inside a multi-line construct).
	startByte := e.linePos[start]
	res := tasteful.CodeHighlighter.Highlight(code[startByte:], e.cfg.lang, th)
	from := res.Lines
	fromConstruct := res.InConstruct
	// Merge: keep the cached lines/construct state before start, take the fresh
	// values after.
	if len(e.lines) < start {
		e.lines = append(e.lines, make([][]tasteful.Run, start-len(e.lines))...)
	}
	e.lines = append(e.lines[:start], from...)
	if len(e.lineInConstruct) < start {
		e.lineInConstruct = append(e.lineInConstruct, make([]bool, start-len(e.lineInConstruct))...)
	}
	e.lineInConstruct = append(e.lineInConstruct[:start], fromConstruct...)
	e.dirtyLine = -1
}

// lineStartsInConstruct reports whether line i starts inside a multi-line
// construct (a comment or string that began on an earlier line), using the state
// recorded by the last full highlight.
func (e *EditorWidget) lineStartsInConstruct(i int) bool {
	if i < 0 || i >= len(e.lineInConstruct) {
		return false
	}
	return e.lineInConstruct[i]
}

// valueString returns the current buffer text.
func (e *EditorWidget) valueString() string { return string(e.model.Text().Bytes()) }

// Value returns the current buffer text.
func (e *EditorWidget) Value() string { return string(e.model.Text().Bytes()) }

// Text returns the immutable model snapshot.
func (e *EditorWidget) Text() *document.Text { return e.model.Text() }

// SetText replaces the whole buffer and resets the caret to the end. It is the
// programmatic entry point for seeding the editor. Undo/redo history is cleared.
func (e *EditorWidget) SetText(s string) {
	e.replaceAll(s)
}

// SetValue is an alias for [EditorWidget.SetText].
func (e *EditorWidget) SetValue(s string) { e.replaceAll(s) }

func (e *EditorWidget) replaceAll(s string) {
	e.syncing = true
	t := e.model.Text()
	chs := document.NewChangeSet(t, document.ChangeSpec{From: 0, To: t.Len(), Insert: []byte(s)})
	if _, err := e.model.Apply(&document.Transaction{Changes: chs, BaseVersion: t.Version(), UserEvent: "input.reset"}); err == nil {
		e.undo = nil
		e.redo = nil
	}
	n := e.model.Text().Len()
	e.selHead, e.selAnchor = n, n
	e.cursorCol = e.byteCol(n)
	e.syncing = false
	e.publish(e.valueString())
	e.dirtyLine = 0
	e.syncModel()
	e.MarkNeedsLayout()
	e.SetNeedsRedraw(true)
}

// SetScheme updates the colour scheme after construction so an owning app that
// resolves its theme lazily can repaint without rebuilding.
func (e *EditorWidget) SetScheme(cs tasteful.ColorScheme) {
	e.cs = cs
	e.SetNeedsRedraw(true)
}

// SetStyle updates the theme and text size then re-measures.
func (e *EditorWidget) SetStyle(theme *tasteful.Theme, fontSize float32) {
	e.theme = theme
	e.cs = colorsOf(theme)
	e.fontSize = fontSize
	e.dirtyLine = -1
	e.syncModel()
	e.MarkNeedsLayout()
	e.SetNeedsRedraw(true)
}

// SetLanguage changes the syntax language at runtime.
func (e *EditorWidget) SetLanguage(lang string) {
	if e.cfg.lang == lang {
		return
	}
	e.cfg.lang = lang
	e.version = ^uint64(0)
	e.dirtyLine = -1
	e.syncModel()
	e.MarkNeedsLayout()
	e.SetNeedsRedraw(true)
}

// SetPlaceholder changes the hint shown while the buffer is empty.
func (e *EditorWidget) SetPlaceholder(s string) {
	if e.cfg.placeholder == s {
		return
	}
	e.cfg.placeholder = s
	e.SetNeedsRedraw(true)
}

// SetReadOnly toggles editable state at runtime.
func (e *EditorWidget) SetReadOnly(v bool) {
	e.cfg.readOnly = v
	e.SetNeedsRedraw(true)
}

// SetFocusOwner names the widget to focus when the editor is clicked.
func (e *EditorWidget) SetFocusOwner(owner widget.Widget) { e.focusOwner = owner }

// SetKeyPreHandler installs a hook called before the editor's own key handling;
// returning true consumes the key (for a completion popup).
func (e *EditorWidget) SetKeyPreHandler(fn func(widget.Context, *event.KeyEvent) bool) {
	e.keyPreHandler = fn
}

// SetMinLines adjusts the minimum visible line count after construction.
func (e *EditorWidget) SetMinLines(n int) {
	if n > 0 {
		e.cfg.minLines = n
		e.MarkNeedsLayout()
		e.SetNeedsRedraw(true)
	}
}

// CaretIndex returns the caret byte offset, clamped to the buffer.
func (e *EditorWidget) CaretIndex() int {
	e.clampCaret()
	return e.selHead
}

// SetCaretIndex moves the caret to a byte offset, clamped to the buffer.
func (e *EditorWidget) SetCaretIndex(i int) {
	e.clampCaret()
	n := e.model.Text().Len()
	if i < 0 {
		i = 0
	}
	if i > n {
		i = n
	}
	e.selHead, e.selAnchor = i, i
	e.cursorCol = e.byteCol(i)
	e.ensureCaretVisible()
	e.MarkNeedsLayout()
	e.SetNeedsRedraw(true)
}

// CaretXY returns the caret's x,y within the content area (after the gutter).
func (e *EditorWidget) CaretXY() (float32, float32) {
	e.clampCaret()
	return e.caretXY(e.contentRect(), e.lineH())
}

// CaretAnchorRect returns a window-space rectangle at the caret for anchoring an
// overlay (completion popup) via [PopupMenuWidget.OpenAt].
func (e *EditorWidget) CaretAnchorRect() geometry.Rect {
	x, y := e.CaretXY()
	o := e.ScreenOrigin()
	b := e.Bounds()
	wx := o.X + x - b.Min.X
	wy := o.Y + y - b.Min.Y
	return geometry.Rect{
		Min: geometry.Pt(wx, wy),
		Max: geometry.Pt(wx+1, wy+e.lineH()),
	}
}

// ReplaceRange replaces the bytes in the half-open [start,end) range with text and
// places the caret after the inserted text. Offsets are clamped to the buffer.
func (e *EditorWidget) ReplaceRange(start, end int, text string) {
	t := e.model.Text()
	start = clampInt(start, 0, t.Len())
	end = clampInt(end, start, t.Len())
	chs := document.NewChangeSet(t, document.ChangeSpec{From: start, To: end, Insert: []byte(text)})
	newHead := start + len(text)
	e.applyChange(chs, t, [2]int{e.selAnchor, e.selHead}, [2]int{newHead, newHead}, "input.complete")
}

// SelectedText returns the selected text, or "" when nothing is selected.
func (e *EditorWidget) SelectedText() string {
	s, n, ok := e.selRange()
	if !ok {
		return ""
	}
	return string(e.model.Text().Bytes()[s:n])
}

// SelectAll selects the whole buffer.
func (e *EditorWidget) SelectAll() {
	n := e.model.Text().Len()
	e.selAnchor, e.selHead = 0, n
	e.cursorCol = e.byteCol(n)
	e.SetNeedsRedraw(true)
}

// Undo reverts the last edit and reports whether one was reverted.
func (e *EditorWidget) Undo() bool {
	if len(e.undo) == 0 {
		return false
	}
	ed := e.undo[len(e.undo)-1]
	e.undo = e.undo[:len(e.undo)-1]
	inv := ed.changes.Invert(ed.before)
	cur := e.model.Text()
	startSel := document.SingleSelection(e.selAnchor, e.selHead)
	endSel := document.SingleSelection(ed.selBefore[0], ed.selBefore[1])
	if _, err := e.model.Apply(&document.Transaction{Changes: inv, BaseVersion: cur.Version(), StartSelection: &startSel, Selection: &endSel, UserEvent: "undo"}); err != nil {
		return false
	}
	e.redo = append(e.redo, ed)
	e.selHead, e.selAnchor = ed.selBefore[1], ed.selBefore[0]
	e.cursorCol = e.byteCol(e.selHead)
	e.clampCaret()
	e.setDirtyLine(inv, cur)
	e.syncModel()
	e.MarkNeedsLayout()
	e.SetNeedsRedraw(true)
	return true
}

// Redo reapplies the last undone edit and reports whether one was redone.
func (e *EditorWidget) Redo() bool {
	if len(e.redo) == 0 {
		return false
	}
	ed := e.redo[len(e.redo)-1]
	e.redo = e.redo[:len(e.redo)-1]
	cur := e.model.Text()
	startSel := document.SingleSelection(e.selAnchor, e.selHead)
	endSel := document.SingleSelection(ed.selAfter[0], ed.selAfter[1])
	if _, err := e.model.Apply(&document.Transaction{Changes: ed.changes, BaseVersion: cur.Version(), StartSelection: &startSel, Selection: &endSel, UserEvent: "redo"}); err != nil {
		return false
	}
	e.undo = append(e.undo, ed)
	e.selHead, e.selAnchor = ed.selAfter[1], ed.selAfter[0]
	e.cursorCol = e.byteCol(e.selHead)
	e.clampCaret()
	e.setDirtyLine(ed.changes, cur)
	e.syncModel()
	e.MarkNeedsLayout()
	e.SetNeedsRedraw(true)
	return true
}

// font returns the text size: the applying app's override when set, else the
// theme body size.
func (e *EditorWidget) font() float32 {
	if e.fontSize > 0 {
		return e.fontSize
	}
	if e.theme == nil {
		return tasteful.SizeBody
	}
	return e.theme.FontSize(tasteful.SizeBody)
}

// radius returns the editor corner radius from the theme.
func (e *EditorWidget) radius() float32 {
	if e.theme == nil {
		return tasteful.Radii().M
	}
	return e.theme.Radii().M
}

func (e *EditorWidget) lineH() float32 { return e.font() * editorLineRatio }

func (e *EditorWidget) contentRect() geometry.Rect {
	b := e.Bounds()
	return geometry.Rect{
		Min: geometry.Pt(b.Min.X+e.cfg.paddingH, b.Min.Y+e.cfg.paddingV),
		Max: geometry.Pt(b.Max.X-e.cfg.paddingH, b.Max.Y-e.cfg.paddingV),
	}
}

// Layout sizes the editor to its content (capped at maxLines) and clamps scroll.
func (e *EditorWidget) Layout(_ widget.Context, constraints geometry.Constraints) geometry.Size {
	e.syncFromSignal()
	e.syncModel()
	var width float32
	if constraints.MaxWidth < geometry.Infinity {
		width = constraints.MaxWidth
	}
	lineH := e.lineH()
	drawLines := clampAreaLines(e.lineCount, e.cfg.minLines, e.cfg.maxLines)
	height := float32(drawLines)*lineH + 2*e.cfg.paddingV
	size := constraints.Constrain(geometry.Sz(width, height))
	e.SetBounds(geometry.FromPointSize(e.Position(), size))
	maxTop := e.lineCount - drawLines
	if maxTop < 0 {
		maxTop = 0
	}
	if e.scrollTop > maxTop {
		e.scrollTop = maxTop
	}
	if e.scrollTop < 0 {
		e.scrollTop = 0
	}
	e.ensureCaretVisible()
	return size
}

// Draw paints the editor surface, border, focus ring, gutter, highlighted lines,
// selection and the blinking caret.
func (e *EditorWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	b := e.Bounds()
	if b.IsEmpty() || !e.IsVisible() {
		return
	}
	e.syncFromSignal()
	e.syncModel()
	cs := e.cs
	radius := e.radius()
	disabled := !e.IsEnabled()

	if !e.cfg.bare {
		bg := cs.Surface
		if disabled {
			bg = cs.Text.WithAlpha(tasteful.OpacitySubtle)
		}
		canvas.DrawRoundRect(b, bg, radius)
		border := cs.InputBorder
		borderW := float32(1)
		switch {
		case disabled:
			border = cs.InputBorder
		case e.IsFocused():
			border = cs.Accent
			borderW = 2
		case e.hovered:
			border = cs.Text
		}
		canvas.StrokeRoundRect(b, border, radius, borderW)
		if e.IsFocused() && !disabled {
			canvas.StrokeRoundRect(b.Expand(1.5), cs.Accent.WithAlpha(tasteful.OpacityFocusRing), radius+1.5, 3)
		}
	}

	content := e.contentRect()
	if content.Width() <= 0 || content.Height() <= 0 {
		return
	}
	canvas.PushClip(content)
	defer canvas.PopClip()

	font := e.font()
	lineH := e.lineH()

	if e.lineCount <= 1 && e.model.Text().Len() == 0 {
		if !e.IsFocused() && e.cfg.placeholder != "" {
			y := content.Min.Y
			canvas.DrawText(e.cfg.placeholder, geometry.NewRect(content.Min.X+e.gutterW, y, content.Width(), lineH), font, cs.TextSecondary, false, widget.TextAlignLeft)
		}
	} else {
		e.drawSelection(canvas, content, font, lineH)
		lineContentX := content.Min.X + e.gutterW - e.scrollX
		visible := int(content.Height()/lineH) + 1
		for i := e.scrollTop; i < e.lineCount && i < e.scrollTop+visible; i++ {
			y := content.Min.Y + float32(i-e.scrollTop)*lineH
			if y >= content.Max.Y {
				break
			}
			canvas.DrawText(strconv.Itoa(i+1), geometry.NewRect(content.Min.X, y, e.gutterW-editorGutterGap, lineH), font, cs.TextSecondary, false, widget.TextAlignRight)
			if i >= len(e.lines) {
				continue
			}
			x := lineContentX
			for _, run := range e.lines[i] {
				drawn := expandEditorTabs([]byte(run.Text), e.cfg.tabWidth)
				wid := measureEditorRunes(run.Text, font, e.cfg.tabWidth)
				canvas.DrawText(drawn, geometry.NewRect(x, y, wid, lineH), font, run.Color, false, widget.TextAlignLeft)
				x += wid
			}
		}
	}

	e.caretShown = false
	if e.IsFocused() && !disabled && !e.cfg.readOnly {
		e.scheduleFrame(ctx)
		if e.caretVisible(ctx.Now()) {
			e.caretShown = true
			x, y := e.caretXY(content, lineH)
			if x >= 0 {
				canvas.DrawRect(geometry.NewRect(x, y, 1.5, lineH), cs.Accent)
			}
		}
	}
}

func (e *EditorWidget) drawSelection(canvas widget.Canvas, content geometry.Rect, font, lineH float32) {
	start, end, ok := e.selRange()
	if !ok {
		return
	}
	t := e.model.Text()
	color := e.cs.Accent.WithAlpha(tasteful.OpacityFocusRing)
	lineContentX := content.Min.X + e.gutterW - e.scrollX
	visible := int(content.Height()/lineH) + 1
	for i := e.scrollTop; i < e.lineCount && i < e.scrollTop+visible; i++ {
		y := content.Min.Y + float32(i-e.scrollTop)*lineH
		if y >= content.Max.Y {
			break
		}
		lineStart := e.linePos[i]
		lineBytes := t.Line(i)
		lineEnd := lineStart + len(lineBytes)
		s, n := max(start, lineStart), min(end, lineEnd)
		if s >= n {
			continue
		}
		x0 := lineContentX + measureEditorCol(lineBytes, s-lineStart, font, e.cfg.tabWidth)
		x1 := lineContentX + measureEditorCol(lineBytes, n-lineStart, font, e.cfg.tabWidth)
		if x1 > x0 {
			canvas.DrawRect(geometry.NewRect(x0, y, x1-x0, lineH), color)
		}
	}
}

// caretXY returns the caret's x,y, or (-1,-1) when the caret is scrolled out of
// view. The x is relative to the content area's left edge.
func (e *EditorWidget) caretXY(content geometry.Rect, lineH float32) (float32, float32) {
	t := e.model.Text()
	pos := t.PositionOf(e.selHead, document.EncUTF8)
	line := pos.Line
	if line < e.scrollTop || line >= e.scrollTop+int(content.Height()/lineH)+1 {
		return -1, -1
	}
	lineBytes := t.Line(line)
	x := content.Min.X + e.gutterW - e.scrollX + measureEditorCol(lineBytes, pos.Column, e.font(), e.cfg.tabWidth)
	y := content.Min.Y + float32(line-e.scrollTop)*lineH
	return x, y
}

func (e *EditorWidget) clampCaret() {
	n := e.model.Text().Len()
	e.selHead = clampInt(e.selHead, 0, n)
	e.selAnchor = clampInt(e.selAnchor, 0, n)
}

func (e *EditorWidget) selRange() (int, int, bool) {
	a, h := e.selAnchor, e.selHead
	if a == h {
		return 0, 0, false
	}
	return min(a, h), max(a, h), true
}

func (e *EditorWidget) caretLine() int {
	return e.model.Text().PositionOf(e.selHead, document.EncUTF8).Line
}
func (e *EditorWidget) byteCol(offset int) int {
	return e.model.Text().PositionOf(offset, document.EncUTF8).Column
}
func (e *EditorWidget) lineEnd(line int) int {
	return e.model.Text().LineStart(line) + len(e.model.Text().Line(line))
}

// applyChange applies a ChangeSet computed against before, records it for undo,
// and updates the caret to selAfter. The caret column is derived from the new
// snapshot after the change so an end-of-buffer insertion never reads past the
// old length.
func (e *EditorWidget) applyChange(chs *document.ChangeSet, before *document.Text, selBefore, selAfter [2]int, userEvent string) {
	after := chs.Apply(before)
	startSel := document.SingleSelection(selBefore[0], selBefore[1])
	endSel := document.SingleSelection(selAfter[0], selAfter[1])
	if _, err := e.model.Apply(&document.Transaction{Changes: chs, BaseVersion: before.Version(), StartSelection: &startSel, Selection: &endSel, UserEvent: userEvent}); err != nil {
		return
	}
	if len(e.undo) >= 500 {
		e.undo = e.undo[1:]
	}
	e.undo = append(e.undo, editorEdit{before: before, after: after, changes: chs, selBefore: selBefore, selAfter: selAfter})
	e.redo = e.redo[:0]
	e.selHead, e.selAnchor = selAfter[0], selAfter[1]
	e.clampCaret()
	e.cursorCol = e.byteCol(e.selHead)
	e.setDirtyLine(chs, before)
	e.syncModel()
	e.MarkNeedsLayout()
	e.SetNeedsRedraw(true)
}

// setDirtyLine records the first line whose highlight is stale after applying
// chs against before, so syncModel re-highlights only from there instead of
// re-tokenizing the whole buffer.
func (e *EditorWidget) setDirtyLine(chs *document.ChangeSet, before *document.Text) {
	e.dirtyLine = -1
	for ch := range chs.Changes(false) {
		e.dirtyLine = before.PositionOf(ch.FromA, document.EncUTF8).Line
		return
	}
}

func (e *EditorWidget) insertText(ins []byte) {
	if len(ins) == 0 {
		return
	}
	t := e.model.Text()
	start, end, ok := e.selRange()
	if !ok {
		start, end = e.selHead, e.selHead
	}
	start = clampInt(start, 0, t.Len())
	end = clampInt(end, start, t.Len())
	chs := document.NewChangeSet(t, document.ChangeSpec{From: start, To: end, Insert: ins})
	newHead := start + len(ins)
	e.applyChange(chs, t, [2]int{e.selAnchor, e.selHead}, [2]int{newHead, newHead}, "input.type")
}

func (e *EditorWidget) deleteRange(from, to int) {
	from = clampInt(from, 0, e.model.Text().Len())
	to = clampInt(to, from, e.model.Text().Len())
	if from == to {
		return
	}
	t := e.model.Text()
	chs := document.NewChangeSet(t, document.ChangeSpec{From: from, To: to})
	e.applyChange(chs, t, [2]int{e.selAnchor, e.selHead}, [2]int{from, from}, "delete.backward")
}

func (e *EditorWidget) backspace() {
	start, end, ok := e.selRange()
	if ok {
		e.deleteRange(start, end)
		return
	}
	if e.selHead <= 0 {
		return
	}
	_, size := utf8.DecodeLastRune(e.model.Text().Bytes()[:e.selHead])
	e.deleteRange(e.selHead-size, e.selHead)
}

func (e *EditorWidget) deleteForward() {
	start, end, ok := e.selRange()
	if ok {
		e.deleteRange(start, end)
		return
	}
	t := e.model.Text()
	if e.selHead >= t.Len() {
		return
	}
	_, size := utf8.DecodeRune(t.Bytes()[e.selHead:])
	e.deleteRange(e.selHead, e.selHead+size)
}

func (e *EditorWidget) newline() {
	if e.cfg.onSubmit == nil {
		e.insertText([]byte{'\n'})
		return
	}
	if e.cfg.onSubmit != nil {
		e.cfg.onSubmit(e.valueString())
	}
}

// Paste inserts text at the caret, replacing any selection, as Ctrl+V does.
func (e *EditorWidget) Paste(text string) {
	text = sanitizePaste(text)
	if text == "" {
		return
	}
	e.insertText([]byte(text))
}

// clipboardKey handles select-all and clipboard shortcuts (Ctrl+A/C/X/V).
func (e *EditorWidget) clipboardKey(ke *event.KeyEvent) bool {
	ctrl, shift := ke.IsCtrl(), ke.IsShift()
	switch {
	case ctrl && ke.Key == event.KeyA:
		e.SelectAll()
	case ctrl && (ke.Key == event.KeyC || ke.Key == event.KeyInsert):
		if text := e.SelectedText(); text != "" {
			widget.ClipboardWrite(text)
		}
	case (ctrl && ke.Key == event.KeyX) || (shift && ke.Key == event.KeyDelete):
		if e.cfg.readOnly {
			return true
		}
		if text := e.SelectedText(); text != "" {
			widget.ClipboardWrite(text)
			s, n, _ := e.selRange()
			e.deleteRange(s, n)
		}
	case (ctrl && ke.Key == event.KeyV) || (shift && ke.Key == event.KeyInsert):
		if e.cfg.readOnly {
			return true
		}
		e.Paste(widget.ClipboardRead())
	default:
		return false
	}
	return true
}

func (e *EditorWidget) moveCaret(key event.Key, shift bool) {
	e.clampCaret()
	t := e.model.Text()
	start, end, ok := e.selRange()
	if shift {
		// Extend the selection from the anchor; if there is none yet, the anchor
		// is the caret where the movement begins.
		if !ok {
			e.selAnchor = e.selHead
		}
	} else if ok && (key == event.KeyLeft || key == event.KeyRight) {
		// Collapse a selection onto its start (Left) or end (Right).
		e.selAnchor = e.selHead
		if key == event.KeyLeft {
			e.selHead = start
		} else {
			e.selHead = end
		}
		e.cursorCol = e.byteCol(e.selHead)
		e.clampCaret()
		return
	}
	switch key {
	case event.KeyLeft:
		if e.selHead > 0 {
			_, sz := utf8.DecodeLastRune(t.Bytes()[:e.selHead])
			e.selHead -= sz
		}
	case event.KeyRight:
		if e.selHead < t.Len() {
			_, sz := utf8.DecodeRune(t.Bytes()[e.selHead:])
			e.selHead += sz
		}
	case event.KeyHome:
		e.selHead = t.LineStart(e.caretLine())
	case event.KeyEnd:
		e.selHead = e.lineEnd(e.caretLine())
	case event.KeyUp:
		e.moveVertical(-1)
	case event.KeyDown:
		e.moveVertical(1)
	}
	// A non-shift movement always collapses the selection to a caret.
	if !shift {
		e.selAnchor = e.selHead
	}
	e.cursorCol = e.byteCol(e.selHead)
	e.clampCaret()
}

func (e *EditorWidget) moveVertical(delta int) {
	t := e.model.Text()
	line := e.caretLine()
	target := line + delta
	if target < 0 {
		target = 0
	}
	if target >= t.LineCount() {
		target = t.LineCount() - 1
	}
	if target == line {
		return
	}
	lineBytes := t.Line(target)
	e.selHead = t.LineStart(target) + snapToRune(lineBytes, e.cursorCol)
}

// ensureCaretVisible scrolls the caret back into the viewport after an edit or a
// programmatic caret move.
func (e *EditorWidget) ensureCaretVisible() {
	content := e.contentRect()
	if content.Width() <= 0 || content.Height() <= 0 {
		return
	}
	line := e.caretLine()
	visible := clampAreaLines(e.lineCount, e.cfg.minLines, e.cfg.maxLines)
	text := e.model.Text()
	if line < e.scrollTop {
		e.scrollTop = line
	} else if line >= e.scrollTop+visible {
		e.scrollTop = line - visible + 1
	}
	maxTop := e.lineCount - visible
	if maxTop < 0 {
		maxTop = 0
	}
	if e.scrollTop > maxTop {
		e.scrollTop = maxTop
	}
	if e.scrollTop < 0 {
		e.scrollTop = 0
	}
	// Horizontal: keep the caret within the visible code width.
	lineBytes := text.Line(line)
	col := text.PositionOf(e.selHead, document.EncUTF8).Column
	cx := e.gutterW + measureEditorCol(lineBytes, col, e.font(), e.cfg.tabWidth)
	viewW := content.Width() - e.gutterW
	if viewW > 0 {
		if cx < 0 {
			e.scrollX += cx
		}
		if cx > viewW {
			e.scrollX += cx - viewW
		}
		if e.scrollX < 0 {
			e.scrollX = 0
		}
	}
}

// Event routes keys and mouse.
func (e *EditorWidget) Event(ctx widget.Context, ev event.Event) bool {
	if me, ok := ev.(*event.MouseEvent); ok {
		return e.mouse(ctx, me)
	}
	ke, ok := ev.(*event.KeyEvent)
	if !ok || !e.IsFocused() || !e.IsEnabled() {
		return false
	}
	e.syncFromSignal()
	if !ke.IsPress() && !ke.IsRepeat() {
		return true
	}
	e.restartBlink(ctx)
	e.clampCaret()
	if e.keyPreHandler != nil && e.keyPreHandler(ctx, ke) {
		return true
	}
	if e.cfg.readOnly {
		if e.clipboardKey(ke) {
			e.clampCaret()
			e.MarkNeedsLayout()
			e.SetNeedsRedraw(true)
			return true
		}
		switch ke.Key {
		case event.KeyLeft, event.KeyRight, event.KeyHome, event.KeyEnd, event.KeyUp, event.KeyDown:
			e.moveCaret(ke.Key, ke.IsShift())
			e.clampCaret()
			e.MarkNeedsLayout()
			e.SetNeedsRedraw(true)
			return true
		case event.KeyEnter, event.KeyBackspace, event.KeyDelete:
			return true
		default:
			return ke.HasRune() && !ke.IsCtrl() && !ke.IsAlt()
		}
	}
	// Undo/redo.
	if ke.IsCtrl() && !ke.IsAlt() {
		if ke.Key == event.KeyZ && ke.IsShift() {
			e.Redo()
			e.MarkNeedsLayout()
			e.SetNeedsRedraw(true)
			return true
		}
		if ke.Key == event.KeyZ || ke.Key == event.KeyY {
			if ke.Key == event.KeyY {
				e.Redo()
			} else {
				e.Undo()
			}
			e.MarkNeedsLayout()
			e.SetNeedsRedraw(true)
			return true
		}
	}
	if e.clipboardKey(ke) {
		e.clampCaret()
		e.MarkNeedsLayout()
		e.SetNeedsRedraw(true)
		return true
	}
	switch ke.Key {
	case event.KeyEnter:
		if ke.IsShift() && e.cfg.onSubmit != nil {
			e.insertText([]byte{'\n'})
		} else {
			e.newline()
		}
	case event.KeyBackspace:
		e.backspace()
	case event.KeyDelete:
		e.deleteForward()
	case event.KeyTab:
		if ke.IsShift() {
			return false
		}
		e.insertText([]byte{'\t'})
	case event.KeyLeft, event.KeyRight, event.KeyHome, event.KeyEnd, event.KeyUp, event.KeyDown:
		e.moveCaret(ke.Key, ke.IsShift())
	default:
		if ke.HasRune() && !ke.IsCtrl() && !ke.IsAlt() {
			e.insertText([]byte(string(ke.Rune)))
		} else {
			return false
		}
	}
	e.clampCaret()
	e.ensureCaretVisible()
	e.MarkNeedsLayout()
	e.SetNeedsRedraw(true)
	return true
}

func (e *EditorWidget) mouse(ctx widget.Context, me *event.MouseEvent) bool {
	var owner widget.Widget = e
	if e.focusOwner != nil {
		owner = e.focusOwner
	}
	switch me.MouseType {
	case event.MouseMove, event.MouseDrag:
		if !e.dragging {
			return false
		}
		e.placeFromPoint(me.Position, true)
		e.SetNeedsRedraw(true)
		return true
	case event.MouseRelease:
		if !e.dragging {
			return false
		}
		e.dragging = false
		if cap, ok := ctx.(widget.PointerCapturer); ok {
			cap.ReleasePointer(owner)
		}
		e.SetNeedsRedraw(true)
		return true
	case event.MousePress:
	default:
		return false
	}
	if me.Button != event.ButtonLeft || !e.Bounds().Contains(me.Position) {
		return false
	}
	ctx.RequestFocus(owner)
	e.restartBlink(ctx)
	shift := me.Modifiers().IsShift()
	if !shift {
		e.selAnchor = e.selHead
	}
	e.placeFromPoint(me.Position, shift)
	e.dragging = true
	if cap, ok := ctx.(widget.PointerCapturer); ok {
		cap.CapturePointer(owner)
	}
	e.MarkNeedsLayout()
	e.SetNeedsRedraw(true)
	return true
}

// placeFromPoint maps a content-space point to the nearest line/column byte
// offset. When keepAnchor is true (drag, shift-click) the anchor is preserved;
// otherwise both ends collapse to the click.
func (e *EditorWidget) placeFromPoint(pos geometry.Point, keepAnchor bool) {
	content := e.contentRect()
	t := e.model.Text()
	line := e.scrollTop
	if content.Height() > 0 {
		line = e.scrollTop + int((pos.Y-content.Min.Y)/e.lineH())
	}
	if line < 0 {
		line = 0
	}
	if line >= t.LineCount() {
		line = t.LineCount() - 1
	}
	lineBytes := t.Line(line)
	lineStart := t.LineStart(line)
	codeX := content.Min.X + e.gutterW - e.scrollX
	col := 0
	for col < len(lineBytes) {
		_, sz := utf8.DecodeRune(lineBytes[col:])
		if codeX+measureEditorCol(lineBytes, col+sz, e.font(), e.cfg.tabWidth) > pos.X {
			break
		}
		col += sz
	}
	e.selHead = lineStart + col
	if !keepAnchor {
		e.selAnchor = e.selHead
	}
	e.cursorCol = col
	e.clampCaret()
}

// scheduleFrame keeps animation frames coming while focused so TickAnimation can
// flip the caret.
func (e *EditorWidget) scheduleFrame(ctx widget.Context) {
	if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		ctx.InvalidateRect(e.Bounds())
	}
}

func (e *EditorWidget) TickAnimation(ctx widget.Context) {
	if !e.IsFocused() || !e.IsEnabled() || e.cfg.readOnly || reducedMotion(e.theme) {
		return
	}
	e.scheduleFrame(ctx)
	if e.caretVisible(ctx.Now()) != e.caretShown {
		e.SetNeedsRedraw(true)
		e.InvalidateScene()
	}
}

func (e *EditorWidget) caretVisible(now time.Time) bool {
	if reducedMotion(e.theme) {
		return true
	}
	if e.blinkFrom.IsZero() {
		return caretOnTextArea(now)
	}
	return caretOnTextArea(time.Unix(0, now.Sub(e.blinkFrom).Nanoseconds()))
}

func (e *EditorWidget) restartBlink(ctx widget.Context) {
	if ctx != nil {
		e.blinkFrom = ctx.Now()
	} else {
		e.blinkFrom = time.Now()
	}
}

// IsFocusable implements [widget.Focusable].
func (e *EditorWidget) IsFocusable() bool {
	return e.IsVisible() && e.IsEnabled()
}

// editorial helpers.

// editorGutterWidth sizes the line-number gutter to the widest line number.
func editorGutterWidth(lineCount int, font float32) float32 {
	if lineCount < 1 {
		lineCount = 1
	}
	digits := len(strconv.Itoa(lineCount))
	return float32(digits)*font*0.6 + editorGutterGap
}

// measureEditorCol measures the visual width of line[:byteLen] with tabs
// expanded to tabWidth spaces. byteLen must be a rune boundary within line.
func measureEditorCol(line []byte, byteLen int, font float32, tabWidth int) float32 {
	if byteLen > len(line) {
		byteLen = len(line)
	}
	if byteLen < 0 {
		byteLen = 0
	}
	prefix := expandEditorTabs(line[:byteLen], tabWidth)
	var w float32
	withAreaMetrics(func(canvas widget.Canvas) { w = canvas.MeasureText(prefix, font, false) })
	return w
}

// measureEditorRunes measures a run's string width with tabs expanded.
func measureEditorRunes(s string, font float32, tabWidth int) float32 {
	expanded := expandEditorTabs([]byte(s), tabWidth)
	var w float32
	withAreaMetrics(func(canvas widget.Canvas) { w = canvas.MeasureText(expanded, font, false) })
	return w
}

// expandEditorTabs replaces each tab rune in b with tabWidth spaces.
func expandEditorTabs(b []byte, tabWidth int) string {
	if tabWidth < 1 {
		tabWidth = 4
	}
	if !strings.ContainsRune(string(b), '\t') {
		return string(b)
	}
	var sb strings.Builder
	for i := 0; i < len(b); {
		r, sz := utf8.DecodeRune(b[i:])
		if r == '\t' {
			sb.WriteString(strings.Repeat(" ", tabWidth))
		} else {
			sb.Write(b[i : i+sz])
		}
		i += sz
	}
	return sb.String()
}

// snapToRune snaps a byte column to the nearest rune boundary not past col,
// returning a column that is a valid offset within line.
func snapToRune(line []byte, col int) int {
	if col <= 0 {
		return 0
	}
	if col >= len(line) {
		return len(line)
	}
	idx := 0
	for idx < col {
		_, sz := utf8.DecodeRune(line[idx:])
		if idx+sz > col {
			break
		}
		idx += sz
	}
	return idx
}

func clampInt(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
