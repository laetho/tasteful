package component

import (
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// TagVariant selects a tag's semantic color.
type TagVariant int

const (
	// TagNeutral is the muted default.
	TagNeutral TagVariant = iota

	// TagAccent uses the theme accent color.
	TagAccent

	// TagSuccess uses the success color.
	TagSuccess

	// TagWarning uses the warning color.
	TagWarning

	// TagDanger uses the error color.
	TagDanger
)

// TagOption configures a [Tag].
type TagOption func(*tagConfig)

// tagConfig holds the resolved tag settings.
type tagConfig struct {
	variant   TagVariant
	removable bool
	onRemove  func()
	fontSize  float32
}

// TagVariantOpt selects the semantic color (default [TagNeutral]).
func TagVariantOpt(v TagVariant) TagOption {
	return func(c *tagConfig) { c.variant = v }
}

// TagRemovable adds a "×" affordance that calls fn when clicked.
func TagRemovable(fn func()) TagOption {
	return func(c *tagConfig) {
		c.removable = true
		c.onRemove = fn
	}
}

// TagFontSize sets the label size in logical pixels (default 12).
func TagFontSize(v float32) TagOption {
	return func(c *tagConfig) {
		if v > 0 {
			c.fontSize = v
		}
	}
}

// Tag renders a small, fully rounded label.
//
// Unlike [Chip], a tag is not selectable: it labels or annotates something and
// only becomes interactive when it is removable.
//
//	component.Tag(theme, "production", component.TagVariantOpt(component.TagDanger))
func Tag(theme *tasteful.Theme, label string, opts ...TagOption) *primitives.BoxWidget {
	cs := colorsOf(theme)
	cfg := tagConfig{variant: TagNeutral, fontSize: tasteful.SizeSecondary}
	for _, opt := range opts {
		opt(&cfg)
	}
	cfg.fontSize = theme.FontSize(cfg.fontSize)

	fg, bg, border := tagColors(cs, cfg.variant)

	parts := []widget.Widget{
		primitives.Text(label).FontSize(cfg.fontSize).Color(fg),
	}
	if cfg.removable {
		parts = append(parts, Link(theme, "×", cfg.onRemove,
			LinkFontSize(cfg.fontSize),
			LinkColor(fg),
			LinkNoUnderline(),
		))
	}

	return primitives.Box(primitives.HBox(parts...).Gap(4)).
		PaddingXY(8, 3).
		Rounded(pillRadius(theme)).
		Background(bg).
		BorderStyle(1, border)
}

// tagColors resolves the foreground, background, and border colors for a
// variant.
func tagColors(cs tasteful.ColorScheme, v TagVariant) (fg, bg, border widget.Color) {
	switch v {
	case TagAccent:
		fg = cs.Accent
		return fg, fg.WithAlpha(0.12), fg.WithAlpha(0.30)
	case TagSuccess:
		fg = cs.SyncOK
		return fg, fg.WithAlpha(0.12), fg.WithAlpha(0.30)
	case TagWarning:
		fg = cs.SyncBusy
		return fg, fg.WithAlpha(0.12), fg.WithAlpha(0.30)
	case TagDanger:
		return cs.Danger, cs.DangerBg, cs.DangerBorder
	default:
		return cs.TextSecondary, cs.SurfaceVariant, cs.Divider
	}
}
