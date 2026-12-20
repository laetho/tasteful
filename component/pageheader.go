package component

import (
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// richWrappedText builds a word-wrapping, single-colour line via
// tasteful.RichText. It is the wrapping primitive for compositions that draw
// prose, since primitives.Text never wraps.
func richWrappedText(theme *tasteful.Theme, text string, size float32, color widget.Color, bold bool) widget.Widget {
	if text == "" {
		return nil
	}
	return tasteful.RichText([]tasteful.Run{{Text: text, Color: color, HasColor: true}}, theme, size, bold)
}

// pageHeaderConfig holds the resolved options for a [PageHeader].
type pageHeaderConfig struct {
	title    string
	subtitle string
	above    widget.Widget
	actions  []widget.Widget
	below    widget.Widget
	gap      float32
}

// PageHeaderOption configures a [PageHeader].
type PageHeaderOption func(*pageHeaderConfig)

// PageHeaderTitle sets the page title (rendered bold at the heading size).
func PageHeaderTitle(s string) PageHeaderOption {
	return func(c *pageHeaderConfig) { c.title = s }
}

// PageHeaderSubtitle sets the optional subtitle, rendered in the secondary
// colour and wrapped to the available width.
func PageHeaderSubtitle(s string) PageHeaderOption {
	return func(c *pageHeaderConfig) { c.subtitle = s }
}

// PageHeaderAbove sets a slot rendered above the title, for an eyebrow or a
// breadcrumb trail that introduces the page. It sits tight above the title
// ([tasteful.SpaceXS]) so it reads as part of the header rather than a separate
// section.
func PageHeaderAbove(w widget.Widget) PageHeaderOption {
	return func(c *pageHeaderConfig) { c.above = w }
}

// PageHeaderActions appends right-aligned trailing actions. At narrow widths
// they wrap below the title instead of crowding it.
func PageHeaderActions(actions ...widget.Widget) PageHeaderOption {
	return func(c *pageHeaderConfig) { c.actions = append(c.actions, actions...) }
}

// PageHeaderBelow sets a slot rendered underneath the title row, for tabs, a
// chip group, or a secondary toolbar.
func PageHeaderBelow(w widget.Widget) PageHeaderOption {
	return func(c *pageHeaderConfig) { c.below = w }
}

// PageHeaderGap sets the vertical spacing between rows (default
// [tasteful.SpaceS]).
func PageHeaderGap(v float32) PageHeaderOption {
	return func(c *pageHeaderConfig) {
		if v >= 0 {
			c.gap = v
		}
	}
}

// PageHeader is the Tasteful page header: an optional above slot (an eyebrow or
// breadcrumb trail that introduces the page), a bold title at the page-title
// size, an optional secondary subtitle that wraps, right-aligned trailing
// actions that wrap below at narrow widths, and an optional below slot (tabs or
// a chip group) on one consistent baseline.
//
// The title sits above the body text so it can balance the header actions
// rather than being outweighed by them. Header actions should therefore use
// compact (small) buttons — e.g. `button.SizeOpt(button.Small)` — which sit at
// the standard control height and read as a secondary row against the larger
// title.
//
//	component.PageHeader(theme,
//		component.PageHeaderTitle("Models"),
//		component.PageHeaderSubtitle("Prompts and parameters for your agents."),
//		component.PageHeaderActions(component.Button(theme, button.TextOpt("New"))),
//		component.PageHeaderBelow(chipGroup),
//	)
func PageHeader(theme *tasteful.Theme, opts ...PageHeaderOption) *PageHeaderWidget {
	cfg := pageHeaderConfig{gap: tasteful.SpaceS}
	for _, opt := range opts {
		opt(&cfg)
	}
	p := &PageHeaderWidget{theme: theme, cfg: cfg, cs: colorsOf(theme)}
	p.SetVisible(true)
	p.SetEnabled(true)
	return p
}

// PageHeaderWidget is the [PageHeader] implementation.
type PageHeaderWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   pageHeaderConfig
	cs    tasteful.ColorScheme

	children []widget.Widget
	placed   []placedChild
}

// placedChild keeps a child widget next to its local-space rect so Draw can
// use the rect from the last Layout without touching the child's own bounds.
type placedChild struct {
	w widget.Widget
	r geometry.Rect
}

// Layout measures the above slot, title, subtitle, actions and below slot,
// decides whether the actions fit beside the title (else they wrap below), and
// returns the stretched width and stacked height.
func (p *PageHeaderWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	maxW := c.MaxWidth
	if maxW <= 0 || maxW >= geometry.Infinity {
		maxW = bounded(maxW, 640)
	}
	gap := p.cfg.gap

	title := richWrappedText(p.theme, p.cfg.title, p.theme.FontSize(tasteful.SizePageTitle), p.cs.Text, true)
	var subtitle widget.Widget
	if p.cfg.subtitle != "" {
		subtitle = richWrappedText(p.theme, p.cfg.subtitle, p.theme.FontSize(tasteful.SizeBody), p.cs.TextSecondary, false)
	}

	// Measure the text column at the full width (this is the widest it can be).
	textW, textH := p.measureColumn(ctx, title, subtitle, maxW, gap)
	titleH := textH
	if subtitle != nil {
		titleH = p.measureWidget(ctx, title, maxW).Height + gap + p.measureWidget(ctx, subtitle, maxW).Height
	}

	// Measure the actions row at natural size.
	var actionsW, actionsH float32
	if len(p.cfg.actions) > 0 {
		aw, ah := p.measureRow(ctx, p.cfg.actions, maxW)
		actionsW, actionsH = aw, ah
	}

	wrapActions := false
	if actionsW > 0 && maxW < geometry.Infinity && textW+gap+actionsW > maxW {
		wrapActions = true
	}

	textMaxW := maxW
	if !wrapActions && actionsW > 0 {
		textMaxW = maxW - actionsW - gap
	}
	textW, textH = p.measureColumn(ctx, title, subtitle, textMaxW, gap)

	x := float32(0)
	y := float32(0)
	p.placed = p.placed[:0]
	p.children = p.children[:0]

	// Above slot: an eyebrow/breadcrumb sits tight above the title so it reads
	// as part of the header, then the title block is pushed below it.
	contentTop := float32(0)
	if p.cfg.above != nil {
		aboveSize := p.measureWidget(ctx, p.cfg.above, maxW)
		p.place(ctx, p.cfg.above, geometry.NewRect(0, 0, aboveSize.Width, aboveSize.Height))
		contentTop = aboveSize.Height + tasteful.SpaceXS
	}
	y += contentTop

	// Text column.
	p.place(ctx, title, geometry.NewRect(x, y, textW, titleH))
	y += titleH
	if subtitle != nil {
		sh := p.measureWidget(ctx, subtitle, textMaxW).Height
		p.place(ctx, subtitle, geometry.NewRect(x, y, textW, sh))
		y += sh
	}

	// Actions: beside the title line, or wrapped below the column.
	topH := y
	if actionsW > 0 {
		if wrapActions {
			ax := float32(0)
			ay := topH + gap
			for _, a := range p.cfg.actions {
				size := p.measureWidget(ctx, a, maxW)
				p.place(ctx, a, geometry.NewRect(ax, ay, size.Width, size.Height))
				ax += size.Width + gap
			}
			topH = ay + actionsH
		} else {
			// Right-align against the title line, centred on it.
			ay := contentTop + (titleH-actionsH)/2
			if ay < contentTop {
				ay = contentTop
			}
			ax := maxW - actionsW
			for _, a := range p.cfg.actions {
				size := p.measureWidget(ctx, a, maxW)
				p.place(ctx, a, geometry.NewRect(ax, ay, size.Width, size.Height))
				ax += size.Width + gap
			}
		}
	}

	// Below slot.
	belowH := float32(0)
	if p.cfg.below != nil {
		size := p.measureWidget(ctx, p.cfg.below, maxW)
		p.place(ctx, p.cfg.below, geometry.NewRect(0, topH+gap, size.Width, size.Height))
		belowH = size.Height
	}

	totalH := topH
	if p.cfg.below != nil {
		totalH += gap + belowH
	}
	return c.Constrain(geometry.Sz(maxW, totalH))
}

// measureColumn measures the title and subtitle stack and returns its width and
// height for a given max width.
func (p *PageHeaderWidget) measureColumn(ctx widget.Context, title, subtitle widget.Widget, maxW, gap float32) (float32, float32) {
	if title == nil {
		return 0, 0
	}
	ts := p.measureWidget(ctx, title, maxW)
	w, h := ts.Width, ts.Height
	if subtitle != nil {
		ss := p.measureWidget(ctx, subtitle, maxW)
		if ss.Width > w {
			w = ss.Width
		}
		h += gap + ss.Height
	}
	return w, h
}

// measureWidget measures a single child at the given max width.
func (p *PageHeaderWidget) measureWidget(ctx widget.Context, w widget.Widget, maxW float32) geometry.Size {
	if w == nil {
		return geometry.Size{}
	}
	loose := geometry.Constraints{MaxWidth: maxW, MaxHeight: geometry.Infinity}
	return widget.LayoutChild(w, ctx, loose)
}

// measureRow measures a horizontal row of widgets at their natural sizes.
func (p *PageHeaderWidget) measureRow(ctx widget.Context, ws []widget.Widget, maxW float32) (float32, float32) {
	var w, h float32
	for i, a := range ws {
		size := p.measureWidget(ctx, a, maxW)
		w += size.Width
		if i > 0 {
			w += p.cfg.gap
		}
		if size.Height > h {
			h = size.Height
		}
	}
	return w, h
}

// place records the child and its rect for drawing, and sets its bounds.
func (p *PageHeaderWidget) place(ctx widget.Context, w widget.Widget, r geometry.Rect) {
	if w == nil {
		return
	}
	if setter, ok := w.(interface{ SetBounds(geometry.Rect) }); ok {
		setter.SetBounds(r)
	}
	p.placed = append(p.placed, placedChild{w: w, r: r})
	p.children = append(p.children, w)
}

// Draw paints the children in the header's local space.
func (p *PageHeaderWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !p.IsVisible() {
		return
	}
	canvas.PushTransform(p.Bounds().Min)
	for _, pc := range p.placed {
		widget.StampScreenOrigin(pc.w, canvas)
		widget.DrawChild(pc.w, ctx, canvas)
	}
	canvas.PopTransform()
}

// Event forwards input to the header's children.
func (p *PageHeaderWidget) Event(ctx widget.Context, e event.Event) bool {
	if !p.IsVisible() || !p.IsEnabled() {
		return false
	}
	return dispatchLocal(p.Bounds(), p.children, ctx, e)
}

// Children exposes the header's children so keyboard focus traversal can reach
// the trailing actions and the below slot. Before the first Layout the title and
// subtitle widgets do not exist yet, so it reports the configured widgets; that
// is enough for a rebuild-time focus restore to find a keyed action.
func (p *PageHeaderWidget) Children() []widget.Widget {
	if len(p.children) > 0 {
		return p.children
	}
	out := make([]widget.Widget, 0, len(p.cfg.actions)+2)
	if p.cfg.above != nil {
		out = append(out, p.cfg.above)
	}
	out = append(out, p.cfg.actions...)
	if p.cfg.below != nil {
		out = append(out, p.cfg.below)
	}
	return out
}
