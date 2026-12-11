package component

import (
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// emptyStateConfig holds the resolved options for an [EmptyState].
type emptyStateConfig struct {
	action  widget.Widget
	padding float32
}

// EmptyStateOption configures an [EmptyState].
type EmptyStateOption func(*emptyStateConfig)

// EmptyStateAction sets the action widget shown under the hint (for example a
// "Create" button or a link).
func EmptyStateAction(w widget.Widget) EmptyStateOption {
	return func(c *emptyStateConfig) { c.action = w }
}

// EmptyStatePadding sets the inner padding in logical pixels (default
// [tasteful.SpaceL]).
func EmptyStatePadding(v float32) EmptyStateOption {
	return func(c *emptyStateConfig) {
		if v >= 0 {
			c.padding = v
		}
	}
}

// EmptyState is the Tasteful empty state: a bold title, a secondary hint that
// wraps, and an optional action, centred in a soft padded column. Use it for a
// page or panel that has nothing to show yet.
//
//	component.EmptyState(theme, "No connections",
//		"Create a connection to start pulling data.",
//		component.EmptyStateAction(component.Button(theme, button.TextOpt("New connection"))),
//	)
func EmptyState(theme *tasteful.Theme, title, hint string, opts ...EmptyStateOption) widget.Widget {
	cs := colorsOf(theme)
	cfg := emptyStateConfig{padding: tasteful.SpaceL}
	for _, opt := range opts {
		opt(&cfg)
	}
	children := []widget.Widget{
		richWrappedText(theme, title, tasteful.SizePanelTitle, cs.Text, true),
	}
	if hint != "" {
		children = append(children, richWrappedText(theme, hint, tasteful.SizeSecondary, cs.TextSecondary, false))
	}
	if cfg.action != nil {
		children = append(children, cfg.action)
	}
	return primitives.VBox(children...).
		Gap(tasteful.SpaceM).
		CrossAlign(primitives.CrossAxisCenter).
		Padding(cfg.padding)
}

// loadingRowConfig holds the resolved options for a [LoadingRow].
type loadingRowConfig struct {
	size  float32
	label string
}

// LoadingRowOption configures a [LoadingRow].
type LoadingRowOption func(*loadingRowConfig)

// LoadingRowSize sets the spinner diameter in logical pixels (default 20).
func LoadingRowSize(v float32) LoadingRowOption {
	return func(c *loadingRowConfig) {
		if v > 0 {
			c.size = v
		}
	}
}

// LoadingRow is the Tasteful in-flow loading state: a spinner beside a label.
// Use it for a row or section that is still fetching its data.
//
//	component.LoadingRow(theme, "Loading models…")
func LoadingRow(theme *tasteful.Theme, label string, opts ...LoadingRowOption) widget.Widget {
	cs := colorsOf(theme)
	cfg := loadingRowConfig{size: 20}
	for _, opt := range opts {
		opt(&cfg)
	}
	spinner := Spinner(theme, SpinnerSize(cfg.size))
	text := richWrappedText(theme, label, tasteful.SizeSecondary, cs.Text, false)
	return primitives.HBox(spinner, text).Gap(tasteful.SpaceS)
}

// errorRowConfig holds the resolved options for an [ErrorRow].
type errorRowConfig struct {
	retry      func()
	retryLabel string
	title      string
}

// ErrorRowOption configures an [ErrorRow].
type ErrorRowOption func(*errorRowConfig)

// ErrorRowRetry sets the retry callback and its link label; a nil callback
// renders no retry affordance.
func ErrorRowRetry(fn func(), label string) ErrorRowOption {
	return func(c *errorRowConfig) {
		c.retry = fn
		c.retryLabel = label
	}
}

// ErrorRowTitle sets an optional bold error heading above the message.
func ErrorRowTitle(s string) ErrorRowOption {
	return func(c *errorRowConfig) { c.title = s }
}

// ErrorRow is the Tasteful error state: a danger-toned message that wraps, with
// an optional retry link. Use it for a row or section that failed to load.
//
//	component.ErrorRow(theme, "Could not reach the server.",
//		component.ErrorRowTitle("Connection failed"),
//		component.ErrorRowRetry(func() { reload() }, "Try again"),
//	)
func ErrorRow(theme *tasteful.Theme, message string, opts ...ErrorRowOption) widget.Widget {
	cs := colorsOf(theme)
	cfg := errorRowConfig{retryLabel: "Try again"}
	for _, opt := range opts {
		opt(&cfg)
	}
	children := []widget.Widget{}
	if cfg.title != "" {
		children = append(children, richWrappedText(theme, cfg.title, tasteful.SizePanelTitle, cs.Danger, true))
	}
	children = append(children, richWrappedText(theme, message, tasteful.SizeSecondary, cs.Danger, false))
	if cfg.retry != nil {
		children = append(children, Link(theme, cfg.retryLabel, cfg.retry, LinkColor(cs.Danger)))
	}
	return primitives.VBox(children...).Gap(tasteful.SpaceS)
}
