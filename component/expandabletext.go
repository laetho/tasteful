package component

import (
	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// ExpandableTextOption configures an [ExpandableText].
type ExpandableTextOption func(*expandableTextConfig)

// expandableTextConfig holds the resolved options for an [ExpandableText].
type expandableTextConfig struct {
	maxLines  int
	mono      bool
	fontSize  float32
	color     widget.Color
	hasColor  bool
	expanded  bool
	onToggle  func(bool)
	showLabel string
	hideLabel string
	linkSize  float32
	hasLinkSz bool
}

// ExpandableTextMaxLines sets the line clamp applied to the collapsed text
// (default 4). Text that wraps to more lines than this offers a toggle; text
// that fits is shown in full with no toggle.
func ExpandableTextMaxLines(n int) ExpandableTextOption {
	return func(c *expandableTextConfig) {
		if n > 0 {
			c.maxLines = n
		}
	}
}

// ExpandableTextMono renders the text in the theme's monospace code style (a
// tinted run on a code background), matching the code text used for commands
// and paths across the UI.
func ExpandableTextMono() ExpandableTextOption {
	return func(c *expandableTextConfig) { c.mono = true }
}

// ExpandableTextFontSize sets the text size in logical pixels (default
// [tasteful.SizeTitle]).
func ExpandableTextFontSize(v float32) ExpandableTextOption {
	return func(c *expandableTextConfig) {
		if v > 0 {
			c.fontSize = v
		}
	}
}

// ExpandableTextColor sets the resting text colour (default: the theme's
// primary text colour).
func ExpandableTextColor(color widget.Color) ExpandableTextOption {
	return func(c *expandableTextConfig) {
		c.color = color
		c.hasColor = true
	}
}

// ExpandableTextExpanded controls whether the text starts expanded (the full
// text shown, no clamp). Default is collapsed.
func ExpandableTextExpanded(v bool) ExpandableTextOption {
	return func(c *expandableTextConfig) { c.expanded = v }
}

// ExpandableTextOnToggle sets the callback invoked when the toggle is
// activated, with the new expanded state.
func ExpandableTextOnToggle(fn func(bool)) ExpandableTextOption {
	return func(c *expandableTextConfig) { c.onToggle = fn }
}

// ExpandableTextToggleLabels sets the collapsed and expanded toggle labels.
// The defaults are "Show more" and "Show less".
func ExpandableTextToggleLabels(show, hide string) ExpandableTextOption {
	return func(c *expandableTextConfig) {
		if show != "" {
			c.showLabel = show
		}
		if hide != "" {
			c.hideLabel = hide
		}
	}
}

// ExpandableTextToggleFontSize sets the toggle label size in logical pixels
// (default: the text font size).
func ExpandableTextToggleFontSize(v float32) ExpandableTextOption {
	return func(c *expandableTextConfig) {
		if v > 0 {
			c.linkSize = v
			c.hasLinkSz = true
		}
	}
}

// ExpandableText renders a text block that wraps onto as many lines as it
// needs but clamps the *collapsed* view to [ExpandableTextMaxLines] lines.
// When the text wraps past the clamp it offers a Link toggle ("Show more" /
// "Show less") that reveals the full text.
//
// Whether the toggle is needed is decided at layout time from the width the
// widget is actually given: the text is measured with and without the clamp at
// the same width, and a taller uncapped block means the clamp is engaged. This
// tracks the real card width, so a block that fits at a wide size wraps more at
// a narrow one and then offers the toggle.
//
// The wrapped text is drawn with [tasteful.RichText] (the wrapping text
// primitive; [github.com/gogpu/ui/primitives].Text draws a single line and
// clips). When [ExpandableTextMono] is set the run is drawn in the theme's code
// style, matching the command/path text used elsewhere. The [component.Link]
// toggle is stamped with a screen origin and receives translated pointer events
// so it is clickable through the window's hit-testing.
//
//	component.ExpandableText(theme, cmd,
//		component.ExpandableTextMono(),
//		component.ExpandableTextMaxLines(4),
//	)
func ExpandableText(theme *tasteful.Theme, text string, opts ...ExpandableTextOption) widget.Widget {
	cs := colorsOf(theme)
	cfg := expandableTextConfig{
		maxLines:  4,
		fontSize:  tasteful.SizeTitle,
		color:     cs.Text,
		hasColor:  true,
		showLabel: "Show more",
		hideLabel: "Show less",
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	// The text font size is scaled here; the toggle Link scales its own size in
	// Link(), so keep cfg.linkSize as a raw logical size for LinkFontSize.
	rawSize := cfg.fontSize
	cfg.fontSize = theme.FontSize(rawSize)
	if !cfg.hasLinkSz {
		cfg.linkSize = rawSize
	}
	e := &expandableText{theme: theme, cfg: cfg, text: text, expanded: cfg.expanded}
	e.buildText()
	e.SetVisible(true)
	e.SetEnabled(true)
	return e
}

// expandableText is the [ExpandableText] implementation. The text and (when
// needed) the toggle are laid out with local bounds; the toggle is a [Link], so
// it must have its screen origin stamped during Draw and its pointer events
// translated, like every other container that hosts an interactive child.
type expandableText struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   expandableTextConfig
	text  string

	display widget.Widget // wrapping RichText for the (possibly clamped) text
	probe   widget.Widget // single-line RichText used to measure the line height
	label   string        // current toggle label for the non-reactive Link

	link        widget.Widget // the Show/Hide Link; nil until needed
	expanded    bool
	needsToggle bool
	lineH       float32
}

var _ widget.Widget = (*expandableText)(nil)
var _ a11y.Accessible = (*expandableText)(nil)

// buildText constructs the wrapping display and the single-line probe. The
// probe shares the theme and size so its measured height is exactly one line of
// the display, giving the clamp height without a hand-rolled line-height guess.
func (e *expandableText) buildText() {
	run := tasteful.Run{Text: e.text, Color: e.cfg.color, HasColor: true}
	if e.cfg.mono {
		run.Code = true
	}
	e.display = tasteful.RichText([]tasteful.Run{run}, e.theme, e.cfg.fontSize, false)
	e.probe = tasteful.RichText([]tasteful.Run{{Text: "x"}}, e.theme, e.cfg.fontSize, false)
}

// toggleLabel returns the label for the current (expanded or collapsed) state.
func (e *expandableText) toggleLabel() string {
	if e.expanded {
		return e.cfg.hideLabel
	}
	return e.cfg.showLabel
}

// linkWidget returns the toggle, rebuilding the Link when its label changes
// (a Link's label is set at construction and is not reactive).
func (e *expandableText) linkWidget() widget.Widget {
	label := e.toggleLabel()
	if e.link == nil || e.label != label {
		e.link = Link(e.theme, label, func() { e.toggle() }, LinkFontSize(e.cfg.linkSize))
		e.label = label
	}
	return e.link
}

// toggle flips the expanded state, notifies the callback, and marks the widget
// for a re-layout so the height change takes effect.
func (e *expandableText) toggle() {
	e.expanded = !e.expanded
	if e.cfg.onToggle != nil {
		e.cfg.onToggle(e.expanded)
	}
	e.MarkNeedsLayout()
	e.SetNeedsRedraw(true)
}

// Layout measures the wrapped text with and without the line clamp to decide
// whether the toggle is needed, then lays out the text (clamped when collapsed)
// and, when present, the toggle below it.
func (e *expandableText) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	loose := geometry.Constraints{MaxWidth: c.MaxWidth, MaxHeight: geometry.Infinity}

	full := widget.LayoutChild(e.display, ctx, loose)
	e.lineH = widget.LayoutChild(e.probe, ctx, loose).Height
	clampH := float32(e.cfg.maxLines) * e.lineH
	e.needsToggle = full.Height > clampH+0.5

	// Expanded shows everything; collapsed clamps to the clamp height.
	textH := full.Height
	if !e.expanded && e.needsToggle {
		textH = clampH
	}
	e.setChildBounds(e.display, geometry.NewRect(0, 0, full.Width, textH))

	w := full.Width
	h := textH
	if e.needsToggle {
		link := e.linkWidget() // builds (or refreshes) the Show/Hide toggle
		ls := widget.LayoutChild(link, ctx, loose)
		if ls.Width > w {
			w = ls.Width
		}
		e.setChildBounds(link, geometry.NewRect(0, textH+tasteful.SpaceXS, ls.Width, ls.Height))
		e.setChildVisible(link, true)
		h += tasteful.SpaceXS + ls.Height
	}
	e.SetBounds(geometry.NewRect(0, 0, w, h))
	return c.Constrain(geometry.Sz(w, h))
}

// Draw paints the text (clipped to its bounds) and, when present, the toggle,
// stamping each child's screen origin as a real frame does so the window can
// hit-test the toggle by screen bounds.
func (e *expandableText) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !e.IsVisible() {
		return
	}
	canvas.PushTransform(e.Bounds().Min)
	widget.StampScreenOrigin(e.display, canvas)
	widget.DrawChild(e.display, ctx, canvas)
	if e.needsToggle && e.childVisible(e.link) {
		widget.StampScreenOrigin(e.link, canvas)
		widget.DrawChild(e.link, ctx, canvas)
	}
	canvas.PopTransform()
}

// Event forwards pointer and key events to the toggle, translating positions to
// the widget's local space (the Link's bounds are local to this container).
func (e *expandableText) Event(ctx widget.Context, ev event.Event) bool {
	if !e.IsVisible() || !e.IsEnabled() || !e.needsToggle || e.link == nil {
		return false
	}
	return forwardTo(e.Bounds(), e.link, ctx, ev)
}

// Children exposes the visible child so focus traversal reaches the toggle.
func (e *expandableText) Children() []widget.Widget {
	if e.needsToggle && e.childVisible(e.link) {
		return []widget.Widget{e.display, e.link}
	}
	return []widget.Widget{e.display}
}

// setChildBounds sets a child's bounds, tolerating children whose concrete type
// does not expose SetBounds on the widget.Widget interface (it always does for
// the widgets used here).
func (e *expandableText) setChildBounds(ch widget.Widget, r geometry.Rect) {
	if s, ok := ch.(interface{ SetBounds(geometry.Rect) }); ok {
		s.SetBounds(r)
	}
}

func (e *expandableText) setChildVisible(ch widget.Widget, v bool) {
	if s, ok := ch.(interface{ SetVisible(bool) }); ok {
		s.SetVisible(v)
	}
}

func (e *expandableText) childVisible(ch widget.Widget) bool {
	if s, ok := ch.(interface{ IsVisible() bool }); ok {
		return s.IsVisible()
	}
	return false
}

// forwardTo translates a pointer event to local coordinates and forwards it to
// a single child; non-pointer events are forwarded as-is.
func forwardTo(bounds geometry.Rect, child widget.Widget, ctx widget.Context, ev event.Event) bool {
	local := ev
	switch e := ev.(type) {
	case *event.MouseEvent:
		l := *e
		l.Position = e.Position.Sub(bounds.Min)
		local = &l
	case *event.WheelEvent:
		l := *e
		l.Position = e.Position.Sub(bounds.Min)
		local = &l
	}
	return child.Event(ctx, local)
}

// AccessibilityRole reports a generic label region.
func (e *expandableText) AccessibilityRole() a11y.Role { return a11y.RoleLabel }

// AccessibilityLabel returns the text content.
func (e *expandableText) AccessibilityLabel() string { return e.text }

// AccessibilityHint returns an empty string.
func (e *expandableText) AccessibilityHint() string { return "" }

// AccessibilityValue returns an empty string.
func (e *expandableText) AccessibilityValue() string { return "" }

// AccessibilityState reports visibility.
func (e *expandableText) AccessibilityState() a11y.State {
	return a11y.State{Hidden: !e.IsVisible()}
}

// AccessibilityActions returns nil; the toggle is reached as a child.
func (e *expandableText) AccessibilityActions() []a11y.Action { return nil }
