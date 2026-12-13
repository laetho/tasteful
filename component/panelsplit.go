package component

import (
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// panelSplitDivider is the default divider (drag handle) thickness.
const panelSplitDivider float32 = 6

// panelSplitConfig holds the resolved options for a [PanelSplit].
type panelSplitConfig struct {
	first, second widget.Widget
	size          state.Signal[float32]
	sizeSecond    bool
	vertical      bool
	minFirst      float32
	minSecond     float32
	maxSize       float32
	divider       float32
	collapsed     state.Signal[bool]
	motion        *MotionState
	key           string
}

// PanelSplitOption configures a [PanelSplit].
type PanelSplitOption func(*panelSplitConfig)

// PanelSplitFirst sets the first (left or top) panel.
func PanelSplitFirst(w widget.Widget) PanelSplitOption {
	return func(c *panelSplitConfig) { c.first = w }
}

// PanelSplitSecond sets the second (right or bottom) panel.
func PanelSplitSecond(w widget.Widget) PanelSplitOption {
	return func(c *panelSplitConfig) { c.second = w }
}

// PanelSplitSize binds the sized panel's width (height when vertical), in
// logical pixels, to sig. The panel keeps this size when the window is
// resized, and a divider drag writes the new size back. Keep the signal
// outside the widget tree so the size survives rebuilding the tree.
func PanelSplitSize(sig state.Signal[float32]) PanelSplitOption {
	return func(c *panelSplitConfig) { c.size = sig }
}

// PanelSplitSizeSecond makes the second panel the sized one (an inspector or
// side panel on the right); by default the first panel (a sidebar) is sized.
func PanelSplitSizeSecond() PanelSplitOption {
	return func(c *panelSplitConfig) { c.sizeSecond = true }
}

// PanelSplitVertical stacks the panels top to bottom.
func PanelSplitVertical() PanelSplitOption {
	return func(c *panelSplitConfig) { c.vertical = true }
}

// PanelSplitMinFirst sets the minimum size of the first panel.
func PanelSplitMinFirst(px float32) PanelSplitOption {
	return func(c *panelSplitConfig) { c.minFirst = px }
}

// PanelSplitMinSecond sets the minimum size of the second panel.
func PanelSplitMinSecond(px float32) PanelSplitOption {
	return func(c *panelSplitConfig) { c.minSecond = px }
}

// PanelSplitMaxSize sets the maximum size of the sized panel, in logical px
// (0 = unlimited). A size larger than max (from a persisted value, an explicit
// resize, or a drag) is clamped to max on display, and a drag or the arrow keys
// cannot grow the sized panel past it. A collapsed sized panel is unaffected:
// the collapse signal takes it to zero under its own minimum.
func PanelSplitMaxSize(px float32) PanelSplitOption {
	return func(c *panelSplitConfig) { c.maxSize = px }
}

// PanelSplitDividerWidth sets the divider thickness (default 6).
func PanelSplitDividerWidth(px float32) PanelSplitOption {
	return func(c *panelSplitConfig) { c.divider = px }
}

// PanelSplitCollapsed drives the collapsed state of the sized panel from an
// external signal. When sig is true the sized panel takes 0 width (the divider
// collapses with it) and its minimum size is not applied — use it to replace
// the core split view's widget-local double-click collapse, whose state is lost
// when the tree is rebuilt.
func PanelSplitCollapsed(sig state.Signal[bool]) PanelSplitOption {
	return func(c *panelSplitConfig) { c.collapsed = sig }
}

// PanelSplitMotion gives the split an app-owned [MotionState] that outlives
// widget rebuilds, so a collapse/expand (via [PanelSplitCollapsed] or the sized
// panel's width signal) continues its animation instead of starting settled.
// The state is keyed by the [PanelSplitKey]; pass a distinct key per split so
// the rail and a side panel do not share an entry. Pass the same state to the
// [SideNavMotion] and [SectionListMotion] options so all of the app's
// transitions share one state.
func PanelSplitMotion(state *MotionState) PanelSplitOption {
	return func(c *panelSplitConfig) { c.motion = state }
}

// PanelSplitKey sets the stable key the split's motion entry is stored under
// when [PanelSplitMotion] is used. It defaults to "panel"; an app with more than
// one split must give each a distinct key (for example "rail" and "panel").
func PanelSplitKey(key string) PanelSplitOption {
	return func(c *panelSplitConfig) { c.key = key }
}

// PanelSplit divides its space between two panels with a draggable divider,
// keeping one panel at a fixed pixel size — the app-shell layout for a sidebar
// beside content, or content beside an inspector. Unlike a ratio-based
// [SplitView], the sized panel does not grow and shrink with the window, and
// both minimum sizes hold at every window size, not only while dragging. When
// the space cannot fit both minimums, the first panel's minimum wins.
//
// PanelSplit is now a thin wrapper over [Panes] (a two-pane split), so it does
// not implement gogpu's GestureAware interface and is safe to nest inside
// another split inside an app shell.
//
//	component.PanelSplit(theme,
//		component.PanelSplitFirst(sidebar),
//		component.PanelSplitSecond(content),
//		component.PanelSplitSize(sidebarWidth), // state.Signal[float32], e.g. 254
//		component.PanelSplitMinFirst(220),
//		component.PanelSplitMinSecond(480),
//	)
func PanelSplit(theme *tasteful.Theme, opts ...PanelSplitOption) *PanelSplitWidget {
	cfg := panelSplitConfig{divider: panelSplitDivider, key: "panel"}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.size == nil {
		cfg.size = state.NewSignal[float32](240)
	}

	var first, second PanesOption
	first = Pane(cfg.first, PaneMin(cfg.minFirst))
	second = Pane(cfg.second, PaneMin(cfg.minSecond))
	sizedPane := func(w widget.Widget) PanesOption {
		po := []PaneOpt{PaneSize(cfg.size), PaneMin(panesSizedMin(cfg)), PaneMax(cfg.maxSize), PaneKey(cfg.key)}
		if cfg.collapsed != nil {
			po = append(po, PaneCollapsed(cfg.collapsed))
		}
		return Pane(w, po...)
	}
	if cfg.sizeSecond {
		second = sizedPane(cfg.second)
	} else {
		first = sizedPane(cfg.first)
	}

	popts := []PanesOption{first, second, PanesDividerWidth(cfg.divider)}
	if cfg.vertical {
		popts = append(popts, PanesVertical())
	}
	if cfg.motion != nil {
		popts = append(popts, PanesMotion(cfg.motion))
	}
	return &PanelSplitWidget{PanesWidget: Panes(theme, popts...)}
}

// panesSizedMin returns the minimum size for the sized panel of a PanelSplit
// (the same value whether the sized panel is first or second).
func panesSizedMin(cfg panelSplitConfig) float32 {
	if cfg.sizeSecond {
		return cfg.minSecond
	}
	return cfg.minFirst
}

// PanelSplitWidget is the [PanelSplit] implementation. It is a [PanesWidget]
// configured with exactly two panes, one sized and one flexible, so all
// layout, divider painting and drag behaviour come from [Panes].
type PanelSplitWidget struct {
	*PanesWidget
}

// Ratio returns the sized panel's current pixel size (0 if no pane is sized).
// It is the pixel-space replacement for the removed core split ratio accessor.
func (p *PanelSplitWidget) Ratio() float32 {
	if len(p.panes) == 0 {
		return 0
	}
	if p.panes[0].opt.size != nil {
		return p.panes[0].opt.size.Get()
	}
	if len(p.panes) > 1 && p.panes[1].opt.size != nil {
		return p.panes[1].opt.size.Get()
	}
	return 0
}

// DividerRect returns the single divider's rectangle in local coordinates.
func (p *PanelSplitWidget) DividerRect() geometry.Rect { return p.dividerRect(0) }

// IsFocusable implements [widget.Focusable] via the embedded Panes.
func (p *PanelSplitWidget) IsFocusable() bool { return p.PanesWidget.IsFocusable() }

// Compile-time interface checks.
var (
	_ widget.Widget    = (*PanelSplitWidget)(nil)
	_ widget.Focusable = (*PanelSplitWidget)(nil)
)
