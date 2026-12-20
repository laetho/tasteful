package component

import (
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// FieldOption configures a [Field].
type FieldOption func(*fieldConfig)

type fieldConfig struct {
	label      string
	control    widget.Widget
	hint       string
	errText    string
	required   bool
	labelQuiet bool
	gap        float32
}

// FieldLabel sets the label rendered above the control.
func FieldLabel(s string) FieldOption {
	return func(c *fieldConfig) { c.label = s }
}

// FieldLabelQuiet renders the label in the secondary quiet style — regular
// weight at the secondary size in the secondary text colour — instead of the
// default bold primary label. It is for fields whose label is auxiliary rather
// than the control's primary heading.
func FieldLabelQuiet() FieldOption {
	return func(c *fieldConfig) { c.labelQuiet = true }
}

// FieldControl sets the input widget wrapped by the field.
func FieldControl(w widget.Widget) FieldOption {
	return func(c *fieldConfig) { c.control = w }
}

// FieldHint sets the helper text shown under the control.
func FieldHint(s string) FieldOption {
	return func(c *fieldConfig) { c.hint = s }
}

// FieldError sets the error text shown under the control; it takes
// precedence over the hint.
func FieldError(s string) FieldOption {
	return func(c *fieldConfig) { c.errText = s }
}

// FieldRequired marks the label with a required indicator.
func FieldRequired(v bool) FieldOption {
	return func(c *fieldConfig) { c.required = v }
}

// FieldGap sets the vertical spacing between the label, the control and any
// hint/error text (default [tasteful.SpaceXSM]).
func FieldGap(v float32) FieldOption {
	return func(c *fieldConfig) { c.gap = v }
}

// Field wraps a control with a label, an optional required marker, and a
// hint or error message.
func Field(theme *tasteful.Theme, opts ...FieldOption) *primitives.BoxWidget {
	cs := colorsOf(theme)
	cfg := fieldConfig{gap: tasteful.SpaceXSM}
	for _, opt := range opts {
		opt(&cfg)
	}

	children := make([]widget.Widget, 0, 3)
	if cfg.label != "" {
		labelColor := cs.Text
		if cfg.labelQuiet {
			labelColor = cs.TextSecondary
		}
		labelText := primitives.Text(cfg.label).FontSize(theme.FontSize(tasteful.SizeSecondary)).Color(labelColor)
		if !cfg.labelQuiet {
			labelText = labelText.Bold()
		}
		labelParts := []widget.Widget{labelText}
		if cfg.required {
			labelParts = append(labelParts, primitives.Text("*").FontSize(theme.FontSize(tasteful.SizeSecondary)).Color(cs.Danger))
		}
		// fieldMarkerGap scales with the theme's TextScale. The required
		// asterisk's glyph carries a small left bearing, so a fixed tiny gap
		// (SpaceXXS) crowds — and at a raised desktop text size overlaps — the
		// label's last glyph. Scaling the gap keeps a clear, proportional
		// space while staying tight enough not to read as a separate word.
		children = append(children, primitives.HBox(labelParts...).Gap(fieldMarkerGap(theme)))
	}
	if cfg.control != nil {
		children = append(children, cfg.control)
	}
	switch {
	case cfg.errText != "":
		// Helper text wraps so a long message stays inside the field at narrow
		// widths instead of clipping (primitives.Text never wraps).
		children = append(children, richWrappedText(theme, cfg.errText, tasteful.SizeHint, cs.Danger, false))
	case cfg.hint != "":
		children = append(children, richWrappedText(theme, cfg.hint, tasteful.SizeHint, cs.TextSecondary, false))
	}

	return primitives.Box(children...).Gap(cfg.gap).CrossAlign(primitives.CrossAxisStart)
}
