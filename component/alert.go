package component

import (
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// AlertVariant selects an alert's semantic color.
type AlertVariant int

const (
	// AlertInfo is the neutral, informational variant (default).
	AlertInfo AlertVariant = iota

	// AlertSuccess confirms that an operation completed.
	AlertSuccess

	// AlertWarning flags a condition that needs attention.
	AlertWarning

	// AlertDanger reports an error or destructive outcome.
	AlertDanger
)

// AlertOption configures an [Alert].
type AlertOption func(*alertConfig)

// alertConfig holds the resolved alert settings.
type alertConfig struct {
	variant   AlertVariant
	title     string
	text      string
	icon      widget.Widget
	action    widget.Widget
	onDismiss func()
}

// AlertTitle sets the bold heading line.
func AlertTitle(s string) AlertOption {
	return func(c *alertConfig) { c.title = s }
}

// AlertText sets the secondary body line.
func AlertText(s string) AlertOption {
	return func(c *alertConfig) { c.text = s }
}

// AlertVariantOpt selects the semantic color (default [AlertInfo]).
func AlertVariantOpt(v AlertVariant) AlertOption {
	return func(c *alertConfig) { c.variant = v }
}

// AlertIconWidget shows a leading icon, typically
// component.Icon(theme, "check", icon.Size(component.IconSizeLG)).
func AlertIconWidget(w widget.Widget) AlertOption {
	return func(c *alertConfig) { c.icon = w }
}

// AlertAction adds a widget below the text, usually a link or small button.
func AlertAction(w widget.Widget) AlertOption {
	return func(c *alertConfig) { c.action = w }
}

// AlertDismissible adds a close affordance that calls fn when clicked.
func AlertDismissible(fn func()) AlertOption {
	return func(c *alertConfig) { c.onDismiss = fn }
}

// Alert renders an inline message on a tinted, rounded surface.
//
//	component.Alert(theme,
//		component.AlertVariantOpt(component.AlertDanger),
//		component.AlertTitle("Deploy failed"),
//		component.AlertText("The build step exited with status 1."),
//		component.AlertIconWidget(component.Icon(theme, "close", icon.Size(component.IconSizeLG))),
//	)
func Alert(theme *tasteful.Theme, opts ...AlertOption) *primitives.BoxWidget {
	cs := colorsOf(theme)
	cfg := alertConfig{}
	for _, opt := range opts {
		opt(&cfg)
	}

	fg, bg, border := alertColors(cs, cfg.variant)

	body := make([]widget.Widget, 0, 3)
	if cfg.title != "" {
		body = append(body, primitives.Text(cfg.title).FontSize(theme.FontSize(tasteful.SizeBody)).Bold().Color(fg))
	}
	if cfg.text != "" {
		body = append(body, Paragraph(theme, cfg.text, ParagraphSize(tasteful.SizeSecondary), ParagraphSecondary()))
	}
	if cfg.action != nil {
		body = append(body, cfg.action)
	}
	content := primitives.VBox(body...).Gap(4)

	row := make([]widget.Widget, 0, 3)
	if cfg.icon != nil {
		row = append(row, cfg.icon)
	}
	row = append(row, primitives.Expanded(content))
	if cfg.onDismiss != nil {
		row = append(row, Link(theme, "×", cfg.onDismiss,
			LinkFontSize(15),
			LinkColor(cs.TextSecondary),
			LinkNoUnderline(),
		))
	}

	return primitives.Box(primitives.HBox(row...).Gap(10)).
		Padding(12).
		Rounded(cardRadius(theme)).
		Background(bg).
		BorderStyle(1, border)
}

// alertColors resolves the foreground, background, and border colors for a
// variant.
func alertColors(cs tasteful.ColorScheme, v AlertVariant) (fg, bg, border widget.Color) {
	switch v {
	case AlertSuccess:
		fg = cs.SyncOK
		return fg, fg.WithAlpha(0.10), fg.WithAlpha(0.30)
	case AlertWarning:
		fg = cs.SyncBusy
		return fg, fg.WithAlpha(0.10), fg.WithAlpha(0.30)
	case AlertDanger:
		return cs.Danger, cs.DangerBg, cs.DangerBorder
	default:
		fg = cs.Accent
		return fg, fg.WithAlpha(0.10), fg.WithAlpha(0.30)
	}
}
