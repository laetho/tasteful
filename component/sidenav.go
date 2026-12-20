package component

import (
	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

const (
	navItemHeight     float32 = 34
	navItemPadX       float32 = 12
	navItemPadY       float32 = 4
	navItemGapX       float32 = 8
	navCollapsedWidth float32 = 56
)

// navItemConfig holds the resolved options for a [NavItem].
type navItemConfig struct {
	iconSet   IconSet
	iconName  string
	badge     int
	selected  bool
	onClick   func()
	disabled  bool
	iconOnly  bool
	a11yLabel string
	a11yRole  a11y.Role
	textSize  float32 // 0 = tasteful.SizeSecondary
	iconSize  float32 // 0 = IconSizeMD
	hint      string
}

// NavItemOption configures a [NavItem].
type NavItemOption func(*navItemConfig)

// NavItemIcon draws a named icon from set before the label. Pass a nil set to
// use the gogpu/ui built-in set; use [MergeIconSets] for Phosphor.
func NavItemIcon(set IconSet, name string) NavItemOption {
	return func(c *navItemConfig) {
		c.iconSet = set
		c.iconName = name
	}
}

// NavItemBadge shows a numeric badge at the right of the item.
func NavItemBadge(n int) NavItemOption {
	return func(c *navItemConfig) { c.badge = n }
}

// NavItemSelected marks the item as the active navigation destination.
func NavItemSelected(v bool) NavItemOption {
	return func(c *navItemConfig) { c.selected = v }
}

// NavItemOnClick sets the activation callback.
func NavItemOnClick(fn func()) NavItemOption {
	return func(c *navItemConfig) { c.onClick = fn }
}

// NavItemDisabled disables the item.
func NavItemDisabled(v bool) NavItemOption {
	return func(c *navItemConfig) { c.disabled = v }
}

// NavItemIconOnly forces the icon-only (collapsed) presentation: the label is
// hidden but still used as the accessibility label.
func NavItemIconOnly(v bool) NavItemOption {
	return func(c *navItemConfig) { c.iconOnly = v }
}

// NavItemLabel overrides the accessibility label (defaults to the item label).
func NavItemLabel(s string) NavItemOption {
	return func(c *navItemConfig) { c.a11yLabel = s }
}

// NavItemTextSize sets the label size in logical pixels before the theme's
// text scale (default [tasteful.SizeSecondary]). The row grows to fit it.
func NavItemTextSize(sp float32) NavItemOption {
	return func(c *navItemConfig) { c.textSize = sp }
}

// NavItemIconSize sets the leading icon edge in logical pixels (default
// [IconSizeMD]).
func NavItemIconSize(px float32) NavItemOption {
	return func(c *navItemConfig) { c.iconSize = px }
}

// NavItemHint shows quiet trailing text, such as a keyboard shortcut. It is
// hidden in the icon-only form and is not part of the accessibility label.
func NavItemHint(s string) NavItemOption {
	return func(c *navItemConfig) { c.hint = s }
}

// NavItemRole sets the accessibility role (default [a11y.RoleButton]).
func NavItemRole(r a11y.Role) NavItemOption {
	return func(c *navItemConfig) { c.a11yRole = r }
}

// NavItem is a single selectable navigation row: an optional leading icon, a
// label, an optional badge, and a selected state. It is the building block for
// the app-shell sidebar. Items are focusable and activate with Enter or Space.
//
//	component.NavItem(theme, "Models",
//		component.NavItemIcon(phosphor.Set, "cube"),
//		component.NavItemSelected(state.active == "models"),
//		component.NavItemOnClick(func() { state.active = "models" }),
//	)
func NavItem(theme *tasteful.Theme, label string, opts ...NavItemOption) *NavItemWidget {
	cfg := navItemConfig{a11yRole: a11y.RoleButton}
	for _, opt := range opts {
		opt(&cfg)
	}
	n := &NavItemWidget{theme: theme, cfg: cfg, cs: colorsOf(theme), label: label}
	n.bg.theme = theme
	if cfg.iconName != "" {
		set := cfg.iconSet
		if set == nil {
			set = icon.DefaultRegistry()
		}
		if data, ok := set.Get(cfg.iconName); ok {
			size := IconSizeMD
			if cfg.iconSize > 0 {
				size = cfg.iconSize
			}
			n.icon = IconFromData(theme, data, icon.Size(size))
		}
	}
	if cfg.badge > 0 {
		b := Badge(theme)
		b.SetCount(cfg.badge)
		n.badge = b
	}
	textSize := tasteful.SizeSecondary
	if cfg.textSize > 0 {
		textSize = cfg.textSize
	}
	n.labelText = primitives.Text(label).FontSize(n.theme.FontSize(textSize)).Color(n.cs.Text)
	if cfg.hint != "" {
		n.hintText = primitives.Text(cfg.hint).FontSize(n.theme.FontSize(tasteful.SizeSecondary)).Color(n.cs.TextSecondary)
	}
	n.SetVisible(true)
	n.SetEnabled(true)
	return n
}

// NavItemWidget is the [NavItem] implementation.
type NavItemWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   navItemConfig
	cs    tasteful.ColorScheme
	label string

	icon      widget.Widget
	badge     widget.Widget
	labelText *primitives.TextWidget
	hintText  *primitives.TextWidget

	iconR, labelR, badgeR, hintR geometry.Rect
	hover                        bool

	// bg fades the selected/hover row background over [tasteful.MotionFast].
	bg colorFade
}

// SetIconOnly switches the item between icon-only (collapsed) and full form.
func (n *NavItemWidget) SetIconOnly(v bool) {
	if n.cfg.iconOnly == v {
		return
	}
	n.cfg.iconOnly = v
	n.MarkNeedsLayout()
}

// setMotion keys the item's selection fade in the shared motion state by its
// label and marks it as part of the build, so the fade continues across a tree
// rebuild and is not pruned while the item is in the tree. It is invoked by
// [SideNav] (and [NavGroup]) via [SideNavMotion].
func (n *NavItemWidget) setMotion(state *MotionState) {
	n.bg.state = state
	n.bg.key = "nav:" + n.label
	if state != nil {
		state.Entry(n.bg.key)
	}
}

// label interacts with [SetIconOnly] via the accessibility label.
func (n *NavItemWidget) accessibilityLabel() string {
	if n.cfg.a11yLabel != "" {
		return n.cfg.a11yLabel
	}
	return n.label
}

// Layout measures the icon, label and badge and returns the row size.
func (n *NavItemWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	iconW, iconH := float32(0), float32(0)
	if n.icon != nil {
		size := widget.LayoutChild(n.icon, ctx, geometry.Loose(geometry.Sz(c.MaxWidth, c.MaxHeight)))
		iconW, iconH = size.Width, size.Height
	}
	labelW := float32(0)
	labelH := float32(0)
	if n.labelText != nil && !n.cfg.iconOnly {
		size := widget.LayoutChild(n.labelText, ctx, geometry.Loose(geometry.Sz(c.MaxWidth, c.MaxHeight)))
		labelW, labelH = size.Width, size.Height
	}
	badgeW := float32(0)
	if n.badge != nil {
		size := widget.LayoutChild(n.badge, ctx, geometry.Loose(geometry.Sz(c.MaxWidth, c.MaxHeight)))
		badgeW = size.Width
	}

	hintW, hintH := float32(0), float32(0)
	if n.hintText != nil && !n.cfg.iconOnly {
		size := widget.LayoutChild(n.hintText, ctx, geometry.Loose(geometry.Sz(c.MaxWidth, c.MaxHeight)))
		hintW, hintH = size.Width, size.Height
	}

	contentW := iconW
	if !n.cfg.iconOnly {
		contentW += iconGap(iconW) + labelW + iconGap(badgeW) + badgeW + iconGap(hintW) + hintW
	}
	width := navItemPadX*2 + contentW
	if n.cfg.iconOnly && width < navCollapsedWidth {
		width = navCollapsedWidth
	}
	// The row keeps its standard pitch and grows for a larger label or text
	// scale, so a scaled label is never clipped.
	height := navItemHeight
	if h := labelH + 2*navItemPadY; h > height {
		height = h
	}
	size := c.Constrain(geometry.Sz(width, height))
	rowH := size.Height
	realW := size.Width

	// Place children at local (0,0) bounds.
	x := navItemPadX
	if n.cfg.iconOnly {
		x = (realW - iconW) / 2
	}
	yI := (rowH - iconH) / 2
	n.iconR = geometry.NewRect(x, yI, iconW, iconH)
	if n.icon != nil {
		if s, ok := n.icon.(interface{ SetBounds(geometry.Rect) }); ok {
			s.SetBounds(n.iconR)
		}
	}

	xLabel := x + iconW + iconGap(iconW)
	yL := (rowH - labelH) / 2
	n.labelR = geometry.NewRect(xLabel, yL, labelW, labelH)
	if n.labelText != nil {
		n.labelText.SetBounds(n.labelR)
	}

	right := realW - navItemPadX
	n.hintR = geometry.NewRect(right-hintW, (rowH-hintH)/2, hintW, hintH)
	if n.hintText != nil {
		n.hintText.SetBounds(n.hintR)
		right -= hintW + iconGap(hintW)
	}
	n.badgeR = geometry.NewRect(right-badgeW, (rowH-badgeHeight())/2, badgeW, badgeHeight())
	if n.badge != nil {
		if s, ok := n.badge.(interface{ SetBounds(geometry.Rect) }); ok {
			s.SetBounds(n.badgeR)
		}
	}
	return size
}

// Draw paints the row background and its children.
func (n *NavItemWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !n.IsVisible() {
		return
	}
	b := n.Bounds()
	cs := n.cs

	bg := widget.Color{}
	switch {
	case n.cfg.selected:
		bg = cs.RowSelected
	case n.hover && !n.cfg.disabled:
		bg = cs.SurfaceHover
	}
	if n.bg.resolve(ctx, bg) {
		n.schedule(ctx)
		n.SetNeedsRedraw(true)
	}
	if !n.bg.current().IsTransparent() {
		canvas.DrawRoundRect(b, n.bg.current(), n.theme.Radii().S)
	}

	canvas.PushTransform(b.Min)
	if n.icon != nil {
		widget.DrawChild(n.icon, ctx, canvas)
	}
	if n.labelText != nil && !n.cfg.iconOnly {
		colour := cs.Text
		if n.cfg.selected {
			colour = cs.RowSelectedText
		}
		n.labelText.Color(colour).Draw(ctx, canvas)
	}
	if n.badge != nil {
		widget.DrawChild(n.badge, ctx, canvas)
	}
	if n.hintText != nil && !n.cfg.iconOnly {
		n.hintText.Draw(ctx, canvas)
	}
	canvas.PopTransform()
}

// Event handles pointer activation and hover plus keyboard activation.
func (n *NavItemWidget) Event(ctx widget.Context, e event.Event) bool {
	if !n.IsVisible() || !n.IsEnabled() || n.cfg.disabled {
		return false
	}
	switch ev := e.(type) {
	case *event.MouseEvent:
		return n.handleMouse(ctx, ev)
	case *event.KeyEvent:
		if n.IsFocused() && (ev.Key == event.KeyEnter || ev.Key == event.KeySpace) && ev.IsPress() {
			n.activate()
			return true
		}
	}
	return false
}

func (n *NavItemWidget) handleMouse(ctx widget.Context, e *event.MouseEvent) bool {
	switch e.MouseType {
	case event.MouseEnter:
		if !n.hover {
			n.hover = true
			n.MarkRedrawLocal()
			ctx.InvalidateRect(n.Bounds())
		}
		ctx.SetCursor(widget.CursorPointer)
		return true
	case event.MouseLeave:
		if n.hover {
			n.hover = false
			n.MarkRedrawLocal()
			ctx.InvalidateRect(n.Bounds())
		}
		ctx.SetCursor(widget.CursorDefault)
		return true
	case event.MousePress:
		if e.Button != event.ButtonLeft {
			return false
		}
		ctx.RequestFocus(n)
		return true
	case event.MouseRelease:
		if e.Button != event.ButtonLeft {
			return false
		}
		if !n.Bounds().Contains(e.Position) {
			return false
		}
		n.activate()
		return true
	}
	return false
}

func (n *NavItemWidget) activate() {
	if n.cfg.onClick != nil {
		n.cfg.onClick()
	}
}

// schedule asks for another frame while the background is fading.
func (n *NavItemWidget) schedule(ctx widget.Context) {
	if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		ctx.InvalidateRect(n.Bounds())
	}
}

// IsFocusable implements [widget.Focusable].
func (n *NavItemWidget) IsFocusable() bool { return n.IsVisible() && n.IsEnabled() && !n.cfg.disabled }

// AccessibilityRole reports the item role.
func (n *NavItemWidget) AccessibilityRole() a11y.Role { return n.cfg.a11yRole }

// AccessibilityLabel returns the label (used for the icon-only collapsed state).
func (n *NavItemWidget) AccessibilityLabel() string { return n.accessibilityLabel() }

// AccessibilityHint describes the interaction.
func (n *NavItemWidget) AccessibilityHint() string { return "Navigates to " + n.accessibilityLabel() }

// AccessibilityValue returns an empty string.
func (n *NavItemWidget) AccessibilityValue() string { return "" }

// AccessibilityState reports selection and disabled state.
func (n *NavItemWidget) AccessibilityState() a11y.State {
	return a11y.State{Selected: n.cfg.selected, Disabled: n.cfg.disabled, Hidden: !n.IsVisible()}
}

// AccessibilityActions reports the click action.
func (n *NavItemWidget) AccessibilityActions() []a11y.Action {
	return []a11y.Action{a11y.ActionClick}
}

var _ a11y.Accessible = (*NavItemWidget)(nil)

var _ widget.Focusable = (*NavItemWidget)(nil)

func iconGap(w float32) float32 {
	if w <= 0 {
		return 0
	}
	return navItemGapX
}

func badgeHeight() float32 { return 18 }

// navGroupConfig holds the resolved options for a [NavGroup].
type navGroupConfig struct {
	heading string
	items   []widget.Widget
	gap     float32
}

// NavGroupOption configures a [NavGroup].
type NavGroupOption func(*navGroupConfig)

// NavGroupHeading sets an optional eyebrow heading above the items.
func NavGroupHeading(s string) NavGroupOption {
	return func(c *navGroupConfig) { c.heading = s }
}

// NavGroupItems sets the items in the group, in reading order.
func NavGroupItems(items ...widget.Widget) NavGroupOption {
	return func(c *navGroupConfig) { c.items = append(c.items, items...) }
}

// NavGroupGap sets the spacing between the heading and the items (default
// [tasteful.SpaceS]).
func NavGroupGap(v float32) NavGroupOption {
	return func(c *navGroupConfig) {
		if v >= 0 {
			c.gap = v
		}
	}
}

// NavGroup is a labelled cluster of [NavItem]s inside a [SideNav]: an optional
// heading eyebrow followed by the items.
//
//	component.NavGroup(theme,
//		component.NavGroupHeading("Library"),
//		component.NavGroupItems(models, agents, policies),
//	)
func NavGroup(theme *tasteful.Theme, opts ...NavGroupOption) *NavGroupWidget {
	cfg := navGroupConfig{gap: tasteful.SpaceS}
	for _, opt := range opts {
		opt(&cfg)
	}
	g := &NavGroupWidget{theme: theme, cfg: cfg}
	g.SetVisible(true)
	g.SetEnabled(true)
	return g
}

// NavGroupWidget is the [NavGroup] implementation.
type NavGroupWidget struct {
	widget.WidgetBase
	theme *tasteful.Theme
	cfg   navGroupConfig

	heading widget.Widget
	box     *primitives.BoxWidget
}

// SetIconOnly forwards the collapsed flag to every item in the group.
func (g *NavGroupWidget) SetIconOnly(v bool) {
	for _, it := range g.cfg.items {
		if setter, ok := it.(interface{ SetIconOnly(bool) }); ok {
			setter.SetIconOnly(v)
		}
	}
}

// setMotion forwards the shared motion state to every item in the group, so a
// NavItem's selection fade is keyed by its label and survives tree rebuilds.
func (g *NavGroupWidget) setMotion(state *MotionState) {
	for _, it := range g.cfg.items {
		if setter, ok := it.(interface{ setMotion(*MotionState) }); ok {
			setter.setMotion(state)
		}
	}
}

// Items returns the group's items.
func (g *NavGroupWidget) Items() []widget.Widget { return g.cfg.items }

// Layout lays out the heading and the items.
func (g *NavGroupWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	if g.heading == nil && g.box == nil {
		parts := make([]widget.Widget, 0, len(g.cfg.items)+1)
		if g.cfg.heading != "" {
			g.heading = Eyebrow(g.theme, g.cfg.heading)
		}
		if g.heading != nil {
			parts = append(parts, g.heading)
		}
		parts = append(parts, g.cfg.items...)
		g.box = primitives.VBox(parts...).Gap(g.cfg.gap).CrossAlign(primitives.CrossAxisStretch)
		g.AddChild(g.box)
	}
	size := widget.LayoutChild(g.box, ctx, c)
	g.box.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return size
}

// Draw paints the group in the container's local space.
func (g *NavGroupWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !g.IsVisible() {
		return
	}
	canvas.PushTransform(g.Bounds().Min)
	widget.StampScreenOrigin(g.box, canvas)
	widget.DrawChild(g.box, ctx, canvas)
	canvas.PopTransform()
}

// Event forwards input to the items.
func (g *NavGroupWidget) Event(ctx widget.Context, e event.Event) bool {
	if !g.IsVisible() || !g.IsEnabled() {
		return false
	}
	return dispatchLocal(g.Bounds(), g.cfg.items, ctx, e)
}

// AccessibilityRole reports a group role so assistive tech announces the
// cluster of nav items as one labelled group.
func (g *NavGroupWidget) AccessibilityRole() a11y.Role { return a11y.RoleGroup }

// AccessibilityLabel returns the group heading, used as the group label.
func (g *NavGroupWidget) AccessibilityLabel() string {
	if g.cfg.heading != "" {
		return g.cfg.heading
	}
	return "Navigation group"
}

// AccessibilityHint returns an empty string.
func (g *NavGroupWidget) AccessibilityHint() string { return "" }

// AccessibilityValue returns an empty string.
func (g *NavGroupWidget) AccessibilityValue() string { return "" }

// AccessibilityState reports visibility.
func (g *NavGroupWidget) AccessibilityState() a11y.State {
	return a11y.State{Hidden: !g.IsVisible()}
}

// AccessibilityActions returns no actions.
func (g *NavGroupWidget) AccessibilityActions() []a11y.Action { return nil }

var _ a11y.Accessible = (*NavGroupWidget)(nil)

var _ a11y.Accessible = (*SideNavWidget)(nil)

// sideNavConfig holds the resolved options for a [SideNav].
type sideNavConfig struct {
	items     []widget.Widget
	collapsed bool
	gap       float32
	padding   float32
	motion    *MotionState
}

// SideNavOption configures a [SideNav].
type SideNavOption func(*sideNavConfig)

// SideNavItems sets the nav items and groups shown in the navigation, in order.
func SideNavItems(items ...widget.Widget) SideNavOption {
	return func(c *sideNavConfig) { c.items = append(c.items, items...) }
}

// SideNavCollapsed drives the icon-only rails mode. When true the nav is a
// compact icon rail and each item shows only its icon (label stays accessible).
func SideNavCollapsed(v bool) SideNavOption {
	return func(c *sideNavConfig) { c.collapsed = v }
}

// SideNavGap sets the vertical spacing between items/groups (default
// [tasteful.SpaceXS]).
func SideNavGap(v float32) SideNavOption {
	return func(c *sideNavConfig) {
		if v >= 0 {
			c.gap = v
		}
	}
}

// SideNavPadding sets the container padding (default [tasteful.SpaceXS]).
func SideNavPadding(v float32) SideNavOption {
	return func(c *sideNavConfig) {
		if v >= 0 {
			c.padding = v
		}
	}
}

// SideNavMotion gives the nav an app-owned [MotionState] that outlives widget
// rebuilds. Each [NavItem] then keys its selection fade by its label, so an app
// that rebuilds the whole tree on every state change continues the fade instead
// of restarting it settled. Pass the same state to the [SectionListMotion] and
// [PanelSplitMotion] options so all of the app's transitions share one state.
func SideNavMotion(state *MotionState) SideNavOption {
	return func(c *sideNavConfig) { c.motion = state }
}

// SideNav is the app-shell sidebar navigation container. It stacks [NavItem]s
// and [NavGroup]s and supports a collapsed icon rail mode driven by an external
// bool ([SideNavCollapsed]).
//
//	component.SideNav(theme,
//		component.SideNavCollapsed(state.collapsed),
//		component.SideNavItems(models, library, settings),
//	)
func SideNav(theme *tasteful.Theme, opts ...SideNavOption) *SideNavWidget {
	cfg := sideNavConfig{gap: tasteful.SpaceXS, padding: tasteful.SpaceXS}
	for _, opt := range opts {
		opt(&cfg)
	}
	s := &SideNavWidget{theme: theme, cfg: cfg, cs: colorsOf(theme)}
	s.box = primitives.VBox(s.cfg.items...).
		Gap(s.cfg.gap).
		Padding(s.cfg.padding).
		CrossAlign(primitives.CrossAxisStretch)
	if s.cfg.collapsed {
		s.box = s.box.Width(navCollapsedWidth)
	}
	s.applyCollapsed(s.cfg.collapsed)
	if s.cfg.motion != nil {
		s.applyMotion(s.cfg.motion)
	}
	s.SetVisible(true)
	s.SetEnabled(true)
	s.AddChild(s.box)
	return s
}

// SideNavWidget is the [SideNav] implementation.
type SideNavWidget struct {
	widget.WidgetBase
	theme *tasteful.Theme
	cfg   sideNavConfig
	cs    tasteful.ColorScheme
	box   *primitives.BoxWidget
}

// applyCollapsed forwards the icon-only flag to all items and groups.
func (s *SideNavWidget) applyCollapsed(v bool) {
	for _, it := range s.cfg.items {
		if setter, ok := it.(interface{ SetIconOnly(bool) }); ok {
			setter.SetIconOnly(v)
		}
	}
}

// applyMotion hands the shared motion state to every nav item, so each item's
// selection fade is keyed by its label and survives tree rebuilds. Groups
// forward to their items.
func (s *SideNavWidget) applyMotion(state *MotionState) {
	for _, it := range s.cfg.items {
		if setter, ok := it.(interface{ setMotion(*MotionState) }); ok {
			setter.setMotion(state)
		}
	}
}

// Box returns the underlying container.
func (s *SideNavWidget) Box() *primitives.BoxWidget { return s.box }

// Layout lays out the box.
func (s *SideNavWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := widget.LayoutChild(s.box, ctx, c)
	s.box.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return size
}

// Draw paints the box in the container's local space.
func (s *SideNavWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !s.IsVisible() {
		return
	}
	canvas.PushTransform(s.Bounds().Min)
	widget.StampScreenOrigin(s.box, canvas)
	widget.DrawChild(s.box, ctx, canvas)
	canvas.PopTransform()
}

// Event forwards input to the items.
func (s *SideNavWidget) Event(ctx widget.Context, e event.Event) bool {
	if !s.IsVisible() || !s.IsEnabled() {
		return false
	}
	return dispatchLocal(s.Bounds(), s.cfg.items, ctx, e)
}

// AccessibilityRole reports a navigation landmark.
func (s *SideNavWidget) AccessibilityRole() a11y.Role { return a11y.RoleNavigation }

// AccessibilityLabel returns a label for the navigation landmark.
func (s *SideNavWidget) AccessibilityLabel() string { return "Navigation" }

// AccessibilityHint returns an empty string.
func (s *SideNavWidget) AccessibilityHint() string { return "" }

// AccessibilityValue returns an empty string.
func (s *SideNavWidget) AccessibilityValue() string { return "" }

// AccessibilityState reports visibility.
func (s *SideNavWidget) AccessibilityState() a11y.State {
	return a11y.State{Hidden: !s.IsVisible()}
}

// AccessibilityActions returns no actions.
func (s *SideNavWidget) AccessibilityActions() []a11y.Action { return nil }
