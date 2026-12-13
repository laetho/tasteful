package component

import (
	"strings"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// CompletionItem is one candidate in a [TextAreaCompletion] popup. It carries the
// stable ID (what gets inserted), a display Label, an optional Detail line and an
// optional Group heading so the popup can group candidates under section headers
// (for example by harness).
type CompletionItem struct {
	ID     string
	Label  string
	Detail string
	Group  string
}

// Completion popup geometry. These are stable, tasteful-consistent constants that
// the painter uses directly (mirroring the PopupMenu's own literals).
const (
	completionDefaultWidth      float32 = 260.0
	completionMinWidth          float32 = 200.0
	completionMaxWidth          float32 = 400.0
	completionDefaultRowH       float32 = 40.0
	completionReservedDetailH   float32 = 10.0 // extra height for a two-line (title+description) row
	completionDefaultMaxVisible         = 7
	completionPadH              float32 = 12.0
	completionPadV              float32 = 8.0
	completionBorderWidth       float32 = 1.0
	completionHoverInset        float32 = 3.0
	completionFontSize                  = tasteful.SizeBody
	completionHeaderFont                = tasteful.SizeSecondary
)

// completionConfig holds the resolved options for a [TextAreaCompletion].
type completionConfig struct {
	trigger    rune
	onSelect   func(CompletionItem)
	filter     func(query string, items []CompletionItem) []CompletionItem
	width      float32
	rowH       float32
	maxVisible int
}

// CompletionOption configures a [TextAreaCompletion].
type CompletionOption func(*completionConfig)

// CompletionTrigger sets the character that opens the popup (default '@').
func CompletionTrigger(r rune) CompletionOption {
	return func(c *completionConfig) { c.trigger = r }
}

// CompletionOnSelect sets the callback fired when the user accepts a candidate.
// The popup inserts the accepted item's ID (via the field's ReplaceRange) before
// calling it, so the callback can record the choice.
func CompletionOnSelect(fn func(CompletionItem)) CompletionOption {
	return func(c *completionConfig) { c.onSelect = fn }
}

// CompletionFilter replaces the default filter with a custom one. It receives the
// current query text and the candidate items and returns the items to show, in
// display order (grouping is preserved from the group field). The default filter
// is a case-insensitive substring match on ID, Label and Detail.
func CompletionFilter(fn func(query string, items []CompletionItem) []CompletionItem) CompletionOption {
	return func(c *completionConfig) { c.filter = fn }
}

// CompletionWidth sets the popup width in logical pixels (default 260).
func CompletionWidth(v float32) CompletionOption {
	return func(c *completionConfig) {
		if v > 0 {
			c.width = v
		}
	}
}

// CompletionRowHeight sets the candidate row height in logical pixels (default 40).
func CompletionRowHeight(v float32) CompletionOption {
	return func(c *completionConfig) {
		if v > 0 {
			c.rowH = v
		}
	}
}

// CompletionMaxVisible sets how many candidate rows are shown before the popup
// scrolls (default 7).
func CompletionMaxVisible(n int) CompletionOption {
	return func(c *completionConfig) {
		if n > 0 {
			c.maxVisible = n
		}
	}
}

// completionRow is one positioned row in a [CompletionWidget]: either a section
// header (Group) or a candidate item.
type completionRow struct {
	header  bool
	group   string
	item    CompletionItem
	itemIdx int // index into the filtered items slice, -1 for a header
	height  float32
}

// CompletionWidget is a Tasteful-owned completion popup for a [TextAreaWidget].
//
// It is an overlay anchored to the text field's caret (see
// [TextAreaWidget.CaretAnchorRect]) and grouped by [CompletionItem.Group]. Unlike
// the [PopupMenu] it never takes keyboard focus: the field keeps focus so typing
// continues to filter the candidates. The widget installs itself as the field's
// key pre-handler (via [TextAreaWidget.SetKeyPreHandler]) and routes Up/Down,
// Enter/Tab, Escape and Space while it is open, falling back to normal editing
// otherwise.
//
// The completion is owned by an app that rebuilds its tree every frame, but it
// lives as an overlay (like the menu), so an open popup survives a rebuild. theme
// may be nil to use the default (light) palette.
func TextAreaCompletion(theme *tasteful.Theme, text *TextAreaWidget, opts ...CompletionOption) *CompletionWidget {
	cfg := completionConfig{trigger: '@', rowH: completionDefaultRowH, maxVisible: completionDefaultMaxVisible, width: completionDefaultWidth}
	for _, o := range opts {
		o(&cfg)
	}
	c := &CompletionWidget{
		theme:     theme,
		text:      text,
		cfg:       cfg,
		cs:        colorsOf(theme),
		highlight: -1,
	}
	c.SetVisible(true)
	c.SetEnabled(true)
	if text != nil {
		text.SetKeyPreHandler(c.handleKey)
	}
	return c
}

// CompletionWidget is the [TextAreaCompletion] implementation.
type CompletionWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	text  *TextAreaWidget
	cfg   completionConfig
	cs    tasteful.ColorScheme

	all   []CompletionItem // candidate pool (unfiltered)
	items []CompletionItem // filtered, shown
	rows  []completionRow

	// open and highlight are owned by the overlay, so a tree rebuild while the
	// popup is open neither closes it nor resets the selection.
	open      bool
	highlight int // index into items (-1 none)
	scroll    int // index of the first visible row

	anchor    widget.Widget
	dismissFn func()
	ctx       widget.Context
}

// Compile-time interface checks.
var (
	_ widget.Widget    = (*CompletionWidget)(nil)
	_ a11y.Accessible  = (*CompletionWidget)(nil)
	_ widget.Focusable = (*CompletionWidget)(nil)
)

// noMatchItem is the synthetic row shown when a query matches no candidate, so the
// popup does not silently vanish mid-typing.
func noMatchItem() CompletionItem { return CompletionItem{ID: "\x00", Label: "No matching agents"} }

// SetTheme updates the popup's theme and color scheme. Call it when the owning
// app's theme changes after construction (the field is themed separately); the
// popup repaints with the new palette.
func (c *CompletionWidget) SetTheme(theme *tasteful.Theme) {
	c.theme = theme
	c.cs = colorsOf(theme)
	c.SetNeedsRedraw(true)
}

// SetItems replaces the candidate pool and re-filters if the popup is open. The
// owner calls this when the candidates (for example the delegation roster) change.
func (c *CompletionWidget) SetItems(items []CompletionItem) {
	c.all = append([]CompletionItem(nil), items...)
	if c.open {
		c.refilter()
	}
}

// Items returns the currently filtered items.
func (c *CompletionWidget) Items() []CompletionItem { return c.items }

// IsOpen reports whether the popup is currently shown.
func (c *CompletionWidget) IsOpen() bool { return c.open }

// Highlighted returns the index of the highlighted item into [Items], or -1.
func (c *CompletionWidget) Highlighted() int { return c.highlight }

// Selected returns the highlighted item, if any.
func (c *CompletionWidget) Selected() (CompletionItem, bool) {
	if c.highlight >= 0 && c.highlight < len(c.items) {
		return c.items[c.highlight], true
	}
	return CompletionItem{}, false
}

// Open pushes the popup as an overlay anchored to the field's caret and re-filters
// from the current value. It returns true when the popup was opened.
func (c *CompletionWidget) Open(ctx widget.Context) bool {
	if ctx == nil || c.text == nil {
		return false
	}
	return c.openAt(ctx, c.text.CaretAnchorRect())
}

// OpenAt pushes the popup as an overlay at the given window-space anchor rect.
func (c *CompletionWidget) OpenAt(ctx widget.Context, anchorRect geometry.Rect) bool {
	if ctx == nil {
		return false
	}
	return c.openAt(ctx, anchorRect)
}

func (c *CompletionWidget) openAt(ctx widget.Context, anchorRect geometry.Rect) bool {
	om := ctx.OverlayManager()
	if om == nil {
		return false
	}
	if !c.open {
		c.open = true
		c.ctx = ctx
		c.anchor = anchorForRect(anchorRect)
		c.dismissFn = func() { om.RemoveOverlay(c) }
		om.PushOverlay(c, func() { c.close(ctx) })
	}
	c.refilter()
	size := c.naturalSize()
	pos := c.positionFor(anchorRect, size, ctx.WindowSize())
	c.SetBounds(geometry.FromPointSize(pos, size))
	c.SetVisible(true)
	c.SetEnabled(true)
	c.SetNeedsRedraw(true)
	return true
}

// Close removes the popup overlay and returns focus to the field's anchor.
func (c *CompletionWidget) Close(ctx widget.Context) { c.close(ctx) }

// close is the shared close path used both by [CompletionWidget.Close] and by the
// overlay's dismiss callback (so an externally-dismissed overlay stays closed).
func (c *CompletionWidget) close(ctx widget.Context) {
	if !c.open {
		return
	}
	c.open = false
	if c.dismissFn != nil {
		c.dismissFn()
	}
	c.ctx = nil
	c.SetNeedsRedraw(true)
}

// refilter recomputes the visible items from the field value+caret, rebuilds the
// rows and repositions the popup. It is called before every key while open so
// typing narrows the list, and after the candidate pool changes.
func (c *CompletionWidget) refilter() {
	if c.text == nil {
		return
	}
	c.refilterAt(c.text.valueString(), c.text.CaretIndex())
}

// refilterAt is [CompletionWidget.refilter] for an explicit value and caret. The
// pre-handler passes the projected value and caret (what the field will hold
// after the pending key) so the visible list narrows as the user types, without
// the one-character lag that reading only the *current* value would introduce.
func (c *CompletionWidget) refilterAt(value string, caret int) {
	query := c.queryFor(value, caret)
	if c.cfg.filter != nil {
		c.items = c.cfg.filter(query, c.all)
	} else {
		c.items = c.filterItems(query, c.all)
	}
	c.buildRows()
	if c.highlight >= len(c.items) {
		c.highlight = -1
	}
	if c.highlight < 0 {
		c.highlight = c.firstSelectable()
	}
	if c.open {
		c.reposition()
	}
}

// queryFor extracts the in-progress mention text after the trigger char up to the
// caret in the given value. If there is no active mention at the caret it returns
// "" (which shows every candidate).
func (c *CompletionWidget) queryFor(value string, caret int) string {
	start := c.mentionStartIn(value, caret)
	if start < 0 {
		return ""
	}
	rs := []rune(value)
	return string(rs[start+1 : caret])
}

// mentionQuery extracts the in-progress mention text from the field's current
// value and caret.
func (c *CompletionWidget) mentionQuery() string {
	if c.text == nil {
		return ""
	}
	return c.queryFor(c.text.valueString(), c.text.CaretIndex())
}

// mentionStart returns the rune index of the trigger char that starts the mention
// token active at the caret in the field's current value, or -1.
func (c *CompletionWidget) mentionStart() int {
	if c.text == nil {
		return -1
	}
	return c.mentionStartIn(c.text.valueString(), c.text.CaretIndex())
}

// mentionStartIn returns the rune index of the trigger char that starts the mention
// token active at the caret in the given value, or -1 if the caret is not inside a
// mention.
func (c *CompletionWidget) mentionStartIn(value string, caret int) int {
	rs := []rune(value)
	if caret > len(rs) {
		caret = len(rs)
	}
	body := rs[:caret]
	for i := len(body) - 1; i >= 0; i-- {
		if body[i] == c.cfg.trigger && (i == 0 || !completionIsWordRune(body[i-1])) {
			return i
		}
	}
	return -1
}

// projectValue returns the value and caret the field will hold after it processes
// the given key event, so the pre-handler can filter against the soon-to-be text.
// It handles the characters that edit the buffer (printable, Backspace, Delete)
// and leaves everything else unchanged (the completion closes on navigation).
func projectValue(value string, caret int, ke *event.KeyEvent) (string, int) {
	rs := []rune(value)
	if caret < 0 {
		caret = 0
	}
	if caret > len(rs) {
		caret = len(rs)
	}
	switch ke.Key {
	case event.KeyBackspace:
		if caret >= 1 {
			rs = append(rs[:caret-1], rs[caret:]...)
			caret--
		}
	case event.KeyDelete:
		if caret < len(rs) {
			rs = append(rs[:caret], rs[caret+1:]...)
		}
	default:
		if ke.HasRune() && !ke.IsCtrl() && !ke.IsAlt() {
			rs = append(rs[:caret], append([]rune{ke.Rune}, rs[caret:]...)...)
			caret++
		}
	}
	return string(rs), caret
}

// mentionRange returns the rune half-open [start,end) range of the active mention
// token (the trigger and the typed id), for ReplaceRange.
func (c *CompletionWidget) mentionRange() (int, int) {
	start := c.mentionStart()
	if start < 0 {
		return c.text.CaretIndex(), c.text.CaretIndex()
	}
	return start, c.text.CaretIndex()
}

func (c *CompletionWidget) filterItems(query string, items []CompletionItem) []CompletionItem {
	if query == "" {
		return append([]CompletionItem(nil), items...)
	}
	q := strings.ToLower(query)
	out := make([]CompletionItem, 0, len(items))
	for _, it := range items {
		if strings.Contains(strings.ToLower(it.ID), q) ||
			strings.Contains(strings.ToLower(it.Label), q) {
			out = append(out, it)
		}
	}
	if len(out) == 0 {
		return []CompletionItem{noMatchItem()}
	}
	return out
}

func (c *CompletionWidget) buildRows() {
	c.rows = c.rows[:0]
	prev := ""
	for i, it := range c.items {
		if it.Group != "" && it.Group != prev {
			c.rows = append(c.rows, completionRow{header: true, group: it.Group, itemIdx: -1, height: c.headerHeight()})
		}
		prev = it.Group
		// A candidate with a description is a two-line row (title + muted detail);
		// otherwise it is a single title-only row.
		h := c.rowHeight()
		if it.Detail != "" {
			h = c.twoLineHeight()
		}
		c.rows = append(c.rows, completionRow{header: false, item: it, itemIdx: i, height: h})
	}
}

func (c *CompletionWidget) firstSelectable() int {
	for i := range c.items {
		if c.items[i].ID != "\x00" {
			return i
		}
	}
	return -1
}

func (c *CompletionWidget) move(dir int) {
	if len(c.items) == 0 {
		return
	}
	next := c.highlight
	for {
		next += dir
		if next < 0 || next >= len(c.items) {
			break
		}
		if c.items[next].ID != "\x00" {
			break
		}
	}
	if next < 0 || next >= len(c.items) || c.items[next].ID == "\x00" {
		return
	}
	c.highlight = next
	c.scrollTo(c.highlight)
	c.SetNeedsRedraw(true)
}

func (c *CompletionWidget) scrollTo(itemIdx int) {
	row := c.rowForItem(itemIdx)
	if row < 0 {
		return
	}
	if row < c.scroll {
		c.scroll = row
	}
	if row >= c.scroll+c.maxVisible() {
		c.scroll = row - c.maxVisible() + 1
	}
	if c.scroll < 0 {
		c.scroll = 0
	}
}

// selectItem inserts the highlighted item's ID (followed by a space) into the
// field's mention body — the text after the trigger char, so the trigger stays put
// and the resulting token reads "trigger+ID" (for example "@pi") — closes the
// popup and fires the onSelect callback. A mention body that is empty (no trigger
// in range) inserts the ID at the caret.
func (c *CompletionWidget) selectItem(ctx widget.Context) {
	it, ok := c.Selected()
	if !ok || it.ID == "\x00" {
		c.Close(ctx)
		return
	}
	if c.cfg.onSelect != nil {
		c.cfg.onSelect(it)
	}
	start, end := c.mentionRange()
	if start >= 0 {
		// Keep the trigger character: replace only the body after it.
		start++
	}
	c.text.ReplaceRange(start, end, it.ID+" ")
	c.Close(ctx)
}

// reposition recomputes the popup's size and position from the (possibly moved)
// caret anchor, so a filtered, re-anchored popup stays under the caret.
func (c *CompletionWidget) reposition() {
	if c.ctx == nil || c.text == nil || !c.open {
		return
	}
	anchor := c.text.CaretAnchorRect()
	size := c.naturalSize()
	pos := c.positionFor(anchor, size, c.ctx.WindowSize())
	c.SetBounds(geometry.FromPointSize(pos, size))
	c.SetNeedsRedraw(true)
}

// handleKey is the field's key pre-handler. While the popup is open it routes
// navigation and selection keys; otherwise it opens on the trigger character.
func (c *CompletionWidget) handleKey(ctx widget.Context, ke *event.KeyEvent) bool {
	if !ke.IsPress() && !ke.IsRepeat() {
		return true
	}
	if c.open {
		switch ke.Key {
		case event.KeyUp:
			c.move(-1)
			return true
		case event.KeyDown:
			c.move(1)
			return true
		case event.KeyEnter, event.KeyTab:
			if c.highlight >= 0 {
				c.selectItem(ctx)
			}
			return true
		case event.KeyEscape:
			c.Close(ctx)
			return true
		case event.KeySpace:
			// A space terminates the mention: close and let the field insert it.
			c.Close(ctx)
			return false
		case event.KeyHome, event.KeyEnd, event.KeyLeft, event.KeyRight:
			// Moving the caret out of the mention closes the popup; the field then
			// performs the move.
			c.Close(ctx)
			return false
		default:
			// A space terminates the mention: close and let the field insert it
			// (space arrives with Key=0 and Rune=' '). Any other editing key
			// (printable, Backspace, Delete) narrows the list; the field then
			// performs the edit. Filter against the projected value so the visible
			// list is current for the character being typed.
			if ke.HasRune() && ke.Rune == ' ' {
				c.Close(ctx)
				return false
			}
			pv, pc := projectValue(c.text.valueString(), c.text.CaretIndex(), ke)
			if pv != c.text.valueString() || pc != c.text.CaretIndex() {
				c.refilterAt(pv, pc)
			}
			return false
		}
	}
	// Closed: a bare trigger character opens the popup. It is inserted by the
	// field immediately after this hook returns false.
	if ke.HasRune() && !ke.IsCtrl() && !ke.IsAlt() && ke.Rune == c.cfg.trigger {
		if ctx != nil && ctx.OverlayManager() != nil {
			c.openAt(ctx, c.text.CaretAnchorRect())
		}
	}
	return false
}

func (c *CompletionWidget) rowHeight() float32     { return c.cfg.rowH }
func (c *CompletionWidget) twoLineHeight() float32 { return c.cfg.rowH + completionReservedDetailH }
func (c *CompletionWidget) headerHeight() float32  { return c.cfg.rowH * 0.7 }
func (c *CompletionWidget) maxVisible() int {
	if c.cfg.maxVisible > 0 {
		return c.cfg.maxVisible
	}
	return completionDefaultMaxVisible
}

func (c *CompletionWidget) rowForItem(itemIdx int) int {
	for i, r := range c.rows {
		if !r.header && r.itemIdx == itemIdx {
			return i
		}
	}
	return -1
}

// completionIsWordRune reports whether r would make a preceding trigger part of a
// word (mirrors harness.ParseMentions).
func completionIsWordRune(r rune) bool {
	return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

// naturalSize returns the popup's preferred footprint.
func (c *CompletionWidget) naturalSize() geometry.Size {
	h := c.contentHeight()
	if max := c.maxHeight(); h > max {
		h = max
	}
	return geometry.Sz(c.width(), h)
}

func (c *CompletionWidget) contentHeight() float32 {
	h := completionPadV * 2
	for _, r := range c.rows {
		h += r.height
	}
	return h
}

func (c *CompletionWidget) maxHeight() float32 {
	return float32(c.maxVisible())*c.twoLineHeight() + completionPadV*2
}

func (c *CompletionWidget) width() float32 {
	w := c.cfg.width
	if w <= 0 {
		w = completionDefaultWidth
	}
	switch {
	case w < completionMinWidth:
		return completionMinWidth
	case w > completionMaxWidth:
		return completionMaxWidth
	default:
		return w
	}
}

// positionFor lays the popup out relative to the anchor rect, flipping past an
// out-of-window edge and then clamping within the window.
func (c *CompletionWidget) positionFor(anchor geometry.Rect, size geometry.Size, window geometry.Size) geometry.Point {
	gap := float32(2)
	pos := geometry.Pt(anchor.Min.X, anchor.Max.Y+gap)
	if pos.X+size.Width > window.Width {
		pos.X = window.Width - size.Width
	}
	if pos.Y+size.Height > window.Height {
		pos.Y = anchor.Min.Y - size.Height - gap
	}
	if pos.X < 0 {
		pos.X = 0
	}
	if pos.Y < 0 {
		pos.Y = 0
	}
	return pos
}

// Layout reports the popup's natural (height-capped) size.
func (c *CompletionWidget) Layout(_ widget.Context, cons geometry.Constraints) geometry.Size {
	return cons.Constrain(c.naturalSize())
}

// Draw paints the rounded popup surface and its visible rows.
func (c *CompletionWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	if canvas == nil || c.Bounds().IsEmpty() {
		return
	}
	b := c.Bounds()
	cs := c.cs
	radius := cardRadius(c.theme)

	shadow := geometry.Rect{
		Min: geometry.Pt(b.Min.X+tasteful.ElevationOverlay.OffsetX, b.Min.Y+tasteful.ElevationOverlay.OffsetY),
		Max: geometry.Pt(b.Max.X+tasteful.ElevationOverlay.OffsetX, b.Max.Y+tasteful.ElevationOverlay.OffsetY),
	}
	canvas.DrawRoundRect(shadow, cs.Text.WithAlpha(tasteful.OpacityDivider), radius)
	canvas.DrawRoundRect(b, cs.Surface, radius)
	canvas.StrokeRoundRect(b, cs.Divider, radius, completionBorderWidth)

	canvas.PushClip(b)
	defer canvas.PopClip()

	fontSize := c.theme.FontSize(completionFontSize)
	headerFont := c.theme.FontSize(completionHeaderFont)
	hoverRadius := c.theme.Radii().S
	if c.scroll >= len(c.rows) {
		c.scroll = 0
	}
	innerW := b.Width() - 2*completionPadH

	tops := make([]float32, len(c.rows))
	accum := float32(0)
	for i := range c.rows {
		tops[i] = accum
		accum += c.rows[i].height
	}
	base := tops[c.scroll]

	for i := c.scroll; i < len(c.rows); i++ {
		r := c.rows[i]
		top := b.Min.Y + tops[i] - base
		rect := geometry.Rect{
			Min: geometry.Pt(b.Min.X, top),
			Max: geometry.Pt(b.Max.X, top+r.height),
		}
		if r.header {
			canvas.DrawText(elideTruncate(canvas, strings.ToUpper(r.group), innerW, headerFont, true),
				geometry.NewRect(b.Min.X+completionPadH, top, innerW, r.height),
				headerFont, cs.TextSecondary, true, widget.TextAlignLeft)
			continue
		}
		if i == c.rowForItem(c.highlight) {
			hi := geometry.Rect{
				Min: geometry.Pt(rect.Min.X+completionHoverInset, rect.Min.Y+completionHoverInset),
				Max: geometry.Pt(rect.Max.X-completionHoverInset, rect.Max.Y-completionHoverInset),
			}
			canvas.DrawRoundRect(hi, cs.Accent.WithAlpha(tasteful.OpacityHover), hoverRadius)
		}
		if r.item.Detail == "" {
			// Single-line row: the title is vertically centred in the row.
			canvas.DrawText(elideTruncate(canvas, r.item.Label, innerW, fontSize, false),
				geometry.NewRect(rect.Min.X+completionPadH, rect.Min.Y, innerW, r.height),
				fontSize, cs.Text, false, widget.TextAlignLeft)
			continue
		}
		// Two-line row: title in the top half, muted description in the bottom
		// half, so the two never overlap and both are width-truncated.
		half := r.height / 2
		canvas.DrawText(elideTruncate(canvas, r.item.Label, innerW, fontSize, false),
			geometry.NewRect(rect.Min.X+completionPadH, rect.Min.Y, innerW, half),
			fontSize, cs.Text, false, widget.TextAlignLeft)
		canvas.DrawText(elideTruncate(canvas, r.item.Detail, innerW, headerFont, false),
			geometry.NewRect(rect.Min.X+completionPadH, rect.Min.Y+half, innerW, half),
			headerFont, cs.TextSecondary, false, widget.TextAlignLeft)
	}
}

// elideTruncate returns text, truncated with a leading ellipsis if needed so it
// fits width at the given font size. It is the popup's own width clamp: the
// canvas DrawText does not clip horizontally, so long group names, labels and
// descriptions are narrowed here instead of overflowing the popup.
func elideTruncate(canvas widget.Canvas, text string, width float32, fontSize float32, bold bool) string {
	if text == "" || width <= 0 || canvas == nil {
		return text
	}
	if canvas.MeasureText(text, fontSize, bold) <= width {
		return text
	}
	const ellipsis = "…"
	runes := []rune(text)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if canvas.MeasureText(string(runes[:mid])+ellipsis, fontSize, bold) <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:lo]) + ellipsis
}

// Event handles pointer interaction; the popup never grabs keyboard focus, so keys
// continue to reach the field (which routes them through the pre-handler).
func (c *CompletionWidget) Event(ctx widget.Context, e event.Event) bool {
	if !c.open || !c.IsVisible() || !c.IsEnabled() {
		return false
	}
	me, ok := e.(*event.MouseEvent)
	if !ok {
		return false
	}
	switch me.MouseType {
	case event.MouseMove:
		if !c.Bounds().Contains(me.Position) {
			return false
		}
		if i, ok := c.itemAt(me.Position); ok {
			c.highlight = i
			c.SetNeedsRedraw(true)
		}
		return true
	case event.MousePress:
		if me.Button != event.ButtonLeft || !c.Bounds().Contains(me.Position) {
			return false
		}
		if i, ok := c.itemAt(me.Position); ok {
			c.highlight = i
			c.selectItem(ctx)
		}
		return true
	}
	return false
}

func (c *CompletionWidget) itemAt(p geometry.Point) (int, bool) {
	accum := c.Bounds().Min.Y - c.topOffset()
	for i := range c.rows {
		h := c.rows[i].height
		if p.Y >= accum && p.Y < accum+h {
			if c.rows[i].header {
				return -1, false
			}
			return c.rows[i].itemIdx, true
		}
		accum += h
	}
	return -1, false
}

func (c *CompletionWidget) topOffset() float32 {
	off := float32(0)
	for i := 0; i < c.scroll && i < len(c.rows); i++ {
		off += c.rows[i].height
	}
	return off
}

// IsFocusable reports whether the popup is a tab stop. The completion deliberately
// reports false so keyboard focus stays in the text field (which is what drives
// filtering and selection).
func (c *CompletionWidget) IsFocusable() bool { return false }

func (c *CompletionWidget) AccessibilityRole() a11y.Role { return a11y.RoleListBox }
func (c *CompletionWidget) AccessibilityLabel() string   { return "Completion" }
func (c *CompletionWidget) AccessibilityHint() string    { return "" }
func (c *CompletionWidget) AccessibilityValue() string   { return "" }
func (c *CompletionWidget) AccessibilityState() a11y.State {
	return a11y.State{Hidden: !c.IsVisible()}
}
func (c *CompletionWidget) AccessibilityActions() []a11y.Action { return nil }
