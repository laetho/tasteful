package tasteful

import (
	"github.com/gogpu/ui/core/badge"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// BadgePainter renders badges using the Tasteful design tokens.
//
// Tasteful uses the danger red for notification badges. In dot mode it
// draws a small filled circle; in count mode it draws a pill with the
// count label centered inside.
//
// If Theme is nil, BadgePainter falls back to the default Tasteful palette.
type BadgePainter struct {
	Theme *Theme // nil uses the default Tasteful fallback
}

// resolveColors returns the BadgeColorScheme derived from the painter's Theme.
// If Theme is nil, it returns the default Tasteful color scheme.
func (p BadgePainter) resolveColors() badge.BadgeColorScheme {
	if p.Theme == nil {
		return defaultBadgeColors
	}
	c := p.Theme.Colors
	return badge.BadgeColorScheme{
		Background:         c.Danger,
		Label:              c.AccentText,
		DisabledBackground: c.Text.WithAlpha(OpacityDisabledBg),
		DisabledLabel:      c.Text.WithAlpha(OpacityDisabledFg),
	}
}

// PaintBadge renders the badge. In dot mode it draws a small filled circle.
// In count mode it draws a pill with the count label centered inside.
func (p BadgePainter) PaintBadge(canvas widget.Canvas, ps badge.PaintState) {
	if ps.Bounds.IsEmpty() {
		return
	}

	colors := ps.ColorScheme
	if colors == (badge.BadgeColorScheme{}) {
		colors = p.resolveColors()
	}

	bg := colors.Background
	if ps.Disabled {
		bg = colors.DisabledBackground
	}
	bounds := ps.Bounds

	if ps.Dot {
		radius := min(bounds.Width(), bounds.Height()) / 2
		center := geometry.Pt(
			bounds.Min.X+bounds.Width()/2,
			bounds.Min.Y+bounds.Height()/2,
		)
		canvas.DrawCircle(center, radius, bg)
		return
	}

	// Count mode: pill background.
	radius := bounds.Height() / 2
	canvas.DrawRoundRect(bounds, bg, radius)

	if ps.Label != "" {
		labelColor := colors.Label
		if ps.Disabled {
			labelColor = colors.DisabledLabel
		}
		canvas.DrawText(ps.Label, bounds, badgeFontSize, labelColor, true, widget.TextAlignCenter)
	}
}

// defaultBadgeColors holds the default Tasteful color scheme for badges.
var defaultBadgeColors = badge.BadgeColorScheme{
	Background:         widget.Hex(0xC92A2A), // danger
	Label:              widget.Hex(0xFFFFFF), // accent-text
	DisabledBackground: widget.RGBA(0.106, 0.106, 0.122, 0.12),
	DisabledLabel:      widget.RGBA(0.106, 0.106, 0.122, 0.38),
}

// badgeFontSize is the count label font size.
const badgeFontSize float32 = SizeEyebrow

// Compile-time check.
var _ badge.Painter = BadgePainter{}
