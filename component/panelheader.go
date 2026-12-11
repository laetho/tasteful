package component

import (
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// panelHeaderConfig holds the resolved options for a [PanelHeader].
type panelHeaderConfig struct {
	actions []widget.Widget
	close   func()
	gap     float32
}

// PanelHeaderOption configures a [PanelHeader].
type PanelHeaderOption func(*panelHeaderConfig)

// PanelHeaderActions appends right-aligned actions to the header.
func PanelHeaderActions(actions ...widget.Widget) PanelHeaderOption {
	return func(c *panelHeaderConfig) { c.actions = append(c.actions, actions...) }
}

// PanelHeaderClose adds an icon-only close button that invokes fn.
func PanelHeaderClose(fn func()) PanelHeaderOption {
	return func(c *panelHeaderConfig) { c.close = fn }
}

// PanelHeaderGap sets the spacing between the title, actions and close button
// (default [tasteful.SpaceS]).
func PanelHeaderGap(v float32) PanelHeaderOption {
	return func(c *panelHeaderConfig) {
		if v >= 0 {
			c.gap = v
		}
	}
}

// PanelHeader is the Tasteful compact header for side panels and inspectors: a
// bold panel-title, right-aligned actions, and an optional icon-only close
// button, on one baseline. It matches the [PageHeader] baseline but is shorter.
//
//	component.PanelHeader(theme, "Inspector",
//		component.PanelHeaderClose(func() { hidePanel() }),
//	)
func PanelHeader(theme *tasteful.Theme, title string, opts ...PanelHeaderOption) *primitives.BoxWidget {
	cs := colorsOf(theme)
	cfg := panelHeaderConfig{gap: tasteful.SpaceS}
	for _, opt := range opts {
		opt(&cfg)
	}

	row := []widget.Widget{
		primitives.Text(title).FontSize(theme.FontSize(tasteful.SizePanelTitle)).Bold().Color(cs.Text),
		primitives.Expanded(primitives.Box()),
	}
	row = append(row, cfg.actions...)
	if cfg.close != nil {
		row = append(row, closeIconButton(theme, cfg.close))
	}
	return primitives.HBox(row...).Gap(cfg.gap)
}

// closeIconButton renders an icon-only button with the built-in close glyph.
func closeIconButton(theme *tasteful.Theme, fn func()) widget.Widget {
	if data, ok := icon.DefaultRegistry().Get("close"); ok {
		return ButtonIcon(theme, data, IconSizeSM,
			button.TextOpt(""),
			button.VariantOpt(button.TextOnly),
			button.OnClick(fn),
		)
	}
	return Button(theme, button.TextOpt("Close"), button.VariantOpt(button.TextOnly), button.OnClick(fn))
}
