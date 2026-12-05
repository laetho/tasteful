package component

import (
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful/theme"
)

// FieldOption configures a [Field].
type FieldOption func(*fieldConfig)

type fieldConfig struct {
	label    string
	control  widget.Widget
	hint     string
	errText  string
	required bool
}

// FieldLabel sets the label rendered above the control.
func FieldLabel(s string) FieldOption {
	return func(c *fieldConfig) { c.label = s }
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

// Field wraps a control with a label, an optional required marker, and a
// hint or error message.
func Field(theme *tasteful.Theme, opts ...FieldOption) *primitives.BoxWidget {
	cs := colorsOf(theme)
	cfg := fieldConfig{}
	for _, opt := range opts {
		opt(&cfg)
	}

	children := make([]widget.Widget, 0, 3)
	if cfg.label != "" {
		labelParts := []widget.Widget{
			primitives.Text(cfg.label).FontSize(tasteful.SizeSecondary).Bold().Color(cs.Text),
		}
		if cfg.required {
			labelParts = append(labelParts, primitives.Text("*").FontSize(tasteful.SizeSecondary).Color(cs.Danger))
		}
		children = append(children, primitives.HBox(labelParts...).Gap(2))
	}
	if cfg.control != nil {
		children = append(children, cfg.control)
	}
	switch {
	case cfg.errText != "":
		children = append(children, primitives.Text(cfg.errText).FontSize(tasteful.SizeHint).Color(cs.Danger))
	case cfg.hint != "":
		children = append(children, primitives.Text(cfg.hint).FontSize(tasteful.SizeHint).Color(cs.TextSecondary))
	}

	return primitives.Box(children...).Gap(6).CrossAlign(primitives.CrossAxisStart)
}
