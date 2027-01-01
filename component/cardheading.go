package component

import (
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// cardHeadingBadgeSize is the diameter of the circular accent badge that leads a
// card heading.
const cardHeadingBadgeSize float32 = 36

// cardHeadingIconScale is the fraction of the badge diameter the icon occupies,
// so the glyph sits centered with a comfortable margin inside the circle.
const cardHeadingIconScale float32 = 0.5

// CardHeadingOption configures a [CardHeading].
type CardHeadingOption func(*cardHeadingConfig)

// cardHeadingConfig holds the resolved card-heading settings.
type cardHeadingConfig struct {
	set IconSet
}

// CardHeadingIconSet sets the icon set the heading resolves its icon from.
// Defaults to the gogpu/ui built-in set; pass [phosphor.Set] for the bundled
// Phosphor set.
func CardHeadingIconSet(set IconSet) CardHeadingOption {
	return func(c *cardHeadingConfig) { c.set = set }
}

// CardHeading builds a card header in the Train-style configuration look: a
// leading circular accent badge with an icon, a bold title, and a muted
// subtitle beneath it.
//
//	component.CardHeading(theme, "database", "Dataset", "Select or upload training data")
//
// It is meant to be passed to [Card] via [CardHeader] so the heading reads as
// the card's top section. iconName is resolved from the configured icon set
// (the gogpu/ui built-in set by default); pass [CardHeadingIconSet] to use a
// custom set such as the bundled Phosphor set.
func CardHeading(theme *tasteful.Theme, iconName string, title, subtitle string, opts ...CardHeadingOption) widget.Widget {
	cfg := cardHeadingConfig{set: icon.DefaultRegistry()}
	for _, opt := range opts {
		opt(&cfg)
	}
	cs := colorsOf(theme)
	data, _ := cfg.set.Get(iconName)
	badge := &cardBadgeWidget{
		data: data,
		bg:   cs.Accent,
		fg:   cs.AccentText,
		size: cardHeadingBadgeSize,
	}
	text := primitives.Box(
		primitives.Text(title).FontSize(theme.FontSize(tasteful.SizeTitle)).Bold().Color(cs.Text),
		Paragraph(theme, subtitle, ParagraphSize(tasteful.SizeSecondary), ParagraphColor(cs.TextSecondary)),
	).Gap(2).CrossAlign(primitives.CrossAxisStart)
	return primitives.HBox(badge, text).Gap(12).CrossAlign(primitives.CrossAxisCenter)
}

// cardBadgeWidget draws a circular accent badge with a centered icon.
type cardBadgeWidget struct {
	widget.WidgetBase
	data icon.IconData
	bg   widget.Color
	fg   widget.Color
	size float32
}

// Layout returns the fixed badge size.
func (b *cardBadgeWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	return c.Constrain(geometry.Sz(b.size, b.size))
}

// Draw paints the circle and the centered icon.
func (b *cardBadgeWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	r := b.Bounds()
	if r.IsEmpty() {
		return
	}
	canvas.DrawRoundRect(r, b.bg, r.Width()/2)
	if b.data.Name == "" && len(b.data.Ops) == 0 && b.data.SVGData == "" {
		return
	}
	iconSize := r.Width() * cardHeadingIconScale
	iconBounds := geometry.NewRect(
		r.Min.X+(r.Width()-iconSize)/2,
		r.Min.Y+(r.Height()-iconSize)/2,
		iconSize, iconSize,
	)
	tasteful.DrawIcon(canvas, b.data, iconBounds, b.fg)
}

// Event does not consume input.
func (b *cardBadgeWidget) Event(widget.Context, event.Event) bool { return false }
