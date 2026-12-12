package component

import (
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// CardOption configures a [Card].
type CardOption func(*cardConfig)

// cardConfig holds the resolved card settings.
type cardConfig struct {
	title      string
	header     widget.Widget
	body       []widget.Widget
	actions    []widget.Widget
	padding    float32
	gap        float32
	shadow     int
	border     bool
	background widget.Color
	hasBG      bool
}

// CardTitle sets a plain-text card heading.
func CardTitle(s string) CardOption {
	return func(c *cardConfig) { c.title = s }
}

// CardHeader sets a custom heading widget, replacing [CardTitle].
func CardHeader(w widget.Widget) CardOption {
	return func(c *cardConfig) { c.header = w }
}

// CardBody appends widgets to the card body.
func CardBody(children ...widget.Widget) CardOption {
	return func(c *cardConfig) { c.body = append(c.body, children...) }
}

// CardActions appends widgets to a right-aligned action row at the bottom.
func CardActions(actions ...widget.Widget) CardOption {
	return func(c *cardConfig) { c.actions = append(c.actions, actions...) }
}

// CardPadding sets the inner padding in logical pixels (default 16).
func CardPadding(v float32) CardOption {
	return func(c *cardConfig) {
		if v >= 0 {
			c.padding = v
		}
	}
}

// CardGap sets the spacing between card sections (default 12).
func CardGap(v float32) CardOption {
	return func(c *cardConfig) {
		if v >= 0 {
			c.gap = v
		}
	}
}

// CardShadow sets the elevation shadow level (default 1; 0 for none).
func CardShadow(level int) CardOption {
	return func(c *cardConfig) {
		if level >= 0 {
			c.shadow = level
		}
	}
}

// CardBorder shows or hides the one-pixel outline (shown by default).
func CardBorder(show bool) CardOption {
	return func(c *cardConfig) { c.border = show }
}

// CardBackground overrides the card surface color.
func CardBackground(color widget.Color) CardOption {
	return func(c *cardConfig) {
		c.background = color
		c.hasBG = true
	}
}

// Card is the Tasteful surface container: rounded corners, a subtle border,
// an optional shadow, and consistent padding and section spacing.
//
//	component.Card(theme,
//		component.CardTitle("Deployment"),
//		component.CardBody(primitives.Text("All checks passed.")),
//		component.CardActions(
//			component.Button(theme, button.TextOpt("Rollback")),
//			component.Button(theme, button.TextOpt("Deploy")),
//		),
//	)
//
// A Card is an opaque surface, so to make one clickable wrap it in a
// [Pressable] with [PressableOverlay] to draw the hover/press fill over the
// card:
//
//	component.Pressable(theme,
//		component.Card(theme, component.CardTitle("Run"), component.CardBody(...)),
//		component.PressableOverlay(),
//		component.PressableOnClick(func() { run(id) }),
//	)
func Card(theme *tasteful.Theme, opts ...CardOption) *primitives.BoxWidget {
	cs := colorsOf(theme)
	cfg := cardConfig{padding: 16, gap: 12, shadow: 1, border: true}
	for _, opt := range opts {
		opt(&cfg)
	}

	parts := make([]widget.Widget, 0, len(cfg.body)+2)
	if cfg.header != nil {
		parts = append(parts, cfg.header)
	}
	if cfg.title != "" {
		parts = append(parts, primitives.Text(cfg.title).FontSize(theme.FontSize(tasteful.SizeTitle)).Bold().Color(cs.Text))
	}
	for _, w := range cfg.body {
		parts = append(parts, wrapBodyText(theme, w))
	}

	if len(cfg.actions) > 0 {
		row := make([]widget.Widget, 0, len(cfg.actions)+1)
		row = append(row, primitives.Expanded(primitives.Box()))
		row = append(row, cfg.actions...)
		parts = append(parts, primitives.HBox(row...).Gap(8))
	}

	bg := cs.Surface
	if cfg.hasBG {
		bg = cfg.background
	}

	box := primitives.Box(parts...).
		Padding(cfg.padding).
		Gap(cfg.gap).
		Background(bg).
		Rounded(cardRadius(theme))
	if cfg.border {
		box = box.BorderStyle(1, cs.Divider)
	}
	if cfg.shadow > 0 {
		box = box.ShadowLevel(cfg.shadow)
	}
	return box
}

// wrapBodyText converts a plain primitives text widget in a card body into a
// [Paragraph] so it wraps at narrow widths instead of clipping, preserving the
// widget's font size, weight and explicit colour. Non-text widgets pass through
// unchanged.
func wrapBodyText(theme *tasteful.Theme, w widget.Widget) widget.Widget {
	tw, ok := w.(*primitives.TextWidget)
	if !ok {
		return w
	}
	style := tw.Style()
	opts := []ParagraphOption{ParagraphSize(style.FontSize)}
	if style.Bold {
		opts = append(opts, ParagraphBold())
	}
	if style.Color != widget.ColorBlack {
		opts = append(opts, ParagraphColor(style.Color))
	}
	return Paragraph(theme, tw.Content(), opts...)
}
