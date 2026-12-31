package component

import (
	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// SelectItem is one choice in a [Select]. It is a value: build a slice of
// items and pass it to [SelectItems] or wrap it in a [SelectGroup].
type SelectItem struct {
	// Value is the option's identifier, reported by [SelectWidget.SelectedValue]
	// and passed to the [SelectOnChange] callback.
	Value string
	// Label is the display text. When empty the [SelectItem.Value] is shown.
	Label string
	// Secondary is optional trailing text (e.g. a provider or model class),
	// rendered right-aligned in the open menu. PopupMenu has no dedicated
	// secondary slot, so it fills the trailing shortcut area.
	Secondary string
	// Disabled dims the option and makes it non-selectable.
	Disabled bool
}

// SelectGroup is an optional labelled group of [SelectItem]s. The group label
// becomes a non-interactive section header in the open menu.
type SelectGroup struct {
	// Label is the section heading (empty renders no header).
	Label string
	// Items are the group's options.
	Items []SelectItem
}

// SelectOption configures a [Select].
type SelectOption func(*selectConfig)

// selectConfig holds the resolved options for a [Select].
type selectConfig struct {
	groups      []SelectGroup
	selected    string
	onChange    func(string)
	placeholder string
	disabled    bool
	label       string
	width       float32
	widthSet    bool
	menuWidth   float32
	maxVisible  int
	style       selectStyle
	maxWidth    float32 // cap for a content-sized trigger; 0 = none
}

// selectStyle picks how the trigger is drawn.
type selectStyle int

const (
	// selectStyleField is the default form-control trigger.
	selectStyleField selectStyle = iota
	// selectStyleCompact is a short outlined pill sized to its label.
	selectStyleCompact
	// selectStyleQuiet is muted text with a chevron and no box.
	selectStyleQuiet
)

// SelectItems appends a flat, unlabelled list of options to the select. It is
// additive with [SelectGroups], so a caller can mix an ungroupped leading list
// with labelled groups.
func SelectItems(items ...SelectItem) SelectOption {
	return func(c *selectConfig) {
		if len(items) > 0 {
			c.groups = append(c.groups, SelectGroup{Items: items})
		}
	}
}

// SelectGroups appends labelled groups of options; each group label becomes a
// section header in the open menu.
func SelectGroups(groups ...SelectGroup) SelectOption {
	return func(c *selectConfig) { c.groups = append(c.groups, groups...) }
}

// SelectSelected sets the selected option's value. Selection is app-owned
// state: pass the current value on every rebuild, and the trigger shows it.
// An empty value (the default) shows the placeholder.
func SelectSelected(v string) SelectOption {
	return func(c *selectConfig) { c.selected = v }
}

// SelectOnChange sets the callback invoked with the new value when the user
// selects an option in the open menu.
func SelectOnChange(fn func(string)) SelectOption {
	return func(c *selectConfig) { c.onChange = fn }
}

// SelectPlaceholder sets the text shown while no option is selected.
func SelectPlaceholder(s string) SelectOption {
	return func(c *selectConfig) { c.placeholder = s }
}

// SelectDisabled disables the control: it ignores input, is not focusable, and
// draws the disabled trigger.
func SelectDisabled(v bool) SelectOption {
	return func(c *selectConfig) { c.disabled = v }
}

// SelectLabel sets the accessibility label for the trigger (the combobox role's
// name). Falls back to the placeholder when omitted.
func SelectLabel(s string) SelectOption {
	return func(c *selectConfig) { c.label = s }
}

// SelectWidth sets the trigger width in logical pixels. By default the trigger
// fills the available width (matching TextField); pass this option to pin a
// fixed width instead. The trigger still clamps to the parent's constraints.
func SelectWidth(v float32) SelectOption {
	return func(c *selectConfig) {
		if v > 0 {
			c.width = v
			c.widthSet = true
		}
	}
}

// SelectCompact draws the trigger as a short outlined pill sized to its
// label, with the label in a heavier weight: a toolbar mode switch rather than
// a form field. [SelectWidth] still pins a width.
func SelectCompact() SelectOption {
	return func(c *selectConfig) { c.style = selectStyleCompact }
}

// SelectQuiet draws the trigger as muted text and a chevron, with no box, sized
// to its label: a secondary setting in a toolbar, such as a model picker. The
// label darkens on hover, and keyboard focus shows the accent outline.
func SelectQuiet() SelectOption {
	return func(c *selectConfig) { c.style = selectStyleQuiet }
}

// SelectMaxWidth caps a compact or quiet trigger that sizes to its label;
// a longer label is shortened with an ellipsis.
func SelectMaxWidth(v float32) SelectOption {
	return func(c *selectConfig) {
		if v > 0 {
			c.maxWidth = v
		}
	}
}

// SelectMenuWidth sets the open menu width in logical pixels (default 220).
func SelectMenuWidth(v float32) SelectOption {
	return func(c *selectConfig) {
		if v > 0 {
			c.menuWidth = v
		}
	}
}

// SelectMaxVisible sets how many option rows the open menu shows before it
// scrolls (default 10).
func SelectMaxVisible(n int) SelectOption {
	return func(c *selectConfig) {
		if n > 0 {
			c.maxVisible = n
		}
	}
}

// Select is a single-choice picker: a form-control trigger (matching TextField
// height, border, radius, content inset and label font) plus a trailing
// chevron, and a [PopupMenu] of options opened on demand.
//
// Unlike [tasteful.Dropdown] — which wraps the gogpu/ui core dropdown whose
// menu discards MouseLeave and highlights disabled items — Select builds its
// menu on Tasteful's own [PopupMenu], so hover only highlights enabled options,
// disabled options are never highlighted, headers group the list, and the open
// menu survives widget-tree rebuilds (it lives on the overlay stack).
//
// Selection is app-owned: pass the current value through [SelectSelected] on
// every rebuild, and read changes from [SelectOnChange]. The menu opens below
// the trigger with the selected option checked and highlighted and scrolled
// into view, and closes on select, Escape or an outside click (returning focus
// to the trigger).
//
// Keyboard on the focused trigger: Enter, Space, ArrowDown and ArrowUp all open
// the menu, which highlights the selected option and scrolls it into view.
// Value changes only by choosing an option in the open menu — Up/Down are
// reserved for opening, matching the WAI-ARIA select-only combobox pattern.
// Inside the open menu the PopupMenu handles arrow navigation, Enter/Space
// selection and Escape. There is no type-ahead: PopupMenu does not support it.
// The trigger has no animation, so the theme's reduced-motion setting is
// honoured trivially.
//
// theme may be nil to use the default (light) Tasteful palette.
func Select(theme *tasteful.Theme, opts ...SelectOption) *SelectWidget {
	cfg := selectConfig{
		width:      selectDefaultWidth,
		menuWidth:  popupMenuDefaultWidth,
		maxVisible: popupMenuDefaultMaxVisible,
	}
	for _, o := range opts {
		o(&cfg)
	}
	s := &SelectWidget{
		theme: theme,
		cfg:   cfg,
		cs:    colorsOf(theme),
		value: cfg.selected,
	}
	for _, g := range cfg.groups {
		if g.Label != "" {
			s.flat = append(s.flat, selectEntry{label: g.Label, isHeader: true})
		}
		for _, it := range g.Items {
			s.flat = append(s.flat, selectEntry{
				value:     it.Value,
				label:     it.Label,
				secondary: it.Secondary,
				disabled:  it.Disabled,
			})
		}
	}
	s.SetVisible(true)
	s.SetEnabled(true)
	return s
}

// selectEntry is one flattened row of a [Select], whether an option or a group
// header.
type selectEntry struct {
	value     string
	label     string
	secondary string
	disabled  bool
	isHeader  bool
}

// SelectWidget is the [Select] implementation (see [Select]).
type SelectWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   selectConfig
	cs    tasteful.ColorScheme
	value string

	// flat is the flattened option + header list (static), used to build the
	// menu rows and the trigger label.
	flat []selectEntry

	open    bool
	menu    *PopupMenuWidget
	hovered bool
	pressed bool
}

// Compile-time interface checks.
var (
	_ widget.Widget    = (*SelectWidget)(nil)
	_ widget.Focusable = (*SelectWidget)(nil)
	_ a11y.Accessible  = (*SelectWidget)(nil)
)

// SelectedValue returns the currently selected option's value ("" when none).
func (s *SelectWidget) SelectedValue() string { return s.value }

// IsOpen reports whether the select's menu is currently shown.
func (s *SelectWidget) IsOpen() bool { return s.open }

// MenuItems returns the option rows as [MenuItem]s, with the selected option
// checked. It is useful for tests and for mirroring the opened menu in a static
// render.
func (s *SelectWidget) MenuItems() []MenuItem {
	items := make([]MenuItem, 0, len(s.flat))
	for _, op := range s.flat {
		if op.isHeader {
			items = append(items, HeaderItem(op.label))
			continue
		}
		v := op.value
		it := MenuItem{
			Label:    optionLabel(op),
			Checked:  op.value == s.value,
			Disabled: op.disabled,
		}
		if op.secondary != "" {
			it.Shortcut = op.secondary
		}
		it.OnSelect = func() { s.selectValue(v) }
		items = append(items, it)
	}
	return items
}

// IsFocusable implements [widget.Focusable]; the trigger takes keyboard focus
// its arrow/Enter/Space keys act on.
func (s *SelectWidget) IsFocusable() bool {
	return s.IsVisible() && s.IsEnabled() && !s.cfg.disabled
}

// Layout reports the trigger's footprint. By default it fills the available
// width like TextField, so a Select sitting in a Field/column aligns with the
// surrounding inputs; [SelectWidth] pins a fixed width instead.
func (s *SelectWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	if s.cfg.style != selectStyleField {
		width := s.cfg.width
		if !s.cfg.widthSet {
			width = s.contentWidth()
		}
		return c.Constrain(geometry.Sz(width, selectCompactHeight))
	}
	width := s.cfg.width
	if !s.cfg.widthSet {
		width = c.MaxWidth
		if width <= 0 || width == geometry.Infinity {
			width = selectDefaultWidth
		}
	}
	return c.Constrain(geometry.Sz(width, selectHeight))
}

// padX is the trigger's horizontal inset for its style.
func (s *SelectWidget) padX() float32 {
	if s.cfg.style == selectStyleQuiet {
		return selectQuietPaddingH
	}
	return selectPaddingH
}

// labelBold reports whether the trigger label uses the heavier weight.
func (s *SelectWidget) labelBold() bool { return s.cfg.style == selectStyleCompact }

// measureLabel measures trigger text with the draw path's font metrics.
func (s *SelectWidget) measureLabel(text string) float32 {
	var m widget.Canvas
	withSegMetrics(func(c widget.Canvas) { m = c })
	return m.MeasureText(text, s.theme.FontSize(selectFontSize), s.labelBold())
}

// contentWidth is a compact or quiet trigger's width: its label, the chevron
// and the insets, capped by SelectMaxWidth.
func (s *SelectWidget) contentWidth() float32 {
	w := s.padX() + s.measureLabel(s.displayText()) + selectInlineChevronGap + 2*selectChevronSize + s.padX()
	if s.cfg.maxWidth > 0 && w > s.cfg.maxWidth {
		w = s.cfg.maxWidth
	}
	return w
}

// fitLabel shortens text with an ellipsis to fit width.
func (s *SelectWidget) fitLabel(text string, width float32) string {
	if width <= 0 || s.measureLabel(text) <= width {
		return text
	}
	const ellipsis = "…"
	runes := []rune(text)
	for n := len(runes) - 1; n > 0; n-- {
		if t := string(runes[:n]) + ellipsis; s.measureLabel(t) <= width {
			return t
		}
	}
	return ellipsis
}

// drawContentSized paints the compact and quiet triggers: the label followed
// by an inline chevron, inside an outline (compact) or bare (quiet).
func (s *SelectWidget) drawContentSized(canvas widget.Canvas, b geometry.Rect) {
	cs := s.cs
	radius := s.theme.Radii().M
	compact := s.cfg.style == selectStyleCompact
	switch {
	case s.focused():
		canvas.StrokeRoundRect(b, cs.Accent, radius, selectFocusBorderWidth)
	case compact && s.hovered:
		canvas.StrokeRoundRect(b, cs.InputBorder, radius, selectBorderWidth)
	case compact:
		canvas.StrokeRoundRect(b, cs.Divider, radius, selectBorderWidth)
	}
	if !compact && (s.hovered || s.open) && !s.cfg.disabled {
		canvas.DrawRoundRect(b, cs.Accent.WithAlpha(tasteful.OpacityHover), radius)
	}

	textColor := cs.Text
	if !compact && !s.hovered && !s.open {
		textColor = cs.TextSecondary
	}
	if s.cfg.disabled {
		textColor = cs.Text.WithAlpha(tasteful.OpacityDisabledFg)
	}
	pad := s.padX()
	chevronW := selectInlineChevronGap + 2*selectChevronSize
	avail := b.Width() - 2*pad - chevronW
	label := s.fitLabel(s.displayText(), avail)
	textW := s.measureLabel(label)
	textBounds := geometry.NewRect(b.Min.X+pad, b.Min.Y, avail, b.Height())
	canvas.DrawText(label, textBounds, s.theme.FontSize(selectFontSize), textColor, s.labelBold(), widget.TextAlignLeft)
	chevronX := b.Min.X + pad + textW + selectInlineChevronGap + selectChevronSize
	drawSelectChevron(canvas, geometry.Pt(chevronX, b.Center().Y), s.open, textColor)
}

// Draw paints the trigger: a surface, an input border that highlights on focus
// and hover, the selected label or placeholder, and a trailing chevron.
func (s *SelectWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if canvas == nil {
		return
	}
	b := s.Bounds()
	if b.IsEmpty() {
		return
	}
	if s.cfg.style != selectStyleField {
		s.drawContentSized(canvas, b)
		return
	}
	cs := s.cs
	radius := s.theme.Radii().M

	bg := cs.Surface
	if s.cfg.disabled {
		bg = cs.Text.WithAlpha(tasteful.OpacitySubtle)
	}
	canvas.DrawRoundRect(b, bg, radius)

	borderColor := cs.InputBorder
	borderWidth := selectBorderWidth
	switch {
	case s.cfg.disabled:
		borderColor = cs.InputBorder // keep the outline legible when disabled
	case s.focused():
		borderColor = cs.Accent
		borderWidth = selectFocusBorderWidth
	case s.hovered:
		borderColor = cs.Text
	}
	canvas.StrokeRoundRect(b, borderColor, radius, borderWidth)

	textColor := cs.Text
	if s.value == "" {
		textColor = cs.TextSecondary
	}
	if s.cfg.disabled {
		textColor = cs.Text.WithAlpha(tasteful.OpacityDisabledFg)
	}
	textBounds := geometry.Rect{
		Min: geometry.Pt(b.Min.X+selectPaddingH, b.Min.Y),
		Max: geometry.Pt(b.Max.X-selectChevronWidth-selectPaddingH, b.Max.Y),
	}
	canvas.DrawText(s.displayText(), textBounds, s.theme.FontSize(selectFontSize), textColor, false, widget.TextAlignLeft)

	chevronColor := cs.TextSecondary
	if s.cfg.disabled {
		chevronColor = cs.Text.WithAlpha(tasteful.OpacityDisabledFg)
	}
	chevronX := b.Max.X - selectChevronWidth - selectPaddingH/2
	chevronY := b.Center().Y
	drawSelectChevron(canvas, geometry.Pt(chevronX, chevronY), s.open, chevronColor)
}

// Event dispatches pointer and keyboard input to the trigger.
func (s *SelectWidget) Event(ctx widget.Context, e event.Event) bool {
	if !s.IsVisible() || !s.IsEnabled() || s.cfg.disabled {
		return false
	}
	switch ev := e.(type) {
	case *event.MouseEvent:
		return s.handleMouse(ctx, ev)
	case *event.KeyEvent:
		return s.handleKey(ctx, ev)
	}
	return false
}

// handleMouse tracks hover and opens the menu on a left click.
func (s *SelectWidget) handleMouse(ctx widget.Context, e *event.MouseEvent) bool {
	switch e.MouseType {
	case event.MouseEnter:
		s.hovered = true
		s.SetNeedsRedraw(true)
		ctx.InvalidateRect(s.Bounds())
		ctx.SetCursor(widget.CursorPointer)
		return true
	case event.MouseLeave:
		if s.hovered || s.pressed {
			s.hovered = false
			s.pressed = false
			s.SetNeedsRedraw(true)
			ctx.InvalidateRect(s.Bounds())
		}
		ctx.SetCursor(widget.CursorDefault)
		return true
	case event.MousePress:
		if e.Button != event.ButtonLeft || !s.Bounds().Contains(e.Position) {
			return false
		}
		s.pressed = true
		s.SetNeedsRedraw(true)
		ctx.RequestFocus(s)
		ctx.InvalidateRect(s.Bounds())
		return true
	case event.MouseRelease:
		if e.Button != event.ButtonLeft {
			return false
		}
		wasPressed := s.pressed
		s.pressed = false
		s.SetNeedsRedraw(true)
		ctx.InvalidateRect(s.Bounds())
		if wasPressed && s.Bounds().Contains(e.Position) {
			s.openMenu(ctx)
		}
		return true
	}
	return false
}

// handleKey implements the trigger keyboard map. It acts only while the menu is
// closed (an open menu is a focused overlay that owns the keys).
func (s *SelectWidget) handleKey(ctx widget.Context, e *event.KeyEvent) bool {
	// Key events are broadcast through the tree, so an unfocused Select must
	// ignore them: otherwise a Space typed in a text field opened the next
	// Select's menu and moved focus there.
	if !s.IsFocused() {
		return false
	}
	if e.KeyType != event.KeyPress && e.KeyType != event.KeyRepeat {
		return true
	}
	switch e.Key {
	case event.KeyEnter, event.KeySpace, event.KeyDown, event.KeyUp:
		// All four open the menu. Up/Down are reserved for opening (WAI-ARIA
		// select-only combobox); the value changes only by choosing in the menu.
		s.openMenu(ctx)
		return true
	}
	return false
}

// openMenu builds a PopupMenu from the current options and pushes it as an
// overlay anchored to the trigger, with the selected option highlighted and
// scrolled into view.
func (s *SelectWidget) openMenu(ctx widget.Context) bool {
	if ctx == nil || s.cfg.disabled || s.open {
		return false
	}
	if ctx.OverlayManager() == nil {
		return false
	}
	items := s.MenuItems()
	opts := []PopupMenuOption{
		PopupMenuWidth(s.cfg.menuWidth),
		PopupMenuMaxVisible(s.cfg.maxVisible),
		PopupMenuLabel(s.AccessibilityLabel()),
		PopupMenuOnClose(func() {
			s.open = false
			s.SetNeedsRedraw(true)
		}),
	}
	if hi := s.selectedMenuIndex(); hi >= 0 {
		opts = append(opts, PopupMenuHighlight(hi))
	}
	menu := PopupMenu(s.theme, items, opts...)
	if !menu.Open(ctx, s) {
		return false
	}
	s.open = true
	s.menu = menu
	s.SetNeedsRedraw(true)
	ctx.InvalidateRect(s.Bounds())
	return true
}

// selectValue records a newly chosen value and fires the change callback.
func (s *SelectWidget) selectValue(v string) {
	if v == s.value {
		return
	}
	s.value = v
	if s.cfg.onChange != nil {
		s.cfg.onChange(v)
	}
	s.SetNeedsRedraw(true)
}

// selectedMenuIndex returns the index into [SelectWidget.MenuItems] of the
// selected option, or -1 when nothing is selected or it is disabled.
func (s *SelectWidget) selectedMenuIndex() int {
	for i, op := range s.flat {
		if !op.isHeader && !op.disabled && op.value == s.value {
			return i
		}
	}
	return -1
}

// displayText returns the label the trigger draws: the selected option's label,
// or the placeholder, or "Select..." when neither is set.
func (s *SelectWidget) displayText() string {
	// An option may use the empty value (a "default" choice such as Chat);
	// its label wins over the placeholder.
	if op, ok := s.findValue(s.value); ok {
		return optionLabel(op)
	}
	if s.value != "" {
		return s.value
	}
	if s.cfg.placeholder != "" {
		return s.cfg.placeholder
	}
	return selectDefaultPlaceholder
}

// findValue returns the flat entry with the given value.
func (s *SelectWidget) findValue(v string) (selectEntry, bool) {
	for _, op := range s.flat {
		if !op.isHeader && op.value == v {
			return op, true
		}
	}
	return selectEntry{}, false
}

// focused reports whether the trigger currently holds keyboard focus.
func (s *SelectWidget) focused() bool { return s.IsFocused() }

// --- accessibility ---

// AccessibilityRole reports the combobox role, matching a select-with-popup
// control.
func (s *SelectWidget) AccessibilityRole() a11y.Role { return a11y.RoleComboBox }

// AccessibilityLabel returns the explicit [SelectLabel], the placeholder, then
// "Select".
func (s *SelectWidget) AccessibilityLabel() string {
	if s.cfg.label != "" {
		return s.cfg.label
	}
	if s.cfg.placeholder != "" {
		return s.cfg.placeholder
	}
	return selectDefaultPlaceholder
}

// AccessibilityHint describes the interaction.
func (s *SelectWidget) AccessibilityHint() string {
	return "Opens a list of options; arrow keys move through them"
}

// AccessibilityValue returns the selected option's label ("" when none).
func (s *SelectWidget) AccessibilityValue() string {
	if s.value == "" {
		return ""
	}
	if op, ok := s.findValue(s.value); ok {
		return optionLabel(op)
	}
	return s.value
}

// AccessibilityState reports selection, disabled and the open/closed popup.
func (s *SelectWidget) AccessibilityState() a11y.State {
	return a11y.State{
		Selected: s.value != "",
		Disabled: s.cfg.disabled,
		Expanded: a11y.BoolPtr(s.open),
	}
}

// AccessibilityActions reports the show-context-menu action (the popup open).
func (s *SelectWidget) AccessibilityActions() []a11y.Action {
	if s.cfg.disabled {
		return nil
	}
	return []a11y.Action{a11y.ActionShowContextMenu}
}

// --- helpers ---

// optionLabel returns the display text of a flat entry, falling back to its
// value when no label was supplied.
func optionLabel(op selectEntry) string {
	if op.label != "" {
		return op.label
	}
	return op.value
}

// Tasteful Select constants.
const (
	selectHeight             float32 = 48
	selectDefaultWidth       float32 = 200
	selectPaddingH           float32 = tasteful.SpaceSM // 12, matches TextField content padding
	selectFontSize           float32 = tasteful.SizeTitle
	selectChevronWidth       float32 = 24 // matches Dropdown
	selectChevronSize        float32 = 5  // matches Dropdown
	selectBorderWidth        float32 = 1
	selectCompactHeight      float32 = 36 // compact and quiet triggers; matches a 36px send button
	selectQuietPaddingH      float32 = tasteful.SpaceS
	selectInlineChevronGap   float32 = tasteful.SpaceS
	selectFocusBorderWidth   float32 = 2
	selectDefaultPlaceholder         = "Select..."
)

func drawSelectChevron(canvas widget.Canvas, center geometry.Point, open bool, color widget.Color) {
	size := selectChevronSize
	if open {
		canvas.DrawLine(geometry.Pt(center.X-size, center.Y+size/2), geometry.Pt(center.X, center.Y-size/2), color, 1.5)
		canvas.DrawLine(geometry.Pt(center.X, center.Y-size/2), geometry.Pt(center.X+size, center.Y+size/2), color, 1.5)
	} else {
		canvas.DrawLine(geometry.Pt(center.X-size, center.Y-size/2), geometry.Pt(center.X, center.Y+size/2), color, 1.5)
		canvas.DrawLine(geometry.Pt(center.X, center.Y+size/2), geometry.Pt(center.X+size, center.Y-size/2), color, 1.5)
	}
}
