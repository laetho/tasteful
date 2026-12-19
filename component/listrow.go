package component

import (
	"math"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// ListRowOption configures a [ListRow].
type ListRowOption func(*listRowConfig)

// listRowConfig holds the resolved settings for a [ListRow].
type listRowConfig struct {
	title     string
	subtitle  string
	leading   widget.Widget
	trailing  widget.Widget
	selected  bool
	disabled  bool
	onClick   func()
	role      a11y.Role
	label     string
	radius    float32
	motion    *MotionState
	motionKey string
	focusKey  string
	padX      float32
	padY      float32
	sideGap   float32
	lineGap   float32
	titleSize float32 // 0 = tasteful.SizeBody
	muted     bool
	indicator bool
	// trailingOnHover hides the trailing widget until the row is hovered or
	// focused; see ListRowTrailingOnHover.
	trailingOnHover bool
}

// ListRowTitle sets the primary line text (rendered like chatNavRow's title at
// [tasteful.SizeBody]).
func ListRowTitle(s string) ListRowOption {
	return func(c *listRowConfig) { c.title = s }
}

// ListRowSubtitle sets the optional muted secondary line.
func ListRowSubtitle(s string) ListRowOption {
	return func(c *listRowConfig) { c.subtitle = s }
}

// ListRowPadding overrides the row's horizontal and vertical padding (the
// inset from the row edge to its content), letting a one-line row match a
// denser pitch than the default [tasteful.SpaceM]/[tasteful.SpaceS]. It is
// opt-in: the default ListRow keeps the token padding unchanged.
func ListRowPadding(x, y float32) ListRowOption {
	return func(c *listRowConfig) {
		if x >= 0 {
			c.padX = x
		}
		if y >= 0 {
			c.padY = y
		}
	}
}

// ListRowTitleGap overrides the gap on either side of the text column (the
// default [tasteful.SpaceS]). A row with no leading icon can set this to 0 so
// its title sits flush at the row's content edge, aligning with a plain text
// section label beside it.
func ListRowTitleGap(v float32) ListRowOption {
	return func(c *listRowConfig) {
		if v >= 0 {
			c.sideGap = v
		}
	}
}

// ListRowTitleSize sets the title font size in logical pixels before the
// theme's text scale (default [tasteful.SizeBody]).
func ListRowTitleSize(sp float32) ListRowOption {
	return func(c *listRowConfig) { c.titleSize = sp }
}

// ListRowMuted draws an unselected title in the secondary text colour, for
// nested rows that sit quieter than their parent.
func ListRowMuted(v bool) ListRowOption {
	return func(c *listRowConfig) { c.muted = v }
}

// ListRowIndicator shows the selected row with [PressableIndicator]: a quiet
// accent tint, a leading accent bar and a semibold accent title.
func ListRowIndicator() ListRowOption {
	return func(c *listRowConfig) { c.indicator = true }
}

// ListRowLeading adds a widget at the start of the row.
func ListRowLeading(w widget.Widget) ListRowOption {
	return func(c *listRowConfig) { c.leading = w }
}

// ListRowTrailing adds a widget at the end of the row.
func ListRowTrailing(w widget.Widget) ListRowOption {
	return func(c *listRowConfig) { c.trailing = w }
}

// ListRowTrailingOnHover shows the trailing widget only while the row is
// hovered, pressed or keyboard-focused, so a list of quiet rows does not
// repeat the same action icon on every line. The trailing widget keeps its
// space while hidden, so titles do not reflow when it appears.
func ListRowTrailingOnHover() ListRowOption {
	return func(c *listRowConfig) { c.trailingOnHover = true }
}

// ListRowSelected marks the row as the active one.
func ListRowSelected(v bool) ListRowOption {
	return func(c *listRowConfig) { c.selected = v }
}

// ListRowDisabled disables the row.
func ListRowDisabled(v bool) ListRowOption {
	return func(c *listRowConfig) { c.disabled = v }
}

// ListRowOnClick sets the activation callback.
func ListRowOnClick(fn func()) ListRowOption {
	return func(c *listRowConfig) { c.onClick = fn }
}

// ListRowRole sets the accessibility role (default [a11y.RoleButton]).
func ListRowRole(r a11y.Role) ListRowOption {
	return func(c *listRowConfig) { c.role = r }
}

// ListRowLabel overrides the accessibility label (defaults to the title).
func ListRowLabel(s string) ListRowOption {
	return func(c *listRowConfig) { c.label = s }
}

// ListRowRadius overrides the row corner radius (default the theme's S step,
// matching chatNavRow's quiet fill).
func ListRowRadius(v float32) ListRowOption {
	return func(c *listRowConfig) {
		if v >= 0 {
			c.radius = v
		}
	}
}

// ListRowMotion gives the row an app-owned [MotionState] that outlives widget
// rebuilds, keyed by key, so a mid-hover fade continues across a tree rebuild.
func ListRowMotion(state *MotionState, key string) ListRowOption {
	return func(c *listRowConfig) {
		c.motion = state
		c.motionKey = key
	}
}

// ListRowFocusKey sets the stable id used to restore keyboard focus to this row
// after a full widget-tree rebuild (see [PressableFocusKey]).
func ListRowFocusKey(key string) ListRowOption {
	return func(c *listRowConfig) { c.focusKey = key }
}

// ListRow is a clickable, keyboard-accessible list row built on [Pressable]: a
// title, an optional muted secondary line, optional leading and trailing
// widgets, a selected fill, and single-line ellipsis truncation on the title
// and subtitle. It reproduces the two-line sidebar chat row (title on the first
// line, a muted sub-label on the second) with a quiet hover fill.
//
//	component.ListRow(theme,
//		component.ListRowTitle("Design review"),
//		component.ListRowSubtitle("project: tasteful"),
//		component.ListRowSelected(state.active == review.ID),
//		component.ListRowOnClick(func() { state.active = review.ID }),
//	)
//
// It is labelled to assistive tech as a button (or the role from
// [ListRowRole]) with the title as the label.
func ListRow(theme *tasteful.Theme, opts ...ListRowOption) *PressableWidget {
	cfg := listRowConfig{
		role:    a11y.RoleButton,
		padX:    tasteful.SpaceM,
		padY:    tasteful.SpaceS,
		sideGap: tasteful.SpaceS,
		lineGap: tasteful.SpaceXXS,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	body := &listRowBody{theme: theme, cfg: &cfg, cs: colorsOf(theme)}
	body.SetVisible(true)
	body.SetEnabled(true)

	label := cfg.label
	if label == "" {
		label = cfg.title
	}

	popts := []PressableOption{
		PressableOnClick(cfg.onClick),
		PressableSelected(cfg.selected),
		PressableDisabled(cfg.disabled),
		PressableRole(cfg.role),
		PressableLabel(label),
		PressableRadius(cfg.radius),
	}
	if cfg.motion != nil {
		popts = append(popts, PressableMotion(cfg.motion, cfg.motionKey))
	}
	if cfg.focusKey != "" {
		popts = append(popts, PressableFocusKey(cfg.focusKey))
	}
	if cfg.indicator {
		popts = append(popts, PressableIndicator())
	}
	row := Pressable(theme, body, popts...)
	body.owner = row
	return row
}

// listRowBody draws the row content (leading, title, subtitle, trailing) and
// truncates the title and subtitle with an ellipsis to fit the available width.
// It is the child of the ListRow's [Pressable], which supplies the interaction
// fill and focus ring.
type listRowBody struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   *listRowConfig
	cs    tasteful.ColorScheme
	owner *PressableWidget // the row's Pressable; its hover reveals the trailing widget

	titleText    *primitives.TextWidget
	subtitleText *primitives.TextWidget
	titleSize    geometry.Size
	subtitleSize geometry.Size
	leadingR     geometry.Rect
	trailingR    geometry.Rect
	titleR       geometry.Rect
	subtitleR    geometry.Rect
}

// Layout measures the leading and trailing widgets, truncates the title and
// subtitle to the available text width, and sizes the row.
func (b *listRowBody) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	titleFont := b.theme.FontSize(tasteful.SizeBody)
	if b.cfg.titleSize > 0 {
		titleFont = b.theme.FontSize(b.cfg.titleSize)
	}
	subFont := b.theme.FontSize(tasteful.SizeHint)

	maxW := c.MaxWidth
	if maxW < 0 {
		maxW = 0
	}
	bounded := maxW < geometry.Infinity

	contentW := maxW - 2*b.cfg.padX
	if !bounded {
		contentW = math.MaxFloat32
	}
	if contentW < 0 {
		contentW = 0
	}

	leadingW, leadingH := measureRowChild(b.cfg.leading, ctx, contentW)
	trailingW, trailingH := measureRowChild(b.cfg.trailing, ctx, contentW)

	// The text column takes what the leading/trailing widgets leave.
	textW := contentW - leadingW - trailingW - 2*b.cfg.sideGap
	if textW < 0 {
		textW = 0
	}

	titleStr := truncateRowText(b.cfg.title, titleFont, textW)
	b.titleText = primitives.Text(titleStr).FontSize(titleFont).
		Color(b.titleColor()).Align(primitives.TextAlignStart)
	if b.cfg.selected && b.cfg.indicator {
		b.titleText = b.titleText.Bold()
	}
	b.titleSize = widget.LayoutChild(b.titleText, ctx, geometry.Loose(geometry.Sz(textW, geometry.Infinity)))

	b.subtitleText = nil
	b.subtitleSize = geometry.Size{}
	if b.cfg.subtitle != "" {
		subStr := truncateRowText(b.cfg.subtitle, subFont, textW)
		b.subtitleText = primitives.Text(subStr).FontSize(subFont).Color(b.cs.TextSecondary).Align(primitives.TextAlignStart)
		b.subtitleSize = widget.LayoutChild(b.subtitleText, ctx, geometry.Loose(geometry.Sz(textW, geometry.Infinity)))
	}

	textH := b.titleSize.Height
	if b.subtitleText != nil {
		textH = b.titleSize.Height + b.cfg.lineGap + b.subtitleSize.Height
	}

	contentH := b.titleSize.Height
	if h := leadingH; h > contentH {
		contentH = h
	}
	if h := trailingH; h > contentH {
		contentH = h
	}
	if textH > contentH {
		contentH = textH
	}

	naturalW := leadingW + b.cfg.sideGap + maxRow(b.titleSize.Width, b.subtitleSize.Width) + b.cfg.sideGap + trailingW
	totalW := naturalW
	if bounded {
		if totalW < maxW {
			totalW = maxW
		}
	}

	size := c.Constrain(geometry.Sz(totalW, contentH+2*b.cfg.padY))
	innerH := size.Height - 2*b.cfg.padY

	// Leading.
	x := b.cfg.padX
	b.leadingR = geometry.NewRect(x, (innerH-leadingH)/2, leadingW, leadingH)
	x += leadingW + b.cfg.sideGap

	// Text column, vertically centred.
	ty := (innerH - textH) / 2
	b.titleR = geometry.NewRect(x, ty, b.titleSize.Width, b.titleSize.Height)
	b.titleText.SetBounds(b.titleR)
	if b.subtitleText != nil {
		b.subtitleR = geometry.NewRect(x, ty+b.titleSize.Height+b.cfg.lineGap, b.subtitleSize.Width, b.subtitleSize.Height)
		b.subtitleText.SetBounds(b.subtitleR)
	}

	// Trailing, right-aligned.
	tx := size.Width - b.cfg.padX - trailingW
	b.trailingR = geometry.NewRect(tx, (innerH-trailingH)/2, trailingW, trailingH)

	if setter, ok := b.cfg.leading.(interface{ SetBounds(geometry.Rect) }); ok {
		setter.SetBounds(b.leadingR)
	}
	if setter, ok := b.cfg.trailing.(interface{ SetBounds(geometry.Rect) }); ok {
		setter.SetBounds(b.trailingR)
	}
	return size
}

// Event passes pointer events to the leading or trailing widget under the
// pointer, so an action button in the row (a "…" menu) receives its own
// click instead of activating the row. Everything else is left to the owning
// [Pressable], which handles activation.
func (b *listRowBody) Event(ctx widget.Context, e event.Event) bool {
	me, ok := e.(*event.MouseEvent)
	if !ok {
		return false
	}
	local := *me
	local.Position = me.Position.Sub(b.Bounds().Min)
	if b.cfg.trailing != nil && b.trailingShown() && b.trailingR.Contains(local.Position) {
		return b.cfg.trailing.Event(ctx, &local)
	}
	if b.cfg.leading != nil && b.leadingR.Contains(local.Position) {
		return b.cfg.leading.Event(ctx, &local)
	}
	return false
}

// trailingShown reports whether the trailing widget is drawn and clickable.
func (b *listRowBody) trailingShown() bool {
	if !b.cfg.trailingOnHover || b.owner == nil {
		return true
	}
	return b.owner.hover || b.owner.pressed || b.owner.IsFocused()
}

// Draw paints the row content at the rects measured by the last [Layout].
func (b *listRowBody) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !b.IsVisible() {
		return
	}
	if b.cfg.leading != nil {
		widget.DrawChild(b.cfg.leading, ctx, canvas)
	}
	if b.titleText != nil {
		b.titleText.Draw(ctx, canvas)
	}
	if b.subtitleText != nil {
		b.subtitleText.Draw(ctx, canvas)
	}
	if b.cfg.trailing != nil && b.trailingShown() {
		widget.DrawChild(b.cfg.trailing, ctx, canvas)
	}
}

// titleColor returns the title colour, switching to the selected-row text when
// the row is selected so it reads on the selected fill.
func (b *listRowBody) titleColor() widget.Color {
	switch {
	case b.cfg.selected && b.cfg.indicator:
		return b.cs.Accent
	case b.cfg.selected:
		return b.cs.RowSelectedText
	case b.cfg.muted:
		return b.cs.TextSecondary
	}
	return b.cs.Text
}

// measureRowChild lays out a widget at its natural size within the given width.
func measureRowChild(w widget.Widget, ctx widget.Context, maxW float32) (float32, float32) {
	if w == nil {
		return 0, 0
	}
	size := widget.LayoutChild(w, ctx, geometry.Loose(geometry.Sz(maxW, geometry.Infinity)))
	return size.Width, size.Height
}

// truncateRowText shortens s so a single line fits within width, appending an
// ellipsis when cut. It measures with the same character-width heuristic the
// primitives text widget uses, so the truncated line agrees with layout.
//
// The primitives text widget lays out a single line only while the rune count
// is at most charsPerLine = floor(width/charW); one rune past that it wraps to
// a second line and the row silently grows. The returned title (including the
// ellipsis) is therefore kept to at most charsPerLine runes, so a long label
// stays one line and fills the full text column right up to the trailing
// action's left edge (minus the row's side gap).
func truncateRowText(s string, fontSize, width float32) string {
	if s == "" || width <= rowTextEps || width >= math.MaxFloat32 {
		return s
	}
	if rowTextWidth(s, fontSize) <= width {
		return s
	}
	charW := fontSize * 0.6
	if charW <= 0 {
		return s
	}
	charsPerLine := int(width / charW)
	avail := width - rowTextWidth(rowEllipsis, fontSize)
	maxChars := int(avail / charW)
	if maxChars > charsPerLine-1 {
		maxChars = charsPerLine - 1
	}
	r := []rune(s)
	if maxChars > len(r) {
		maxChars = len(r)
	}
	if maxChars <= 0 {
		return rowEllipsis
	}
	return string(r[:maxChars]) + rowEllipsis
}

// rowTextWidth estimates a string's rendered width using the primitives 0.6
// character-width ratio.
func rowTextWidth(s string, fontSize float32) float32 {
	if fontSize <= 0 {
		return 0
	}
	return float32(len([]rune(s))) * fontSize * 0.6
}

// rowEllipsis is the ellipsis character used when a line is truncated.
const rowEllipsis = "…"

// rowTextEps is the tolerance under which a width is treated as no space.
const rowTextEps float32 = 0.5

// maxRow returns the larger of two widths.
func maxRow(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
