package component_test

import (
	"fmt"

	"github.com/gogpu/ui/core/stripe"
	"github.com/gogpu/ui/core/toolbar"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/primitives"

	"github.com/laetho/tasteful/component"
	"github.com/laetho/tasteful/icons/phosphor"
	"github.com/laetho/tasteful/theme"
)

// Icons from the gogpu/ui built-in set. The color defaults to the theme's text
// color; pass icon.Color to override it and icon.Size to resize (default 24).
func ExampleIcon() {
	theme := tasteful.New()

	row := primitives.HBox(
		component.Icon(theme, "search", icon.Size(component.IconSizeLG)),
		component.Icon(theme, "settings", icon.Size(component.IconSizeLG)),
		component.Icon(theme, "delete", icon.Size(component.IconSizeLG),
			icon.Color(theme.Colors.Danger)),
	).Gap(8)

	_ = row
}

// Icons from the bundled Phosphor set. Anything satisfying component.IconSet —
// including *icon.Registry — can be passed as the source.
func ExampleIconFrom() {
	theme := tasteful.New()

	heart := component.IconFrom(theme, phosphor.Set, "heart", icon.Size(24))

	_ = heart
}

// Look the data up once and reuse it, e.g. when handing the same glyph to
// several widgets.
func ExampleIconFromData() {
	theme := tasteful.New()

	data, ok := phosphor.Set.Get("bell")
	if !ok {
		return
	}

	_ = component.IconFromData(theme, data, icon.Size(24))
}

// MergeIconSets builds an extensible registry. Later sets win on name
// collisions, so an application icon can shadow a built-in one.
func ExampleMergeIconSets() {
	icons := component.MergeIconSets(icon.DefaultRegistry(), phosphor.Set)

	_, builtin := icons.Get("chevron_down") // from gogpu/ui
	_, ok := icons.Get("heart")             // bundled set

	fmt.Println(builtin, ok)
	// Output: true true
}

// Many components already accept icon.IconData directly, so a single lookup
// can feed a toolbar, a stripe, and a standalone icon.
func ExampleIcon_inComponents() {
	theme := tasteful.New()

	search, _ := phosphor.Set.Get("magnifying-glass")

	bar := component.Toolbar(theme, toolbar.Items(
		toolbar.Item{Kind: toolbar.ItemButton, Label: "Search", Icon: search},
		toolbar.Item{Kind: toolbar.ItemSeparator},
		toolbar.Item{Kind: toolbar.ItemButton, Label: "Settings"},
	))

	rail := component.Stripe(theme,
		stripe.TopItems(
			stripe.Button{ID: "search", Label: "Search", Icon: search},
			stripe.Button{ID: "settings", Label: "Settings"},
		),
		stripe.ShowLabels(true),
	)

	_ = bar
	_ = rail
}

// IconSVG turns icon data into standalone SVG markup — handy for exporting an
// icon to HTML, documentation, or an image pipeline.
func ExampleIconSVG() {
	data, _ := phosphor.Set.Get("check")

	svg := component.IconSVG(data)

	fmt.Println(len(svg) > 0 && svg[:4] == "<svg")
	// Output: true
}
