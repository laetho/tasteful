package component

import (
	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// MenuItem is one entry in a [PopupMenu]. It is a value: build a slice of
// items (see [ActionItem], [CheckItem], [IconItem], [HeaderItem],
// [SeparatorItem]) and pass it to [PopupMenu]. Set [MenuItem.Shortcut] and
// [MenuItem.Disabled] on the returned value for the trailing shortcut and the
// disabled state.
type MenuItem struct {
	// Label is the item text (a section heading for a header).
	Label string
	// Secondary is an optional second line. Detailed rows keep their leading
	// icon when checked and draw the check at the trailing edge.
	Secondary string
	// Warning emphasizes a consequential choice without implying deletion.
	Warning bool
	// Shortcut is optional trailing shortcut text (e.g. "Ctrl+N"), drawn
	// right-aligned in the row.
	Shortcut string
	// Icon is an optional leading vector icon drawn before the label. A zero
	// [icon.IconData] draws nothing.
	Icon icon.IconData
	// Checked shows a leading accent check instead of an icon (used for the
	// active item) and reports the menuitemcheckbox a11y role.
	Checked bool
	// Disabled dims the item and makes it non-interactive.
	Disabled bool
	// Header marks a section heading. A header with OnSelect can open settings.
	Header bool
	// Separator marks a horizontal divider row.
	Separator bool
	// OnSelect is invoked when the action item is activated by click, Enter or Space.
	OnSelect func()
}

// ActionItem returns an interactive action item.
func ActionItem(label string, onSelect func()) MenuItem {
	return MenuItem{Label: label, OnSelect: onSelect}
}

// CheckItem returns an action item with a leading check (the active item).
func CheckItem(label string, checked bool, onSelect func()) MenuItem {
	return MenuItem{Label: label, Checked: checked, OnSelect: onSelect}
}

// IconItem returns an action item with a leading vector icon.
func IconItem(label string, iconData icon.IconData, onSelect func()) MenuItem {
	return MenuItem{Label: label, Icon: iconData, OnSelect: onSelect}
}

// HeaderItem returns a non-interactive section heading.
func HeaderItem(label string) MenuItem {
	return MenuItem{Label: label, Header: true}
}

// SeparatorItem returns a horizontal divider row.
func SeparatorItem() MenuItem {
	return MenuItem{Separator: true}
}

// PopupPlacement selects where a [PopupMenu] opens relative to its anchor.
type PopupPlacement int

// Popup placement constants.
const (
	// PopupPlacementBelow opens the menu under the anchor (the default).
	PopupPlacementBelow PopupPlacement = iota
	// PopupPlacementAbove opens the menu over the anchor.
	PopupPlacementAbove
	// PopupPlacementLeft opens the menu to the left of the anchor.
	PopupPlacementLeft
	// PopupPlacementRight opens the menu to the right of the anchor.
	PopupPlacementRight
)

// popupMenuConfig holds the resolved options for a [PopupMenu].
type popupMenuConfig struct {
	width      float32
	rowH       float32
	maxHeight  float32
	maxVisible int
	placement  PopupPlacement
	gap        float32
	onClose    func()
	a11yLabel  string
	highlight  int
}

// PopupMenuOption configures a [PopupMenu].
type PopupMenuOption func(*popupMenuConfig)

// PopupMenuWidth sets the menu width in logical pixels (default 220).
func PopupMenuWidth(v float32) PopupMenuOption {
	return func(c *popupMenuConfig) {
		if v > 0 {
			c.width = v
		}
	}
}

// PopupMenuRowHeight sets the action row height in logical pixels (default 36).
func PopupMenuRowHeight(v float32) PopupMenuOption {
	return func(c *popupMenuConfig) {
		if v > 0 {
			c.rowH = v
		}
	}
}

// PopupMenuMaxHeight caps the menu height in logical pixels. When the content
// is taller the menu scrolls (default derives from [PopupMenuMaxVisible]).
func PopupMenuMaxHeight(v float32) PopupMenuOption {
	return func(c *popupMenuConfig) {
		if v > 0 {
			c.maxHeight = v
		}
	}
}

// PopupMenuMaxVisible sets the default number of rows shown before the menu
// scrolls (default 10). Used to derive [PopupMenuMaxHeight] when it is unset.
func PopupMenuMaxVisible(n int) PopupMenuOption {
	return func(c *popupMenuConfig) {
		if n > 0 {
			c.maxVisible = n
		}
	}
}

// PopupMenuPlacementOpt sets where the menu opens (default [PopupPlacementBelow]).
func PopupMenuPlacementOpt(p PopupPlacement) PopupMenuOption {
	return func(c *popupMenuConfig) { c.placement = p }
}

// PopupMenuGap sets the distance between the anchor and the menu (default 2).
func PopupMenuGap(v float32) PopupMenuOption {
	return func(c *popupMenuConfig) {
		if v >= 0 {
			c.gap = v
		}
	}
}

// PopupMenuOnClose sets a callback invoked when the menu closes for any reason
// (an item activation, Escape, or a click outside).
func PopupMenuOnClose(fn func()) PopupMenuOption {
	return func(c *popupMenuConfig) { c.onClose = fn }
}

// PopupMenuLabel sets the accessibility label for the menu.
func PopupMenuLabel(s string) PopupMenuOption {
	return func(c *popupMenuConfig) { c.a11yLabel = s }
}

// PopupMenuHighlight selects the row highlighted when the menu is drawn. It is
// mainly for static/offscreen renders where no pointer sets the highlight; the
// [PopupMenuWidget.Open] method highlights the first enabled action itself.
func PopupMenuHighlight(i int) PopupMenuOption {
	return func(c *popupMenuConfig) { c.highlight = i }
}

// PopupMenu is a Tasteful-owned popup menu.
//
// Unlike [tasteful.Dropdown] — which wraps the gogpu/ui core dropdown whose
// menuWidget discards MouseLeave (a hover highlight stays after the pointer
// leaves) and highlights disabled items — this menu is drawn by Tasteful:
// action items may carry a leading icon or check and a trailing shortcut, section
// headers are true non-interactive labels, separators divide groups, hover only
// highlights enabled action items and clears on MouseLeave, disabled items are
// never highlighted, and keyboard navigation (Up/Down with wrap, Home/End,
// Enter/Space, Escape) selects and dismisses.
//
// The menu is an overlay. [PopupMenuWidget.Open] positions it below an anchor
// (flipping or clamping to stay in the window) and pushes it via the context's
// OverlayManager; it closes on select, Escape, or a click outside. Because it
// lives on the overlay stack rather than in the anchor's subtree, its open and
// highlight state is owned by the overlay: an app that rebuilds its widget tree
// every frame does not reset the open menu or its highlighted row.
//
// theme may be nil to use the default (light) Tasteful palette.
func PopupMenu(theme *tasteful.Theme, items []MenuItem, opts ...PopupMenuOption) *PopupMenuWidget {
	cfg := popupMenuConfig{
		width:      popupMenuDefaultWidth,
		rowH:       popupMenuDefaultRowH,
		maxVisible: popupMenuDefaultMaxVisible,
		placement:  PopupPlacementBelow,
		gap:        popupMenuDefaultGap,
		highlight:  -1,
	}
	for _, o := range opts {
		o(&cfg)
	}
	m := &PopupMenuWidget{
		theme: theme,
		items: items,
		cfg:   cfg,
		cs:    colorsOf(theme),
		rows:  make([]popupMenuRow, len(items)),
	}
	for i, it := range items {
		m.rows[i] = popupMenuRow{item: it, height: m.rowHeightFor(it)}
		if !it.Header || it.OnSelect != nil {
			// A zero-size carrier exposes the item's menu role to assistive
			// technology. It is a child so the a11y tree walkers find it, but
			// the menu paints the rows itself and never lays the carriers out.
			m.AddChild(&popupMenuItemAccessible{item: it})
		}
	}
	m.scroll = 0
	m.highlight = -1
	if cfg.highlight >= 0 {
		m.setHighlight(cfg.highlight)
	}
	m.SetVisible(true)
	m.SetEnabled(true)
	return m
}

// popupMenuRow is one positioned row in a [PopupMenu].
type popupMenuRow struct {
	item   MenuItem
	height float32
}

// PopupMenuWidget is a Tasteful-owned popup menu (see [PopupMenu]).
type PopupMenuWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	items []MenuItem
	rows  []popupMenuRow
	cfg   popupMenuConfig
	cs    tasteful.ColorScheme

	// open and highlight are owned by the overlay (not a rebuilt anchor), so a
	// tree rebuild while the menu is open neither closes it nor resets the
	// highlighted row.
	open      bool
	highlight int // index of the highlighted enabled action (-1 none)
	scroll    int // index of the first visible row

	anchor    widget.Widget
	dismissFn func() // removes the overlay (set by Open)
}

// Compile-time interface checks.
var (
	_ widget.Widget    = (*PopupMenuWidget)(nil)
	_ widget.Focusable = (*PopupMenuWidget)(nil)
	_ a11y.Accessible  = (*PopupMenuWidget)(nil)
	_ a11y.Accessible  = (*popupMenuItemAccessible)(nil)
)

// Items returns the menu items.
func (m *PopupMenuWidget) Items() []MenuItem { return m.items }

// IsOpen reports whether the menu is currently shown.
func (m *PopupMenuWidget) IsOpen() bool { return m.open }

// Highlighted returns the index of the highlighted enabled action, or -1.
func (m *PopupMenuWidget) Highlighted() int { return m.highlight }

// ScrollOffset returns the index of the first visible row.
func (m *PopupMenuWidget) ScrollOffset() int { return m.scroll }

// IsFocusable implements [widget.Focusable]; the menu holds focus while open
// so arrow keys move the highlight.
func (m *PopupMenuWidget) IsFocusable() bool { return m.open }

// Open pushes the menu as an overlay anchored to the given widget and moves
// focus into it. The anchor should report window-space bounds (a widget built
// on [widget.WidgetBase] implements ScreenBounds). It returns true when the
// menu was opened.
func (m *PopupMenuWidget) Open(ctx widget.Context, anchor widget.Widget) bool {
	if anchor == nil || ctx == nil {
		return false
	}
	return m.openAt(ctx, anchor, anchorScreenBounds(anchor))
}

// OpenAt pushes the menu as an overlay at the given window-space anchor rect
// and moves focus into it. It returns true when the menu was opened.
func (m *PopupMenuWidget) OpenAt(ctx widget.Context, anchorRect geometry.Rect) bool {
	if ctx == nil {
		return false
	}
	return m.openAt(ctx, anchorForRect(anchorRect), anchorRect)
}

// openAt is the shared open path: it records the focus anchor, positions the
// menu and pushes it via the context's OverlayManager.
func (m *PopupMenuWidget) openAt(ctx widget.Context, anchor widget.Widget, anchorRect geometry.Rect) bool {
	if m.open || ctx == nil {
		return false
	}
	om := ctx.OverlayManager()
	if om == nil {
		return false
	}
	m.open = true
	m.anchor = anchor
	m.scroll = 0
	// Re-evaluate the highlight so a row that was already highlighted at
	// construction (via PopupMenuHighlight) still scrolls into view after the
	// scroll offset is reset above (setHighlight no-ops when unchanged). Honour
	// a requested highlight when it is a selectable row; otherwise fall back to
	// the first action.
	m.highlight = -1
	if m.cfg.highlight >= 0 && m.isSelectable(m.cfg.highlight) {
		m.setHighlight(m.cfg.highlight)
	} else {
		m.setHighlight(m.firstSelectable())
	}

	size := m.naturalSize()
	pos := m.positionFor(anchorRect, size, ctx.WindowSize())
	m.SetBounds(geometry.FromPointSize(pos, size))
	m.SetVisible(true)
	m.SetEnabled(true)

	m.dismissFn = func() { om.RemoveOverlay(m) }
	om.PushOverlay(m, func() { m.close(ctx) })

	ctx.RequestFocus(m)
	m.SetNeedsRedraw(true)
	return true
}

// Close closes the menu, fires [PopupMenuOnClose] and returns focus to the
// anchor when one was recorded.
func (m *PopupMenuWidget) Close(ctx widget.Context) { m.close(ctx) }

// close is the single close path: it removes the overlay, fires the close
// callback and returns focus to the anchor.
func (m *PopupMenuWidget) close(ctx widget.Context) {
	if !m.open {
		return
	}
	m.open = false
	if m.dismissFn != nil {
		m.dismissFn()
	}
	if m.cfg.onClose != nil {
		m.cfg.onClose()
	}
	if m.anchor != nil {
		ctx.RequestFocus(m.anchor)
	} else {
		ctx.ReleaseFocus(m)
	}
	m.SetNeedsRedraw(true)
}

// Layout reports the menu's natural (possibly height-capped) size. When shown
// as an overlay the Container lays the content out with loose constraints
// without repositioning it, so the bounds set by [PopupMenuWidget.Open] are
// preserved.
func (m *PopupMenuWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	return c.Constrain(m.naturalSize())
}

// Draw paints the menu surface and its visible rows.
func (m *PopupMenuWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if canvas == nil || m.Bounds().IsEmpty() {
		return
	}
	b := m.Bounds()
	cs := m.cs
	radius := cardRadius(m.theme)
	for _, item := range m.items {
		if item.Secondary != "" {
			radius = max(radius, m.theme.FontSize(21))
			break
		}
	}

	// Elevation shadow (popover/menu overlay offset), then the surface.
	shadowBounds := geometry.Rect{
		Min: geometry.Pt(b.Min.X+tasteful.ElevationOverlay.OffsetX, b.Min.Y+tasteful.ElevationOverlay.OffsetY),
		Max: geometry.Pt(b.Max.X+tasteful.ElevationOverlay.OffsetX, b.Max.Y+tasteful.ElevationOverlay.OffsetY),
	}
	canvas.DrawRoundRect(shadowBounds, cs.Text.WithAlpha(tasteful.OpacityDivider), radius)
	canvas.DrawRoundRect(b, cs.Surface, radius)
	canvas.StrokeRoundRect(b, cs.Divider, radius, popupMenuBorderWidth)

	canvas.PushClip(b)
	defer canvas.PopClip()

	start, end := m.visibleRange()
	tops := m.tops()
	base := tops[m.scroll]
	gutter := m.leadingGutterWidth()
	hoverRadius := m.theme.Radii().S
	hasShortcut := m.hasShortcut()

	for i := start; i <= end && i < len(m.rows); i++ {
		row := m.rows[i]
		it := row.item
		top := b.Min.Y + tops[i] - base
		rect := geometry.Rect{
			Min: geometry.Pt(b.Min.X, top),
			Max: geometry.Pt(b.Max.X, top+row.height),
		}

		if it.Separator {
			y := rect.Min.Y + rect.Height()/2
			canvas.DrawLine(geometry.Pt(rect.Min.X+popupMenuPadH, y), geometry.Pt(rect.Max.X-popupMenuPadH, y), cs.Divider, popupMenuBorderWidth)
			continue
		}

		if i == m.highlight && m.isSelectable(i) && !(it.Checked && it.Secondary != "") {
			hi := geometry.Rect{
				Min: geometry.Pt(rect.Min.X+popupMenuHoverInset, rect.Min.Y+popupMenuHoverInset),
				Max: geometry.Pt(rect.Max.X-popupMenuHoverInset, rect.Max.Y-popupMenuHoverInset),
			}
			canvas.DrawRoundRect(hi, cs.Accent.WithAlpha(tasteful.OpacityHover), hoverRadius)
		}

		textColor := cs.Text
		fontSize := m.theme.FontSize(popupMenuFontSize)
		if it.Header {
			textColor = cs.TextSecondary
			fontSize = m.theme.FontSize(popupMenuHeaderFont)
		} else if it.Disabled {
			textColor = cs.Text.WithAlpha(tasteful.OpacityDisabledFg)
		}

		leadX := rect.Min.X + popupMenuPadH
		labelX := rect.Min.X + popupMenuPadH + gutter
		if it.Header && it.OnSelect != nil {
			area := geometry.NewRect(leadX+8, rect.Min.Y, rect.Width()-2*(popupMenuPadH+8), rect.Height())
			canvas.DrawText(it.Label, area, m.theme.FontSize(tasteful.SizeBody), textColor, false, widget.TextAlignLeft)
			canvas.DrawText(it.Shortcut, area, m.theme.FontSize(tasteful.SizeBody), cs.Accent, false, widget.TextAlignRight)
			continue
		}
		if it.Secondary != "" {
			secondary := cs.TextSecondary
			if it.Warning && !it.Disabled {
				textColor = cs.SyncBusy
				secondary = textColor
			}
			mid := rect.Center().Y
			size := m.theme.FontSize(popupMenuIconSize + 6)
			leadX += 8
			if !iconEmpty(it.Icon) {
				tasteful.DrawIcon(canvas, it.Icon, geometry.NewRect(leadX, mid-size/2, size, size), textColor)
				labelX = leadX + size + popupMenuIconGap
			}
			width := rect.Max.X - popupMenuPadH - size - popupMenuIconGap - labelX
			line := m.theme.FontSize(popupMenuFontSize + 8)
			canvas.DrawText(it.Label, geometry.NewRect(labelX, mid-line, width, line), m.theme.FontSize(popupMenuFontSize+1), textColor, false, widget.TextAlignLeft)
			canvas.DrawText(it.Secondary, geometry.NewRect(labelX, mid, width, line), m.theme.FontSize(tasteful.SizeBody), secondary, false, widget.TextAlignLeft)
			if it.Checked {
				x := rect.Max.X - popupMenuPadH - size - 6
				joint := geometry.Pt(x+size*.38, mid+size*.22)
				canvas.DrawLine(geometry.Pt(x+size*.14, mid), joint, textColor, 2)
				canvas.DrawLine(joint, geometry.Pt(x+size*.86, mid-size*.27), textColor, 2)
			}
			continue
		}

		if !it.Header {
			if it.Checked {
				cr := geometry.Rect{
					Min: geometry.Pt(leadX, rect.Min.Y+(rect.Height()-popupMenuCheckSize)/2),
					Max: geometry.Pt(leadX+popupMenuCheckSize, rect.Min.Y+(rect.Height()+popupMenuCheckSize)/2),
				}
				icon.Draw(canvas, icon.Check, cr, cs.Accent)
			} else if !iconEmpty(it.Icon) {
				ir := geometry.Rect{
					Min: geometry.Pt(leadX, rect.Min.Y+(rect.Height()-popupMenuIconSize)/2),
					Max: geometry.Pt(leadX+popupMenuIconSize, rect.Min.Y+(rect.Height()+popupMenuIconSize)/2),
				}
				tasteful.DrawIcon(canvas, it.Icon, ir, textColor)
			}
		}

		// Right-aligned shortcut area is reserved only when an item has one.
		labelMax := rect.Max.X - popupMenuPadH
		if hasShortcut && !it.Header {
			labelMax -= popupMenuShortcutArea
		}
		labelBounds := geometry.Rect{
			Min: geometry.Pt(labelX, rect.Min.Y),
			Max: geometry.Pt(labelMax, rect.Max.Y),
		}
		canvas.DrawText(it.Label, labelBounds, fontSize, textColor, false, widget.TextAlignLeft)

		if !it.Header && it.Shortcut != "" {
			sc := cs.TextSecondary
			if it.Disabled {
				sc = cs.Text.WithAlpha(tasteful.OpacityDisabledFg)
			}
			sb := geometry.Rect{
				Min: geometry.Pt(labelMax, rect.Min.Y),
				Max: geometry.Pt(rect.Max.X-popupMenuPadH, rect.Max.Y),
			}
			canvas.DrawText(it.Shortcut, sb, m.theme.FontSize(popupMenuShortcutFont), sc, false, widget.TextAlignRight)
		}
	}
}

// Event dispatches pointer, wheel and keyboard input. The menu is an overlay
// that consumes keys while open so focus stays within it; a click outside falls
// through for the overlay Container to dismiss.
func (m *PopupMenuWidget) Event(ctx widget.Context, e event.Event) bool {
	if !m.open || !m.IsVisible() || !m.IsEnabled() {
		return false
	}
	switch ev := e.(type) {
	case *event.MouseEvent:
		return m.handleMouse(ctx, ev)
	case *event.WheelEvent:
		return m.handleWheel(ev)
	case *event.KeyEvent:
		return m.handleKey(ctx, ev)
	}
	return false
}

// handleMouse tracks hover (clearing on leave) and activates items on press.
func (m *PopupMenuWidget) handleMouse(ctx widget.Context, e *event.MouseEvent) bool {
	switch e.MouseType {
	case event.MouseLeave:
		m.setHighlight(-1)
		return true
	case event.MouseMove:
		if !m.Bounds().Contains(e.Position) {
			// Out-of-bounds move: clear the highlight and let the event fall
			// through so the window's updateHover can send a MouseLeave.
			m.setHighlight(-1)
			return false
		}
		m.setHighlight(m.rowAt(e.Position))
		return true
	case event.MousePress:
		if e.Button != event.ButtonLeft {
			return false
		}
		i := m.rowAt(e.Position)
		if i < 0 {
			// Outside the menu: fall through for the Container to dismiss.
			return false
		}
		if m.isSelectable(i) {
			m.activate(i, ctx)
			return true
		}
		// A header, separator or disabled item: consume so the menu does not dismiss.
		return true
	default:
		return true
	}
}

// handleWheel scrolls the menu when it overflows.
func (m *PopupMenuWidget) handleWheel(e *event.WheelEvent) bool {
	if !m.Bounds().Contains(e.Position) {
		return false
	}
	if e.Delta.Y > 0 && m.scroll > 0 {
		m.scroll--
		m.SetNeedsRedraw(true)
	} else if e.Delta.Y < 0 && m.scroll < m.maxScroll() {
		m.scroll++
		m.SetNeedsRedraw(true)
	}
	return true
}

// handleKey implements the menu keyboard map: Up/Down skip headers, separators
// and disabled items (wrapping), Home/End jump to the first/last enabled
// action, Enter/Space activates the highlighted item and closes, and Escape
// closes and returns focus to the anchor. Unrecognized keys are consumed so
// focus stays in the menu.
func (m *PopupMenuWidget) handleKey(ctx widget.Context, e *event.KeyEvent) bool {
	if e.KeyType != event.KeyPress && e.KeyType != event.KeyRepeat {
		return true
	}
	switch e.Key {
	case event.KeyUp:
		m.move(-1)
		return true
	case event.KeyDown:
		m.move(1)
		return true
	case event.KeyHome:
		m.goHome()
		return true
	case event.KeyEnd:
		m.goEnd()
		return true
	case event.KeyEnter, event.KeySpace:
		if m.highlight >= 0 {
			m.activate(m.highlight, ctx)
		}
		return true
	case event.KeyEscape:
		m.close(ctx)
		return true
	default:
		// Keep focus in the menu; do not traverse to the tree via Tab.
		return true
	}
}

// activate fires the item's OnSelect and closes the menu.
func (m *PopupMenuWidget) activate(i int, ctx widget.Context) {
	if !m.isSelectable(i) {
		return
	}
	// A callback may push another overlay (e.g. a confirmation). Closing
	// underneath it would remove that overlay as well.
	fn := m.items[i].OnSelect
	m.close(ctx)
	if fn != nil {
		fn()
	}
}

// move moves the highlight by dir (1 = down, -1 = up), wrapping.
func (m *PopupMenuWidget) move(dir int) bool {
	next := m.nextSelectable(m.highlight, dir)
	if next < 0 {
		return false
	}
	m.setHighlight(next)
	return true
}

// goHome highlights the first enabled action.
func (m *PopupMenuWidget) goHome() bool {
	i := m.firstSelectable()
	if i < 0 {
		return false
	}
	m.setHighlight(i)
	return true
}

// goEnd highlights the last enabled action.
func (m *PopupMenuWidget) goEnd() bool {
	i := m.lastSelectable()
	if i < 0 {
		return false
	}
	m.setHighlight(i)
	return true
}

// rowHeightFor returns the height of the row for item it.
func (m *PopupMenuWidget) rowHeightFor(it MenuItem) float32 {
	if it.Separator {
		return popupMenuDefaultSepH
	}
	if it.Header {
		if it.OnSelect != nil {
			return m.theme.FontSize(54)
		}
		return popupMenuDefaultHeaderH
	}
	if it.Secondary != "" {
		return max(m.cfg.rowH, m.theme.FontSize(68))
	}
	return m.cfg.rowH
}

// isSelectable reports whether item i is an enabled action (only selectable
// items can be hover-highlighted, keyboard-navigated or activated).
func (m *PopupMenuWidget) isSelectable(i int) bool {
	if i < 0 || i >= len(m.items) {
		return false
	}
	it := m.items[i]
	return (!it.Header || it.OnSelect != nil) && !it.Separator && !it.Disabled
}

// firstSelectable returns the index of the first enabled action, or -1.
func (m *PopupMenuWidget) firstSelectable() int {
	for i := 0; i < len(m.items); i++ {
		if m.isSelectable(i) {
			return i
		}
	}
	return -1
}

// lastSelectable returns the index of the last enabled action, or -1.
func (m *PopupMenuWidget) lastSelectable() int {
	for i := len(m.items) - 1; i >= 0; i-- {
		if m.isSelectable(i) {
			return i
		}
	}
	return -1
}

// nextSelectable returns the next enabled action from from in direction dir
// (1 = down, -1 = up), wrapping. A from < 0 starts at the first (down) or last
// (up) enabled action. It returns -1 when there is none.
func (m *PopupMenuWidget) nextSelectable(from, dir int) int {
	n := len(m.items)
	if n == 0 {
		return -1
	}
	i := from
	for k := 0; k < n; k++ {
		i += dir
		if i < 0 {
			i = n - 1
		} else if i >= n {
			i = 0
		}
		if m.isSelectable(i) {
			return i
		}
		if i == from {
			return -1
		}
	}
	return -1
}

// setHighlight sets the highlighted row. A header, separator or disabled item
// never becomes the highlight (it clears to -1), and the scroll is adjusted so
// the highlight is visible.
func (m *PopupMenuWidget) setHighlight(i int) {
	if i >= 0 && !m.isSelectable(i) {
		i = -1
	}
	if m.highlight == i {
		return
	}
	m.highlight = i
	m.ensureVisible(i)
	m.SetNeedsRedraw(true)
}

// ensureVisible scrolls so the highlighted row is on screen.
func (m *PopupMenuWidget) ensureVisible(i int) {
	if i < 0 {
		return
	}
	start, end := m.visibleRange()
	if i < start {
		m.scroll = i
	} else if i > end {
		m.scroll = m.maxScroll()
	} else {
		return
	}
	m.clampScroll()
}

// rowAt maps a window-space position to a row index, or -1.
func (m *PopupMenuWidget) rowAt(p geometry.Point) int {
	if !m.Bounds().Contains(p) {
		return -1
	}
	tops := m.tops()
	base := tops[m.scroll]
	y := p.Y - m.Bounds().Min.Y
	for i := m.scroll; i < len(m.rows); i++ {
		top := tops[i] - base
		bot := tops[i+1] - base
		if y >= top && y < bot {
			return i
		}
	}
	return -1
}

// visibleRange returns the index range of the rows currently on screen,
// starting from the scroll offset.
func (m *PopupMenuWidget) visibleRange() (start, end int) {
	n := len(m.rows)
	start = m.scroll
	if start < 0 {
		start = 0
	}
	if start >= n {
		start = max(n-1, 0)
	}
	tops := m.tops()
	base := tops[start]
	vh := m.naturalSize().Height
	end = start
	for i := start; i < n; i++ {
		if tops[i+1]-base > vh {
			break
		}
		end = i
	}
	if end < start {
		end = start
	}
	return
}

// maxScroll returns the largest row index that can be the first visible row.
func (m *PopupMenuWidget) maxScroll() int {
	n := len(m.rows)
	if n == 0 {
		return 0
	}
	tops := m.tops()
	vh := m.naturalSize().Height
	ms := 0
	for i := 0; i < n; i++ {
		if tops[i] <= tops[n]-vh {
			ms = i
		} else {
			break
		}
	}
	return ms
}

// clampScroll keeps the scroll within the valid range.
func (m *PopupMenuWidget) clampScroll() {
	if m.scroll < 0 {
		m.scroll = 0
	}
	if ms := m.maxScroll(); m.scroll > ms {
		m.scroll = ms
	}
}

// tops returns the cumulative top offset of each row in the menu's content
// space (including the top padding), plus the content bottom as the last entry.
func (m *PopupMenuWidget) tops() []float32 {
	tops := make([]float32, len(m.rows)+1)
	y := popupMenuPadV
	for i, r := range m.rows {
		tops[i] = y
		y += r.height
	}
	tops[len(m.rows)] = y
	return tops
}

// contentHeight returns the natural (uncapped) menu height.
func (m *PopupMenuWidget) contentHeight() float32 {
	h := popupMenuPadV * 2
	for _, r := range m.rows {
		h += r.height
	}
	return h
}

// naturalSize returns the menu's preferred footprint: the width capped at the
// max height.
func (m *PopupMenuWidget) naturalSize() geometry.Size {
	h := m.contentHeight()
	if mh := m.maxHeight(); h > mh {
		h = mh
	}
	return geometry.Sz(m.width(), h)
}

// maxHeight returns the height cap, derived from maxVisible when not set.
func (m *PopupMenuWidget) maxHeight() float32 {
	if m.cfg.maxHeight > 0 {
		return m.cfg.maxHeight
	}
	n := m.cfg.maxVisible
	if n <= 0 {
		n = popupMenuDefaultMaxVisible
	}
	return float32(n)*m.cfg.rowH + popupMenuPadV*2
}

// width returns the menu width, defaulting to the tasteful default.
func (m *PopupMenuWidget) width() float32 {
	if m.cfg.width > 0 {
		return m.cfg.width
	}
	return popupMenuDefaultWidth
}

// hasLeading reports whether any action item draws an icon or a check, which
// then indent all labels.
func (m *PopupMenuWidget) hasLeading() bool {
	for _, it := range m.items {
		if !it.Header && !it.Separator && (it.Checked || !iconEmpty(it.Icon)) {
			return true
		}
	}
	return false
}

// hasShortcut reports whether any action item shows a shortcut, which then
// reserves the right-aligned area for all action rows.
func (m *PopupMenuWidget) hasShortcut() bool {
	for _, it := range m.items {
		if !it.Header && !it.Separator && it.Shortcut != "" {
			return true
		}
	}
	return false
}

// leadingGutterWidth returns the indent used for labels when icons/checks are
// shown (0 when none are).
func (m *PopupMenuWidget) leadingGutterWidth() float32 {
	if m.hasLeading() {
		return popupMenuIconSize + popupMenuIconGap
	}
	return 0
}

// positionFor lays the menu out relative to the anchor rect, flipping past an
// out-of-window edge and then clamping within the window.
func (m *PopupMenuWidget) positionFor(anchor geometry.Rect, size geometry.Size, window geometry.Size) geometry.Point {
	gap := m.cfg.gap
	if gap <= 0 {
		gap = popupMenuDefaultGap
	}
	var x, y float32
	switch m.cfg.placement {
	case PopupPlacementAbove:
		x = anchor.Min.X
		y = anchor.Min.Y - size.Height - gap
	case PopupPlacementLeft:
		x = anchor.Min.X - size.Width - gap
		y = anchor.Min.Y
	case PopupPlacementRight:
		x = anchor.Max.X + gap
		y = anchor.Min.Y
	default: // PopupPlacementBelow
		x = anchor.Min.X
		y = anchor.Max.Y + gap
	}
	// Flip when the overlay would leave the window.
	switch m.cfg.placement {
	case PopupPlacementBelow:
		if y+size.Height > window.Height {
			if f := anchor.Min.Y - size.Height - gap; f >= 0 {
				y = f
			}
		}
	case PopupPlacementAbove:
		if y < 0 {
			if f := anchor.Max.Y + gap; f+size.Height <= window.Height {
				y = f
			}
		}
	case PopupPlacementRight:
		if x+size.Width > window.Width {
			if f := anchor.Min.X - size.Width - gap; f >= 0 {
				x = f
			}
		}
	case PopupPlacementLeft:
		if x < 0 {
			if f := anchor.Max.X + gap; f+size.Width <= window.Width {
				x = f
			}
		}
	}
	// Clamp to the window.
	if x+size.Width > window.Width {
		x = window.Width - size.Width
	}
	if x < 0 {
		x = 0
	}
	if y+size.Height > window.Height {
		y = window.Height - size.Height
	}
	if y < 0 {
		y = 0
	}
	return geometry.Pt(x, y)
}

// --- accessibility ---

// AccessibilityRole reports the menu role.
func (m *PopupMenuWidget) AccessibilityRole() a11y.Role { return a11y.RoleMenu }

// AccessibilityLabel returns the menu's accessibility label.
func (m *PopupMenuWidget) AccessibilityLabel() string {
	if m.cfg.a11yLabel != "" {
		return m.cfg.a11yLabel
	}
	return "Menu"
}

// AccessibilityHint describes the menu interaction.
func (m *PopupMenuWidget) AccessibilityHint() string {
	return "Use the arrow keys to move through the menu and Enter to activate"
}

// AccessibilityValue returns the highlighted item's label.
func (m *PopupMenuWidget) AccessibilityValue() string {
	if m.highlight >= 0 && m.highlight < len(m.items) {
		return m.items[m.highlight].Label
	}
	return ""
}

// AccessibilityState reports the menu's dynamic state.
func (m *PopupMenuWidget) AccessibilityState() a11y.State { return a11y.State{} }

// AccessibilityActions lists the supported action.
func (m *PopupMenuWidget) AccessibilityActions() []a11y.Action {
	return []a11y.Action{a11y.ActionShowContextMenu}
}

// popupMenuItemAccessible is a zero-size, no-op carrier that exposes one
// menu item's role, label and disabled/checked state to assistive technology.
// It is not a drawn or laid-out child: the [PopupMenuWidget] paints the rows
// and keeps this off the layout/hit-test path.
type popupMenuItemAccessible struct {
	widget.WidgetBase
	item MenuItem
}

// Layout reports zero size (the carrier contributes no layout).
func (a *popupMenuItemAccessible) Layout(_ widget.Context, _ geometry.Constraints) geometry.Size {
	return geometry.Size{}
}

// Draw is a no-op (the menu paints the rows itself).
func (a *popupMenuItemAccessible) Draw(_ widget.Context, _ widget.Canvas) {}

// Event never handles input.
func (a *popupMenuItemAccessible) Event(_ widget.Context, _ event.Event) bool { return false }

// AccessibilityRole reports the item role: a checked item is a
// menuitemcheckbox, otherwise a menuitem.
func (a *popupMenuItemAccessible) AccessibilityRole() a11y.Role {
	if a.item.Checked {
		return a11y.RoleMenuItemCheckbox
	}
	return a11y.RoleMenuItem
}

// AccessibilityLabel returns the item label.
func (a *popupMenuItemAccessible) AccessibilityLabel() string { return a.item.Label }

func (a *popupMenuItemAccessible) AccessibilityHint() string {
	if a.item.Header {
		return a.item.Shortcut
	}
	return a.item.Secondary
}

// AccessibilityValue returns no value.
func (a *popupMenuItemAccessible) AccessibilityValue() string { return "" }

// AccessibilityState reports the disabled and checked state.
func (a *popupMenuItemAccessible) AccessibilityState() a11y.State {
	s := a11y.State{Disabled: a.item.Disabled}
	if a.item.Checked {
		s.Checked = a11y.CheckedTrue
	}
	return s
}

// AccessibilityActions lists the click action.
func (a *popupMenuItemAccessible) AccessibilityActions() []a11y.Action {
	return []a11y.Action{a11y.ActionClick}
}

// --- helpers ---

// anchorScreenBounds returns the anchor's window-space bounds for positioning.
func anchorScreenBounds(anchor widget.Widget) geometry.Rect {
	if sb, ok := anchor.(interface{ ScreenBounds() geometry.Rect }); ok {
		if r := sb.ScreenBounds(); r.Width() > 0 && r.Height() > 0 {
			return r
		}
	}
	if bg, ok := anchor.(interface{ Bounds() geometry.Rect }); ok {
		return bg.Bounds()
	}
	return geometry.Rect{}
}

// anchorForRect records a lightweight anchor that reports the given rect, so
// focus can be returned to the anchor region after the menu closes.
func anchorForRect(r geometry.Rect) widget.Widget {
	a := &rectAnchor{bounds: r}
	a.SetVisible(true)
	a.SetEnabled(true)
	return a
}

// rectAnchor is a widget that reports a fixed rect and can hold focus, so a
// menu opened at a coordinate (via [PopupMenuWidget.OpenAt]) can still return
// focus to its anchor region after it closes.
type rectAnchor struct {
	widget.WidgetBase
	bounds geometry.Rect
}

// Layout reports the recorded anchor rect size.
func (a *rectAnchor) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	return a.bounds.Size()
}

// Draw is a no-op (the anchor is the menu's origin, not a drawn widget).
func (a *rectAnchor) Draw(_ widget.Context, _ widget.Canvas) {}

// Event never handles input.
func (a *rectAnchor) Event(_ widget.Context, _ event.Event) bool { return false }

// Bounds returns the recorded anchor rect.
func (a *rectAnchor) Bounds() geometry.Rect { return a.bounds }

// SetBounds records the anchor rect.
func (a *rectAnchor) SetBounds(r geometry.Rect) { a.bounds = r }

// IsFocusable implements [widget.Focusable] so focus can be returned to the
// anchor region after the menu closes.
func (a *rectAnchor) IsFocusable() bool { return true }

// iconEmpty reports whether an [icon.IconData] carries no glyph.
func iconEmpty(data icon.IconData) bool {
	return data.Name == "" && len(data.Ops) == 0 && data.SVGData == "" && len(data.SVGXML) == 0
}

// Tasteful popup menu constants.
const (
	popupMenuDefaultWidth      float32 = 220
	popupMenuDefaultRowH       float32 = 36
	popupMenuDefaultSepH       float32 = 9
	popupMenuDefaultHeaderH    float32 = 24
	popupMenuDefaultMaxVisible int     = 10
	popupMenuDefaultGap        float32 = 2
	popupMenuPadV              float32 = tasteful.SpaceXS // 4
	popupMenuPadH              float32 = tasteful.SpaceM  // 16
	popupMenuBorderWidth       float32 = 1
	popupMenuHoverInset        float32 = tasteful.SpaceXXS // 2
	popupMenuFontSize          float32 = tasteful.SizeTitle
	popupMenuHeaderFont        float32 = tasteful.SizeSecondary
	popupMenuShortcutFont      float32 = tasteful.SizeSecondary
	popupMenuIconSize          float32 = 16
	popupMenuIconGap           float32 = tasteful.SpaceS // 8
	popupMenuCheckSize         float32 = 14
	popupMenuShortcutArea      float32 = 72
)
