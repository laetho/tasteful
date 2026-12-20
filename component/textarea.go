package component

import (
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gogpu/gg"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/render"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// The TextArea is a multi-line text input in the Tasteful design language. The
// gogpu/ui core textfield is single-line only (its OnSubmit fires on Enter in a
// single-line field), so this composition reproduces the editing behaviour of a
// chat composer (wrapping, a blinking caret, Up/Down/Home/End/arrow navigation)
// but renders as a form control — a surface fill, input border and focus halo —
// and inserts a newline on Enter instead of submitting.

const (
	// textAreaMinLines is the default minimum visible line count. The field is
	// at least this many lines tall so it reads as a multi-line control even
	// when the content is short or empty.
	textAreaMinLines = 4
	// textAreaMaxLines is the default visible line cap. Content past it is
	// clipped in the drawing (the full value is preserved in the signal), a
	// deliberate v1 limit mirrored from the composer.
	textAreaMaxLines = 12
	// textAreaLineRatio sets the line height as a multiple of the font size.
	textAreaLineRatio = 1.45
	// textAreaCaretBlinkPeriod is one full on/off cycle of the focused caret. The
	// caret is a continuous repeating indicator, so it references the MotionLoop
	// token instead of minting a new literal duration.
	textAreaCaretBlinkPeriod = tasteful.MotionLoop
)

// textAreaConfig holds the resolved options for a [TextArea].
type textAreaConfig struct {
	value       state.Signal[string]
	placeholder string
	maxRunes    int
	minLines    int
	maxLines    int
	onSubmit    func(string)
	label       string
	// bare draws the field without the surface fill, input border or focus ring,
	// so it embeds into a surrounding surface (e.g. a chat composer card) instead
	// of painting a second frame. Padding stays configurable.
	bare bool
	// readOnly keeps the field selectable and copyable (Ctrl+A/C and drag) but
	// never edited: no caret, and Enter/typing/backspace/paste/cut do nothing.
	// Unlike disabled it is neither greyed out nor unfocusable.
	readOnly bool
	padH     float32
	padV     float32
}

// TextAreaOption configures a [TextArea].
type TextAreaOption func(*textAreaConfig)

// TextAreaValue binds the field to a reactive signal for two-way data binding.
// When the user types, the signal is updated; when set externally, the field
// reflects the change.
func TextAreaValue(sig state.Signal[string]) TextAreaOption {
	return func(c *textAreaConfig) { c.value = sig }
}

// TextAreaPlaceholder sets the hint shown while the field is empty and
// unfocused.
func TextAreaPlaceholder(s string) TextAreaOption {
	return func(c *textAreaConfig) { c.placeholder = s }
}

// TextAreaMaxRunes caps the number of runes the field accepts (0 = unlimited).
func TextAreaMaxRunes(n int) TextAreaOption {
	return func(c *textAreaConfig) { c.maxRunes = n }
}

// TextAreaMinLines sets the minimum visible line count (default 4), so the field
// reads as a multi-line control even when the content is short or empty. It
// grows with the content up to [TextAreaMaxLines].
func TextAreaMinLines(n int) TextAreaOption {
	return func(c *textAreaConfig) {
		if n > 0 {
			c.minLines = n
		}
	}
}

// TextAreaMaxLines caps the drawn line count (default 12).
func TextAreaMaxLines(n int) TextAreaOption {
	return func(c *textAreaConfig) {
		if n > 0 {
			c.maxLines = n
		}
	}
}

// TextAreaOnSubmit sets a callback invoked on Enter. When set, Enter submits
// and Shift+Enter inserts a newline; when unset (the default) Enter inserts a
// newline so the field edits multi-line prose without a submit.
func TextAreaOnSubmit(fn func(string)) TextAreaOption {
	return func(c *textAreaConfig) { c.onSubmit = fn }
}

// TextAreaLabel sets the accessibility label for the field.
func TextAreaLabel(s string) TextAreaOption {
	return func(c *textAreaConfig) { c.label = s }
}

// TextAreaBare renders the field with no surface fill, no input border and no
// focus ring, so it embeds directly into a surrounding surface (a chat composer
// card, a bordered panel) instead of painting a second frame around itself. The
// text, caret and placeholder still render; only the frame chrome is dropped.
func TextAreaBare() TextAreaOption {
	return func(c *textAreaConfig) { c.bare = true }
}

// TextAreaReadOnly renders the field as selectable but not editable: the text
// can be selected and copied (Ctrl+A/C and drag) yet typing, Backspace, Delete,
// Enter, paste and cut are ignored, and no caret is shown. Unlike disabled it
// keeps the enabled look (full-contrast text, focusable), so it reads as a
// finished value to skim rather than an inert control.
func TextAreaReadOnly() TextAreaOption {
	return func(c *textAreaConfig) { c.readOnly = true }
}

// TextAreaPadding sets the field's content padding in logical pixels. The
// default is SpaceSM (12) horizontal and SpaceS (8) vertical. A bare field often
// sets both to 0 and lets the surrounding surface inset the content.
func TextAreaPadding(h, v float32) TextAreaOption {
	return func(c *textAreaConfig) { c.padH = h; c.padV = v }
}

// TextArea is a multi-line text input styled with the Tasteful design language:
// a surface fill, an input border that highlights on focus and hover, wrapping
// text at the body size with a blinking caret, and arrow/Home/End/Up/Down
// navigation. Enter inserts a newline by default (see [TextAreaOnSubmit]).
//
//	component.TextArea(theme,
//		component.TextAreaValue(sig),
//		component.TextAreaPlaceholder("Write a system prompt…"),
//	)
//
// The value is app-owned via the signal, so it survives the whole-tree rebuilds
// an app that rebuilds on every dirty frame may perform. A nil theme uses the
// default light palette.
func TextArea(theme *tasteful.Theme, opts ...TextAreaOption) *TextAreaWidget {
	cfg := textAreaConfig{minLines: textAreaMinLines, maxLines: textAreaMaxLines, padH: tasteful.SpaceSM, padV: tasteful.SpaceS}
	for _, o := range opts {
		o(&cfg)
	}
	if cfg.value == nil {
		cfg.value = state.NewSignal[string]("")
	}
	ta := &TextAreaWidget{
		theme:  theme,
		cfg:    cfg,
		cs:     colorsOf(theme),
		caret:  utf8.RuneCountInString(cfg.value.Get()),
		anchor: -1,
	}
	ta.SetVisible(true)
	ta.SetEnabled(true)
	return ta
}

// TextAreaWidget is the [TextArea] implementation.
type TextAreaWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   textAreaConfig
	cs    tasteful.ColorScheme

	caret int // rune index into the value
	// anchor is the selection's fixed end (a rune index), or -1 when nothing
	// is selected; the selection runs between anchor and caret. dragging is
	// set while a mouse press extends it.
	anchor     int
	dragging   bool
	lines      []string // wrapped visual lines (rebuilt in Layout)
	lineStarts []int    // rune offset where each visual line begins
	hovered    bool
	// fontSize, when non-zero, overrides the theme's body size. The owning app
	// sets it (e.g. to the chat text size) so the field matches surrounding prose;
	// 0 means "use the theme's body size".
	fontSize float32

	// keyPreHandler, when set, is called before the field's own key handling
	// (caret movement, editing, submit). Returning true consumes the event so the
	// caller can route keys to an overlay such as a completion popup; returning
	// false falls through to the field's normal editing. It receives the event
	// context so the popup can push/position its overlay menu.
	keyPreHandler func(widget.Context, *event.KeyEvent) bool
	// focusOwner is the widget placed in the tree when an app type embeds
	// the TextArea; see SetFocusOwner.
	focusOwner widget.Widget
	// blinkFrom anchors the caret blink so the caret shows solid right after
	// a click or key; caretShown is the phase the last Draw painted, so
	// TickAnimation repaints only when the phase flips.
	blinkFrom  time.Time
	caretShown bool
}

// Compile-time interface checks.
var (
	_ widget.Widget          = (*TextAreaWidget)(nil)
	_ widget.Focusable       = (*TextAreaWidget)(nil)
	_ widget.AnimationTicker = (*TextAreaWidget)(nil)
)

// valueString returns the current text.
func (t *TextAreaWidget) valueString() string { return t.cfg.value.Get() }

// setText replaces the value and resets the caret to the end.
func (t *TextAreaWidget) setText(s string) {
	t.anchor = -1
	t.cfg.value.Set(s)
	t.caret = utf8.RuneCountInString(s)
	t.MarkNeedsLayout()
	t.SetNeedsRedraw(true)
}

// SetValue replaces the value and resets the caret. It is the programmatic
// entry point for seeding the field (e.g. opening an editor for another item).
func (t *TextAreaWidget) SetValue(s string) { t.setText(s) }

// SetScheme updates the field's color scheme after construction, so an owning
// app that resolves its theme lazily (or switches theme mode at runtime) can
// repaint the field without rebuilding it. It changes only the colors; the type
// scale and corner radii still come from the theme.
func (t *TextAreaWidget) SetScheme(cs tasteful.ColorScheme) {
	t.cs = cs
	t.SetNeedsRedraw(true)
}

// SetStyle updates the field's theme (colors and radii) and its text size, then
// re-measures. The owning app calls it on every rebuild so a theme change or a
// text-size change repaints the live field; the field instance is reused across
// rebuilds, so it must pick up new values rather than be reconstructed.
func (t *TextAreaWidget) SetStyle(theme *tasteful.Theme, fontSize float32) {
	t.theme = theme
	t.cs = colorsOf(theme)
	t.fontSize = fontSize
	t.MarkNeedsLayout()
	t.SetNeedsRedraw(true)
}

// SetPlaceholder changes the hint shown while the field is empty, for a
// reused field whose context changes (a new chat versus a follow-up).
func (t *TextAreaWidget) SetPlaceholder(s string) {
	if t.cfg.placeholder == s {
		return
	}
	t.cfg.placeholder = s
	t.SetNeedsRedraw(true)
}

// SetFocusOwner names the widget that takes focus when the field is clicked.
// An app type that embeds *TextAreaWidget and is itself what sits in the
// widget tree must pass itself here. The window's focus manager checks, on
// every layout, that the focused widget is still in the tree by identity; a
// click that focused the embedded TextArea instead of the tree's widget was
// therefore cleared on the next layout, leaving no caret and no typing.
func (t *TextAreaWidget) SetFocusOwner(owner widget.Widget) { t.focusOwner = owner }

// SetKeyPreHandler installs (or clears) a hook the field calls before its default
// key handling. When the hook returns true the key is consumed and the field does
// nothing further — an overlay such as a completion popup uses this to take over
// Up/Down/Enter/Escape while open. Returning false lets the field handle the key
// as usual. The hook receives the event context so a popup can push or reposition
// its overlay. Pass nil to clear the hook.
func (t *TextAreaWidget) SetKeyPreHandler(fn func(widget.Context, *event.KeyEvent) bool) {
	t.keyPreHandler = fn
}

// SetMinLines adjusts the minimum visible line count after construction, then
// re-measures. An owning app that reuses one field instance across contexts (a
// tall hero composer and a compact docked composer) sets a different minimum per
// context so each cares for its own empty-state height.
func (t *TextAreaWidget) SetMinLines(n int) {
	if n > 0 {
		t.cfg.minLines = n
		t.MarkNeedsLayout()
		t.SetNeedsRedraw(true)
	}
}

// CaretIndex returns the caret position as a rune index into the value, clamped
// to the current value length. It is the in-text position a completion popup
// needs to know where an insertion or replacement would land.
func (t *TextAreaWidget) CaretIndex() int {
	t.clampCaret()
	return t.caret
}

// SetCaretIndex moves the caret to a rune index, clamped to the value.
func (t *TextAreaWidget) SetCaretIndex(i int) {
	t.clampCaret()
	n := utf8.RuneCountInString(t.valueString())
	if i < 0 {
		i = 0
	}
	if i > n {
		i = n
	}
	t.caret = i
	t.MarkNeedsLayout()
	t.SetNeedsRedraw(true)
}

// CaretXY returns the caret's on-screen x,y within the field's content area, for
// anchoring a completion popup to the caret. It reflects the last Layout, so call
// it from the owning overlay (or after a layout) rather than in the middle of one.
func (t *TextAreaWidget) CaretXY() (float32, float32) {
	t.clampCaret()
	return t.caretXY(t.contentRect(), t.lineH())
}

// CaretAnchorRect returns a window-space rectangle at the caret (the width of a
// cursor, the height of one line) for anchoring an overlay such as a completion
// popup to the caret via [PopupMenuWidget.OpenAt]. CaretXY returns coordinates
// relative to the field's own bounds, so the screen origin and the bounds offset
// are added to reach window space. It reflects the last Layout.
func (t *TextAreaWidget) CaretAnchorRect() geometry.Rect {
	x, y := t.CaretXY()
	o := t.ScreenOrigin()
	b := t.Bounds()
	wx := o.X + x - b.Min.X
	wy := o.Y + y - b.Min.Y
	return geometry.Rect{
		Min: geometry.Pt(wx, wy),
		Max: geometry.Pt(wx+1, wy+t.lineH()),
	}
}

// ReplaceRange replaces the runes in the half-open [start,end) index range with
// text and places the caret after the inserted text. It is the programmatic entry
// point a completion popup uses to splice a completion into a range of the value
// (for example the token after an "@mention" prefix). Indexes are clamped to the
// value and the field's rune cap.
func (t *TextAreaWidget) ReplaceRange(start, end int, text string) {
	rs := []rune(t.valueString())
	t.clampCaret()
	n := len(rs)
	if start < 0 {
		start = 0
	}
	if start > n {
		start = n
	}
	if end < start {
		end = start
	}
	if end > n {
		end = n
	}
	ins := []rune(text)
	if t.cfg.maxRunes > 0 {
		if start > t.cfg.maxRunes {
			start = t.cfg.maxRunes
		}
		if end > t.cfg.maxRunes {
			end = t.cfg.maxRunes
		}
		if room := t.cfg.maxRunes - (n - (end - start)); len(ins) > room {
			ins = ins[:room]
		}
	}
	out := make([]rune, 0, n-(end-start)+len(ins))
	out = append(out, rs[:start]...)
	out = append(out, ins...)
	out = append(out, rs[end:]...)
	t.cfg.value.Set(string(out))
	t.caret = start + len(ins)
	t.anchor = -1
	t.MarkNeedsLayout()
	t.SetNeedsRedraw(true)
}

func (t *TextAreaWidget) clampCaret() {
	n := utf8.RuneCountInString(t.valueString())
	if t.caret < 0 {
		t.caret = 0
	}
	if t.caret > n {
		t.caret = n
	}
}

func (t *TextAreaWidget) insert(runes []rune) {
	t.clampCaret()
	rs := []rune(t.valueString())
	if t.cfg.maxRunes > 0 && (len(rs) >= t.cfg.maxRunes || len(runes) == 0) {
		return
	}
	if t.cfg.maxRunes > 0 {
		if room := t.cfg.maxRunes - len(rs); len(runes) > room {
			runes = runes[:room]
		}
	}
	out := make([]rune, 0, len(rs)+len(runes))
	out = append(out, rs[:t.caret]...)
	out = append(out, runes...)
	out = append(out, rs[t.caret:]...)
	t.cfg.value.Set(string(out))
	t.caret += len(runes)
}

func (t *TextAreaWidget) insertRune(r rune) { t.insert([]rune{r}) }
func (t *TextAreaWidget) insertNewline()    { t.insertRune('\n') }

func (t *TextAreaWidget) backspace() {
	t.clampCaret()
	if t.caret <= 0 {
		return
	}
	rs := []rune(t.valueString())
	out := make([]rune, 0, len(rs)-1)
	out = append(out, rs[:t.caret-1]...)
	out = append(out, rs[t.caret:]...)
	t.cfg.value.Set(string(out))
	t.caret--
}

func (t *TextAreaWidget) deleteForward() {
	t.clampCaret()
	rs := []rune(t.valueString())
	if t.caret >= len(rs) {
		return
	}
	out := make([]rune, 0, len(rs)-1)
	out = append(out, rs[:t.caret]...)
	out = append(out, rs[t.caret+1:]...)
	t.cfg.value.Set(string(out))
}

func (t *TextAreaWidget) moveLeft() {
	if t.caret > 0 {
		t.caret--
	}
}
func (t *TextAreaWidget) moveRight() {
	if t.caret < utf8.RuneCountInString(t.valueString()) {
		t.caret++
	}
}

func (t *TextAreaWidget) home() {
	rs := []rune(t.valueString())
	for t.caret > 0 && rs[t.caret-1] != '\n' {
		t.caret--
	}
}

func (t *TextAreaWidget) end() {
	rs := []rune(t.valueString())
	for t.caret < len(rs) && rs[t.caret] != '\n' {
		t.caret++
	}
}

func (t *TextAreaWidget) logicalCol() int {
	rs := []rune(t.valueString())
	col := 0
	for i := t.caret - 1; i >= 0 && rs[i] != '\n'; i-- {
		col++
	}
	return col
}

func (t *TextAreaWidget) up() {
	rs := []rune(t.valueString())
	col := t.logicalCol()
	for t.caret > 0 && rs[t.caret-1] != '\n' {
		t.caret--
	}
	if t.caret > 0 {
		t.caret-- // step over the newline into the previous line
		for t.caret > 0 && rs[t.caret-1] != '\n' {
			t.caret--
		}
		t.advanceCol(min(col, t.lineRunesForward()))
	}
}

func (t *TextAreaWidget) down() {
	rs := []rune(t.valueString())
	col := t.logicalCol()
	for t.caret < len(rs) && rs[t.caret] != '\n' {
		t.caret++
	}
	if t.caret < len(rs) {
		t.caret++ // step over the newline into the next line
		t.advanceCol(col)
	}
}

func (t *TextAreaWidget) lineRunesForward() int {
	rs := []rune(t.valueString())
	n := 0
	for i := t.caret; i < len(rs) && rs[i] != '\n'; i++ {
		n++
	}
	return n
}

func (t *TextAreaWidget) advanceCol(n int) {
	rs := []rune(t.valueString())
	for i := 0; i < n; i++ {
		if t.caret >= len(rs) || rs[t.caret] == '\n' {
			break
		}
		t.caret++
	}
}

func (t *TextAreaWidget) submit() {
	if t.cfg.onSubmit == nil {
		t.insertNewline()
		return
	}
	text := t.valueString()
	if t.cfg.onSubmit != nil {
		t.cfg.onSubmit(text)
	}
}

// font returns the text size: the applying app's override when set, otherwise
// the theme body size scaled through the theme.
func (t *TextAreaWidget) font() float32 {
	if t.fontSize > 0 {
		return t.fontSize
	}
	if t.theme == nil {
		return tasteful.SizeBody
	}
	return t.theme.FontSize(tasteful.SizeBody)
}

// radius returns the field corner radius from the theme.
func (t *TextAreaWidget) radius() float32 {
	if t.theme == nil {
		return tasteful.Radii().M
	}
	return t.theme.Radii().M
}

// lineH returns the content line height.
func (t *TextAreaWidget) lineH() float32 { return t.font() * textAreaLineRatio }

// lineTop returns the top y of content line i. The placeholder uses index 0 so
// it sits exactly where typed text starts.
func (t *TextAreaWidget) lineTop(content geometry.Rect, i int) float32 {
	return content.Min.Y + float32(i)*t.lineH()
}

// Layout wraps the value and sizes the field to its content, capped at
// maxLines, filling the available width so the caret-driven partial repaints
// cover the whole input.
func (t *TextAreaWidget) Layout(_ widget.Context, constraints geometry.Constraints) geometry.Size {
	text := t.valueString()
	t.lines, t.lineStarts = t.lines[:0], t.lineStarts[:0]
	var width float32
	if constraints.MaxWidth < geometry.Infinity {
		width = constraints.MaxWidth
	}
	if text != "" {
		withAreaMetrics(func(canvas widget.Canvas) {
			measure := func(s string) float32 { return canvas.MeasureText(s, t.font(), false) }
			contentW := width
			if contentW <= 0 {
				contentW = 0
			}
			start := 0
			for _, paragraph := range strings.Split(strings.ReplaceAll(text, "\t", "    "), "\n") {
				for _, line := range wrapAreaLines(strings.TrimSuffix(paragraph, "\r"), contentW, measure) {
					t.lines = append(t.lines, line)
					t.lineStarts = append(t.lineStarts, start)
					start += utf8.RuneCountInString(line)
				}
				start++ // the newline
			}
		})
	}
	lineH := t.lineH()
	// The field is at least minLines tall and grows with the content up to
	// maxLines, adding the vertical padding, so it reads as a multi-line control
	// rather than a single line.
	drawLines := len(t.lines)
	if drawLines > t.cfg.maxLines {
		drawLines = t.cfg.maxLines
	}
	padV := t.cfg.padV
	heightLines := clampAreaLines(len(t.lines), t.cfg.minLines, t.cfg.maxLines)
	height := float32(heightLines)*lineH + 2*padV
	if drawLines < len(t.lines) {
		t.lines = t.lines[:drawLines]
		t.lineStarts = t.lineStarts[:drawLines]
	}
	size := constraints.Constrain(geometry.Sz(width, height))
	t.SetBounds(geometry.FromPointSize(t.Position(), size))
	return size
}

// clampAreaLines clamps n to the closed interval [lo, hi], preferring lo (so a
// short field is never smaller than its minimum visible line count).
func clampAreaLines(n, lo, hi int) int {
	if n < lo {
		return lo
	}
	if n > hi {
		return hi
	}
	return n
}

// Draw paints the field surface, border, wrapping text and the blinking caret.
func (t *TextAreaWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	b := t.Bounds()
	if b.IsEmpty() || !t.IsVisible() {
		return
	}
	cs := t.cs
	radius := t.radius()
	disabled := !t.IsEnabled()

	// A bare field skips the frame chrome (fill, border, focus ring) so it can be
	// embedded directly into a surrounding surface; the text and caret still draw.
	if !t.cfg.bare {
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
		case t.IsFocused():
			border = cs.Accent
			borderW = 2
		case t.hovered:
			border = cs.Text
		}
		canvas.StrokeRoundRect(b, border, radius, borderW)
		if t.IsFocused() && !disabled {
			canvas.StrokeRoundRect(b.Expand(1.5), cs.Accent.WithAlpha(tasteful.OpacityFocusRing), radius+1.5, 3)
		}
	}

	padH := t.cfg.padH
	padV := t.cfg.padV
	content := geometry.Rect{
		Min: geometry.Pt(b.Min.X+padH, b.Min.Y+padV),
		Max: geometry.Pt(b.Max.X-padH, b.Max.Y-padV),
	}
	if content.Width() <= 0 || content.Height() <= 0 {
		return
	}
	canvas.PushClip(content)
	defer canvas.PopClip()

	font := t.font()
	lineH := t.lineH()
	textColor := cs.Text
	if disabled {
		textColor = cs.TextSecondary
	}
	if len(t.lines) == 0 {
		if !t.IsFocused() && t.cfg.placeholder != "" {
			// The placeholder sits exactly where the first content line would be,
			// not centred in the box, so it does not jump when typing begins.
			y := t.lineTop(content, 0)
			canvas.DrawText(t.cfg.placeholder, geometry.NewRect(content.Min.X, y, content.Width(), lineH), font, cs.TextSecondary, false, widget.TextAlignLeft)
		}
	} else {
		t.drawSelection(canvas, content, font, lineH)
		for i, line := range t.lines {
			y := t.lineTop(content, i)
			if y >= content.Max.Y {
				break
			}
			canvas.DrawText(line, geometry.NewRect(content.Min.X, y, content.Width(), lineH), font, textColor, false, widget.TextAlignLeft)
		}
	}
	t.caretShown = false
	if t.IsFocused() && !disabled && !t.cfg.readOnly {
		t.scheduleFrame(ctx)
		if t.caretVisible(ctx.Now()) {
			t.caretShown = true
			x, y := t.caretXY(content, lineH)
			if x >= 0 {
				canvas.DrawRect(geometry.NewRect(x, y, 1.5, lineH), cs.Accent)
			}
		}
	}
}

// scheduleFrame keeps animation frames coming while the field is focused so
// TickAnimation can flip the caret. Invalidating a rect from Draw is not
// enough: the retained renderer reuses the cached scene unless the widget is
// itself marked for redraw.
func (t *TextAreaWidget) scheduleFrame(ctx widget.Context) {
	if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		ctx.InvalidateRect(t.Bounds())
	}
}

// TickAnimation runs every frame before layout. While the field is focused it
// keeps frames coming and repaints when the caret's blink phase changes.
// With reduced motion the caret stays on and nothing is scheduled.
func (t *TextAreaWidget) TickAnimation(ctx widget.Context) {
	if !t.IsFocused() || !t.IsEnabled() || t.cfg.readOnly || reducedMotion(t.theme) {
		return
	}
	t.scheduleFrame(ctx)
	if t.caretVisible(ctx.Now()) != t.caretShown {
		t.SetNeedsRedraw(true)
		t.InvalidateScene()
	}
}

// caretVisible reports whether the focused caret is lit at now. The blink
// restarts at the last click or key, and reduced motion keeps it on.
func (t *TextAreaWidget) caretVisible(now time.Time) bool {
	if reducedMotion(t.theme) {
		return true
	}
	if t.blinkFrom.IsZero() {
		return caretOnTextArea(now)
	}
	return caretOnTextArea(time.Unix(0, now.Sub(t.blinkFrom).Nanoseconds()))
}

// restartBlink shows the caret solid from now, so it never blinks out while
// the user is typing or has just clicked.
func (t *TextAreaWidget) restartBlink(ctx widget.Context) {
	if ctx != nil {
		t.blinkFrom = ctx.Now()
	} else {
		t.blinkFrom = time.Now()
	}
}

// caretXY returns the caret's x,y for the current caret rune index.
func (t *TextAreaWidget) caretXY(content geometry.Rect, lineH float32) (float32, float32) {
	if len(t.lines) == 0 {
		return content.Min.X, content.Min.Y
	}
	font := t.font()
	var x float32
	idx := len(t.lines) - 1
	withAreaMetrics(func(canvas widget.Canvas) {
		measure := func(s string) float32 { return canvas.MeasureText(s, font, false) }
		for i, line := range t.lines {
			ln := utf8.RuneCountInString(line)
			end := t.lineStarts[i] + ln
			if t.caret >= t.lineStarts[i] && t.caret <= end {
				idx = i
				col := min(max(0, t.caret-t.lineStarts[i]), ln)
				x = content.Min.X + measure(string([]rune(line)[:col]))
				return
			}
		}
	})
	y := content.Min.Y + float32(idx)*lineH
	return x, y
}

// Event routes keys and mouse. Returns true when consumed.
func (t *TextAreaWidget) Event(ctx widget.Context, e event.Event) bool {
	if me, ok := e.(*event.MouseEvent); ok {
		return t.mouse(ctx, me)
	}
	ke, ok := e.(*event.KeyEvent)
	if !ok || !t.IsFocused() || !t.IsEnabled() {
		return false
	}
	if !ke.IsPress() && !ke.IsRepeat() {
		return true
	}
	t.restartBlink(ctx)
	// A caret can be stale if the value was written externally (the app set the
	// signal directly); clamp before any movement or mutation so a slice by caret
	// never reads out of range.
	t.clampCaret()
	if t.keyPreHandler != nil && t.keyPreHandler(ctx, ke) {
		return true
	}
	// A read-only field lets the user select and copy but never edits. Clipboard
	// and movement keys still work; editing keys (typing, Backspace, Delete,
	// Enter, paste, cut) are consumed and do nothing.
	if t.cfg.readOnly {
		if t.clipboardKey(ke) {
			t.clampCaret()
			t.MarkNeedsLayout()
			t.SetNeedsRedraw(true)
			return true
		}
		switch ke.Key {
		case event.KeyLeft, event.KeyRight, event.KeyHome, event.KeyEnd, event.KeyUp, event.KeyDown:
			t.moveCaret(ke.Key, ke.IsShift())
			t.clampCaret()
			t.MarkNeedsLayout()
			t.SetNeedsRedraw(true)
			return true
		case event.KeyEnter, event.KeyBackspace, event.KeyDelete:
			return true // would edit
		default:
			// Typing is swallowed; everything else (Tab, Escape, app
			// shortcuts) passes on as it would from an unfocused field.
			return ke.HasRune() && !ke.IsCtrl() && !ke.IsAlt()
		}
	}
	if t.clipboardKey(ke) {
		t.clampCaret()
		t.MarkNeedsLayout()
		t.SetNeedsRedraw(true)
		return true
	}
	switch ke.Key {
	case event.KeyEnter:
		if ke.IsShift() && t.cfg.onSubmit != nil {
			t.deleteSelection()
			t.insertNewline()
		} else if t.cfg.onSubmit == nil {
			t.deleteSelection()
			t.submit()
		} else {
			t.submit()
		}
		t.MarkNeedsLayout()
		t.SetNeedsRedraw(true)
		return true
	case event.KeyBackspace:
		if !t.deleteSelection() {
			t.backspace()
		}
	case event.KeyDelete:
		if !t.deleteSelection() {
			t.deleteForward()
		}
	case event.KeyLeft, event.KeyRight, event.KeyHome, event.KeyEnd, event.KeyUp, event.KeyDown:
		t.moveCaret(ke.Key, ke.IsShift())
	default:
		if ke.HasRune() && !ke.IsCtrl() && !ke.IsAlt() {
			t.deleteSelection()
			t.insertRune(ke.Rune)
		} else {
			return false
		}
	}
	t.clampCaret()
	t.MarkNeedsLayout()
	t.SetNeedsRedraw(true)
	return true
}

func (t *TextAreaWidget) mouse(ctx widget.Context, me *event.MouseEvent) bool {
	var owner widget.Widget = t
	if t.focusOwner != nil {
		owner = t.focusOwner
	}
	switch me.MouseType {
	case event.MouseMove, event.MouseDrag:
		// A press inside the field captured the pointer, so the drag keeps
		// extending the selection even outside the field.
		if !t.dragging {
			return false
		}
		t.placeCaret(me.Position)
		t.SetNeedsRedraw(true)
		return true
	case event.MouseRelease:
		if !t.dragging {
			return false
		}
		t.dragging = false
		if cap, ok := ctx.(widget.PointerCapturer); ok {
			cap.ReleasePointer(owner)
		}
		if t.anchor == t.caret {
			t.anchor = -1
		}
		t.SetNeedsRedraw(true)
		return true
	case event.MousePress:
	default:
		return false
	}
	if me.Button != event.ButtonLeft || !t.Bounds().Contains(me.Position) {
		return false
	}
	ctx.RequestFocus(owner)
	t.restartBlink(ctx)
	if me.Modifiers().IsShift() {
		// Shift+click extends the selection from where the caret was.
		if t.anchor < 0 {
			t.anchor = t.caret
		}
	} else {
		t.anchor = -1
	}
	t.placeCaret(me.Position)
	if t.anchor < 0 {
		t.anchor = t.caret
	}
	t.dragging = true
	if cap, ok := ctx.(widget.PointerCapturer); ok {
		cap.CapturePointer(owner)
	}
	t.MarkNeedsLayout()
	t.SetNeedsRedraw(true)
	return true
}

// placeCaret sets the caret to the rune nearest the click position.
func (t *TextAreaWidget) placeCaret(pos geometry.Point) {
	content := t.contentRect()
	if len(t.lines) == 0 {
		t.caret = utf8.RuneCountInString(t.valueString())
		return
	}
	lineH := t.lineH()
	idx := int((pos.Y - content.Min.Y) / lineH)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(t.lines) {
		idx = len(t.lines) - 1
	}
	line := t.lines[idx]
	ln := utf8.RuneCountInString(line)
	font := t.font()
	withAreaMetrics(func(canvas widget.Canvas) {
		measure := func(s string) float32 { return canvas.MeasureText(s, font, false) }
		col := 0
		for col < ln {
			prefix := string([]rune(line)[:col+1])
			if content.Min.X+measure(prefix) > pos.X {
				break
			}
			col++
		}
		t.caret = t.lineStarts[idx] + col
	})
	t.clampCaret()
}

// contentRect returns the text drawing rect (bounds inset by the field padding).
func (t *TextAreaWidget) contentRect() geometry.Rect {
	b := t.Bounds()
	padH := t.cfg.padH
	padV := t.cfg.padV
	return geometry.Rect{
		Min: geometry.Pt(b.Min.X+padH, b.Min.Y+padV),
		Max: geometry.Pt(b.Max.X-padH, b.Max.Y-padV),
	}
}

// IsFocusable implements [widget.Focusable]; the field takes keyboard focus.
func (t *TextAreaWidget) IsFocusable() bool {
	return t.IsVisible() && t.IsEnabled()
}

// caretOnTextArea reports whether the focused caret is in its visible half of
// the blink cycle at now.
func caretOnTextArea(now time.Time) bool {
	return (now.UnixNano()/int64(textAreaCaretBlinkPeriod/2))%2 == 0
}

// areaMetrics lazily allocates a canvas used only to measure text widths for
// wrapping and caret placement. It is not used to draw.
var areaMetrics = struct {
	sync.Mutex
	canvas widget.Canvas
}{}

func withAreaMetrics(fn func(widget.Canvas)) {
	areaMetrics.Lock()
	defer areaMetrics.Unlock()
	if areaMetrics.canvas == nil {
		areaMetrics.canvas = render.NewCanvas(gg.NewContext(1, 1), 1, 1)
	}
	fn(areaMetrics.canvas)
}

// wrapAreaLines prefers a word boundary. If a single token is too wide it is
// split at a rune boundary so paths, URLs and long code tokens cannot overflow.
func wrapAreaLines(s string, width float32, measure func(string) float32) []string {
	if s == "" || width <= 0 || width >= geometry.Infinity {
		return []string{s}
	}
	var lines []string
	for runes := []rune(s); len(runes) != 0; {
		end := fitAreaRunes(runes, width, measure)
		if end < len(runes) && !unicode.IsSpace(runes[end]) {
			for i := end - 1; i > 0; i-- {
				if unicode.IsSpace(runes[i]) {
					end = i
					break
				}
			}
		}
		lines = append(lines, strings.TrimRightFunc(string(runes[:end]), unicode.IsSpace))
		runes = runes[end:]
		for len(runes) != 0 && unicode.IsSpace(runes[0]) {
			runes = runes[1:]
		}
	}
	return lines
}

func fitAreaRunes(runes []rune, width float32, measure func(string) float32) int {
	if len(runes) == 0 {
		return 0
	}
	lo, hi := 0, min(len(runes), 16)
	for measure(string(runes[:hi])) <= width {
		lo = hi
		if hi == len(runes) {
			return hi
		}
		hi = min(len(runes), hi*2)
	}
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if measure(string(runes[:mid])) <= width {
			lo = mid
		} else {
			hi = mid
		}
	}
	return max(1, lo)
}
