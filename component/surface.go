package component

import (
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// SurfaceVariant selects the visual treatment of a [Surface].
type SurfaceVariant int

const (
	// SurfacePlain draws the surface on the Theme Surface colour with no border
	// — a regular card-style container.
	SurfacePlain SurfaceVariant = iota

	// SurfaceRaised draws the surface on the Theme Surface colour with a
	// subtle border, for a raised panel above the window background.
	SurfaceRaised

	// SurfaceInset draws the surface on the Theme SurfaceVariant colour with no
	// border, for a recessed well that reads as a field group or inset area.
	SurfaceInset
)

// surfaceConfig holds the resolved options for a [Surface].
type surfaceConfig struct {
	variant  SurfaceVariant
	padding  float32
	gap      float32
	children []widget.Widget
	title    string
}

// SurfaceOption configures a [Surface].
type SurfaceOption func(*surfaceConfig)

// SurfaceVariantOpt selects the surface variant (default [SurfacePlain]).
func SurfaceVariantOpt(v SurfaceVariant) SurfaceOption {
	return func(c *surfaceConfig) { c.variant = v }
}

// SurfacePadding sets the inner padding in logical pixels (default
// [tasteful.SpaceM]).
func SurfacePadding(v float32) SurfaceOption {
	return func(c *surfaceConfig) {
		if v >= 0 {
			c.padding = v
		}
	}
}

// SurfaceGap sets the vertical spacing between children (default
// [tasteful.SpaceM]).
func SurfaceGap(v float32) SurfaceOption {
	return func(c *surfaceConfig) {
		if v >= 0 {
			c.gap = v
		}
	}
}

// SurfaceTitle sets an optional plain-text heading rendered above the children.
func SurfaceTitle(s string) SurfaceOption {
	return func(c *surfaceConfig) { c.title = s }
}

// SurfaceChildren appends widgets to the surface body, in reading order.
func SurfaceChildren(children ...widget.Widget) SurfaceOption {
	return func(c *surfaceConfig) { c.children = append(c.children, children...) }
}

// Surface is the Tasteful section container: one card-like surface that
// replaces the per-app card/field-group helpers whose padding and radii drift.
// It holds an optional heading and a body of children on a single background
// with one consistent radius.
//
//	component.Surface(theme,
//		component.SurfaceVariantOpt(component.SurfaceRaised),
//		component.SurfaceTitle("Appearance"),
//		component.SurfaceChildren(
//			component.Button(theme, button.TextOpt("Primary")),
//		),
//	)
func Surface(theme *tasteful.Theme, opts ...SurfaceOption) *primitives.BoxWidget {
	cs := colorsOf(theme)
	cfg := surfaceConfig{padding: tasteful.SpaceM, gap: tasteful.SpaceM}
	for _, opt := range opts {
		opt(&cfg)
	}

	parts := make([]widget.Widget, 0, len(cfg.children)+1)
	if cfg.title != "" {
		parts = append(parts, primitives.Text(cfg.title).
			FontSize(theme.FontSize(tasteful.SizePanelTitle)).Bold().Color(cs.Text))
	}
	parts = append(parts, cfg.children...)

	bg := cs.Surface
	border := false
	switch cfg.variant {
	case SurfaceInset:
		bg = cs.SurfaceVariant
	case SurfaceRaised:
		bg = cs.Surface
		border = true
	default: // SurfacePlain
		bg = cs.Surface
	}

	// Box defaults to CrossAxisStart, which lets each child keep its natural
	// width. A surface must hand every child the full content width so a
	// wrapping body fills the surface and breaks at its edge instead of at a
	// narrower natural width (which clips mid-word at 420px).
	box := primitives.Box(parts...).
		Padding(cfg.padding).
		Gap(cfg.gap).
		CrossAlign(primitives.CrossAxisStretch).
		Background(bg).
		Rounded(cardRadius(theme))
	if border {
		box = box.BorderStyle(1, cs.Divider)
	}
	return box
}
