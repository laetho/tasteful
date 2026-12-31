// Command demo showcases the Tasteful components.
//
// By default it launches a windowed gogpu/ui application that displays the
// components interactively (a sidebar plus a scrollable two-column grid of
// cards, one component per card). Pass -images to instead render the showcase
// to PNGs in cmd/demo/out/light.png and cmd/demo/out/dark.png using the offscreen
// renderer.
//
// Usage (from the module root):
//
//	go run ./cmd/demo               # launch the interactive windowed app (dark by default)
//	go run ./cmd/demo -theme light  # start on the light colour set
//	go run ./cmd/demo -theme omarchy # start on the desktop palette, when one is found
//	go run ./cmd/demo -images       # render showcase PNGs
package main

import (
	"flag"
	"fmt"
	"log"
	"runtime"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/chip"
	"github.com/gogpu/ui/core/collapsible"
	"github.com/gogpu/ui/core/datatable"
	"github.com/gogpu/ui/core/docking"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/gridview"
	"github.com/gogpu/ui/core/linechart"
	"github.com/gogpu/ui/core/listview"
	"github.com/gogpu/ui/core/menu"
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/core/progress"
	"github.com/gogpu/ui/core/radio"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/core/splitview"
	"github.com/gogpu/ui/core/stripe"
	"github.com/gogpu/ui/core/tabview"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/core/titlebar"
	"github.com/gogpu/ui/core/treeview"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/component"
	"github.com/laetho/tasteful/icons/phosphor"
	"github.com/laetho/tasteful/omarchy"
)

const (
	canvasW        = 900
	canvasH        = 600
	sidebarWidth   = 240
	contentPadding = 24
)

// renderOptions controls one -images render. It parallels the flags that
// select a scaled/squared render for the Omarchy integration check, while
// leaving the default pixel-identical output untouched.
type renderOptions struct {
	// textScale scales every font size (0 leaves the theme's scale).
	textScale float64
	// rounding overrides the corner rounding via [tasteful.RadiiFromRounding]
	// (-1 leaves the theme's scale).
	rounding float64
	// outDir overrides the output directory (empty = cmd/demo/out).
	outDir string
}

func main() {
	images := flag.Bool("images", false, "render the showcase to PNGs instead of launching the windowed app")
	themeName := flag.String("theme", "dark", "initial colour set: light, dark or omarchy")
	textScale := flag.Float64("textscale", 0, "scale every font size by this factor for the -images render (0 = unchanged)")
	rounding := flag.Float64("rounding", -1, "override the corner rounding for the -images render (-1 = the theme's scale)")
	outDir := flag.String("out", "", "write -images output to this directory (default cmd/demo/out)")
	flag.Parse()

	if *images {
		renderImages(renderOptions{
			textScale: *textScale,
			rounding:  *rounding,
			outDir:    *outDir,
		})
		return
	}

	runWindowed(*themeName)
}

// colorSet is one entry in the sidebar colour-set switcher.
type colorSet struct {
	key   string
	label string
}

// colorSets holds the switcher state: the available sets, the selected key and
// the callback that applies a new one.
type colorSets struct {
	choices  []colorSet
	selected string
	onSelect func(key string)
}

// loadOmarchy loads the desktop colour palette published by Omarchy, if this
// machine has one.
func loadOmarchy() (*omarchy.Palette, error) {
	dir, err := omarchy.Discover()
	if err != nil {
		return nil, err
	}
	return omarchy.Load(dir)
}

// colorSetChoices lists the colour sets the switcher offers. The desktop
// palette is included only when Omarchy published one for this machine.
func colorSetChoices(pal *omarchy.Palette) []colorSet {
	choices := []colorSet{
		{key: "light", label: "Light"},
		{key: "dark", label: "Dark"},
	}
	if pal != nil {
		choices = append(choices, colorSet{key: "omarchy", label: "Omarchy · " + pal.Name})
	}
	return choices
}

// runWindowed launches the interactive windowed showcase.
func runWindowed(initial string) {
	pal, _ := loadOmarchy()

	theme := tasteful.NewDark()
	switch initial {
	case "light":
		theme = tasteful.New()
	case "omarchy":
		if pal != nil {
			theme = pal.Theme()
		}
	}

	choices := colorSetChoices(pal)

	selected := initial
	switch selected {
	case "light", "dark":
	case "omarchy":
		if pal == nil {
			selected = "dark"
		}
	default:
		selected = "dark"
	}

	gogpuApp := gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle("Tasteful").
		WithSize(canvasW, canvasH))

	uiApp := app.New(
		app.WithWindowProvider(gogpuApp),
		app.WithPlatformProvider(gogpuApp),
		app.WithEventSource(gogpuApp.EventSource()),
		app.WithTheme(theme.AsTheme()),
	)

	// The switcher rebuilds the tree instead of re-tinting it: painters resolve
	// their colours from the theme at construction time, and the app theme is
	// swapped too so framework defaults (text, focus rings, overlays) follow.
	sets := &colorSets{choices: choices, selected: selected}
	sets.onSelect = func(key string) {
		if key == sets.selected {
			return
		}
		var next *tasteful.Theme
		switch key {
		case "light":
			next = tasteful.New()
		case "dark":
			next = tasteful.NewDark()
		case "omarchy":
			if pal == nil {
				return
			}
			next = pal.Theme()
		default:
			return
		}
		theme = next
		sets.selected = key
		uiApp.SetTheme(theme.AsTheme())
		setDemoRoot(uiApp, theme, sets, runtime.GOOS != "js")
		// The loop is demand-driven, so ask for a frame explicitly.
		gogpuApp.RequestRedraw()
	}

	setDemoRoot(uiApp, theme, sets, runtime.GOOS != "js")

	if err := runHost(gogpuApp, uiApp); err != nil {
		log.Fatal(err)
	}
}

// Desktop composites cached scenes. The browser uses one canvas; its host
// paints the background on the GPU or clears damaged regions on the CPU.
func setDemoRoot(a *app.App, theme *tasteful.Theme, sets *colorSets, desktop bool) {
	root := buildUI(theme, sets, desktop)
	if !desktop {
		root.Background(widget.Color{})
	}
	a.SetRoot(root)
	if !desktop {
		// SetRoot automatically promotes the root to a repaint boundary.
		root.SetRepaintBoundary(false)
	}
}

// buildUI builds the showcase root widget for the given theme.
//
// It is flexible (no explicit width/height) so it fills whatever constraints
// the host provides: the windowed app passes tight window-sized constraints
// (so the layout adapts on resize), while the offscreen renderer is given a
// fixed-size wrapper (see renderApp).
//
// sets holds the colour-set switcher state. Pass nil to omit the switcher
// (static renders such as the PNG path).
func buildUI(theme *tasteful.Theme, sets *colorSets, desktop bool) *primitives.BoxWidget {
	c := theme.Colors
	rail := sidebar(theme, sets)
	rail.SetRepaintBoundary(desktop)
	return primitives.HBox(
		rail,
		primitives.Expanded(component.ScrollView(theme, content(theme, desktop))),
	).Background(c.Background)
}

// sidebar builds the left navigation rail with the colour-set switcher.
func sidebar(theme *tasteful.Theme, sets *colorSets) *primitives.BoxWidget {
	c := theme.Colors
	children := []widget.Widget{
		primitives.Text("tasteful").FontSize(20).Bold().Color(c.Text),
		primitives.Text("Tasteful design system").FontSize(12).Color(c.TextSecondary),
		primitives.Text("for gogpu/ui").FontSize(12).Color(c.TextSecondary),
	}
	if sets != nil {
		items := make([]radio.ItemDef, 0, len(sets.choices))
		for _, choice := range sets.choices {
			items = append(items, radio.ItemDef{Value: choice.key, Label: choice.label})
		}
		children = append(children,
			component.Divider(theme),
			component.Eyebrow(theme, "Colour set"),
			component.RadioGroup(theme,
				radio.Items(items...),
				radio.Selected(sets.selected),
				radio.DirectionOpt(radio.Vertical),
				radio.OnChange(sets.onSelect),
			),
		)
	}
	return primitives.Box(children...).
		Width(sidebarWidth).
		Padding(20).
		Gap(6).
		Background(c.Chrome).
		BorderStyle(1, c.Divider)
}

// content builds the scrollable two-column component grid.
func content(theme *tasteful.Theme, desktop bool) *primitives.BoxWidget {
	c := theme.Colors
	return primitives.Box(
		primitives.Text("Components").FontSize(22).Bold().Color(c.Text),
		trainCard(theme, desktop),
		row(
			card(theme, "Button", component.Button(theme,
				button.TextOpt("Submit"),
				button.VariantOpt(button.Filled),
			)),
			card(theme, "Checkbox", component.Checkbox(theme,
				checkbox.LabelOpt("Enabled"),
				checkbox.Checked(true),
			)),
		),
		row(
			card(theme, "Badge", badgeWidget(theme)),
			card(theme, "Progress", progressWidget(theme)),
		),
		row(
			card(theme, "Radio", component.RadioGroup(theme,
				radio.Items(
					radio.ItemDef{Value: "a", Label: "Alpha"},
					radio.ItemDef{Value: "b", Label: "Beta"},
				),
				radio.Selected("a"),
				radio.DirectionOpt(radio.Horizontal),
			)),
			card(theme, "Slider", component.Slider(theme,
				slider.Value(60),
				slider.Max(100),
			)),
		),
		row(
			card(theme, "ProgressBar", progressBarWidget(theme)),
			card(theme, "Chip", primitives.Box(component.Chip(theme,
				chip.Label("Chip"),
				chip.Selected(true),
			)).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "Stripe", primitives.Box(component.Stripe(theme,
				stripe.TopItems(
					stripe.Button{ID: "a", Label: "A"},
					stripe.Button{ID: "b", Label: "B"},
				),
				stripe.ShowLabels(true),
			)).Height(90).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "TextField", component.TextField(theme,
				textfield.Placeholder("Type here..."),
			)),
		),
		row(
			card(theme, "TextArea", primitives.Box(
				primitives.Box(component.TextArea(theme,
					component.TextAreaValue(demoTextAreaSig),
					component.TextAreaPlaceholder("Write a system prompt…"),
				)).Width(320),
				primitives.Box(component.TextArea(theme,
					component.TextAreaPlaceholder("Write a system prompt…"),
					component.TextAreaMinLines(4),
				)).Width(320),
				// The bare variant draws no fill/border/focus ring, so it embeds
				// into a surrounding surface (here a bordered card) without a
				// second frame.
				primitives.Box(
					primitives.Box(component.TextArea(theme,
						component.TextAreaBare(),
						component.TextAreaPadding(0, 0),
						component.TextAreaPlaceholder("Embedded, borderless"),
					)).
						Rounded(theme.Radii().M).
						BorderStyle(1, theme.Colors.InputBorder).
						Padding(10).
						Width(320),
				).Width(320),
				// Read-only keeps the field selectable/copyable but never
				// editable, for showing a finished value as-is.
				primitives.Box(component.TextArea(theme,
					component.TextAreaValue(state.NewSignal[string]("Selectable, not editable.")),
					component.TextAreaReadOnly(),
				)).Width(320),
			).Gap(12).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "Completion", primitives.Box(
				func() widget.Widget {
					ta := component.TextArea(theme,
						component.TextAreaValue(demoCompletionSig),
						component.TextAreaPlaceholder("Type @ to mention an agent"),
					)
					comp := component.TextAreaCompletion(theme, ta,
						component.CompletionOnSelect(func(component.CompletionItem) {}),
					)
					comp.SetItems(completionDemoItems())
					return primitives.Box(ta).Width(320)
				}(),
			).Gap(12).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "Editor", component.Editor(theme,
				component.EditorValue(demoEditorSig),
				component.EditorLanguage("go"),
			)),
			card(theme, "Editor · read-only", component.Editor(theme,
				component.EditorValue(demoEditorROSig),
				component.EditorLanguage("go"),
				component.EditorReadOnly(),
			)),
		),
		row(
			card(theme, "Dropdown", primitives.Box(
				primitives.Box(component.Dropdown(theme,
					dropdown.Items("One", "Two", "Three"),
					dropdown.Selected(1),
				)).CrossAlign(primitives.CrossAxisStart),
				primitives.Box(component.Dropdown(theme,
					dropdown.Items("One", "Two", "Three"),
					dropdown.Selected(0),
					dropdown.Disabled(true),
				)).CrossAlign(primitives.CrossAxisStart),
			).Gap(12).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "Dialog", staticDialog(theme)),
		),
		row(
			card(theme, "TitleBar", component.TitleBar(theme,
				titlebar.Title("Window"),
			)),
			card(theme, "Toolbar", component.Flow(
				// A gogpu/ui Toolbar lays its buttons on one line and clips the
				// overflow, so at a narrow column it would cut off the last
				// action. The Tasteful Flow wraps the same icon+label actions
				// onto more lines instead, keeping every action reachable.
				component.FlowItems(
					component.ButtonIcon(theme, toolbarIcon("add"), 16,
						button.TextOpt("Add"), button.VariantOpt(button.TextOnly)),
					component.ButtonIcon(theme, toolbarIcon("delete"), 16,
						button.TextOpt("Delete"), button.VariantOpt(button.TextOnly)),
					component.ButtonIcon(theme, toolbarIcon("settings"), 16,
						button.TextOpt("Settings"), button.VariantOpt(button.TextOnly)),
				),
				component.FlowGap(8),
			)),
		),
		row(
			card(theme, "LineChart", component.LineChart(theme,
				linechart.SeriesData([]linechart.Series{{
					Label:  "A",
					Color:  c.Accent,
					Points: []linechart.DataPoint{{Value: 1}, {Value: 3}, {Value: 2}, {Value: 5}, {Value: 4}},
				}}),
				linechart.ShowGrid(true),
				linechart.YRange(0, 6),
			)),
			card(theme, "MenuBar", component.MenuBar(theme,
				[]menu.TopMenu{
					{Label: "File", Items: []menu.MenuItem{
						menu.Item("New", "Ctrl+N", nil),
						menu.Item("Open", "Ctrl+O", nil),
					}},
					{Label: "Edit"},
				},
			)),
		),
		row(card(theme, "Popup Menu", popupMenuCard(theme))),
		// Leave space below both triggers for the live overlay and its gap
		// before the labelled examples used in the static renders.
		row(
			card(theme, "Popover", primitives.Box(
				primitives.HBox(component.Popover(theme,
					popover.TriggerWidget(primitives.Text("Open popover").Color(c.Text)),
					popover.PlacementOpt(popover.BottomStart),
					popover.Content(primitives.Box(primitives.Text("Popover content").Color(c.Text)).Padding(10)),
				)).CrossAlign(primitives.CrossAxisStart),
				staticOverlay(theme, "popover content", "The floating box drawn over the trigger when it is open."),
			).Gap(48).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "Tooltip", primitives.Box(
				primitives.HBox(component.Tooltip(theme,
					popover.TriggerWidget(primitives.Text("Hover target").Color(c.Text)),
					popover.PlacementOpt(popover.BottomStart),
					popover.TooltipText("Helpful hint"),
				)).CrossAlign(primitives.CrossAxisStart),
				staticOverlay(theme, "tooltip content", "A short hint that appears beside a focused element."),
			).Gap(48).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "Collapsible", component.Collapsible(theme,
				collapsible.Title("Section"),
				collapsible.Content(primitives.Text("Body content").Color(c.TextSecondary)),
				collapsible.Expanded(true),
			)),
			card(theme, "GridView", primitives.Box(component.GridView(theme,
				gridview.ItemCount(6),
				gridview.Columns(3),
				gridview.ItemSize(60, 60),
				gridview.BuildCell(func(i int, _ gridview.CellContext) widget.Widget {
					return primitives.Text(fmt.Sprintf("%d", i+1)).Color(c.Text)
				}),
			)).Height(140)),
		),
		row(
			card(theme, "ListView", primitives.Box(component.ListView(theme,
				listview.ItemCount(5),
				listview.FixedItemHeight(28),
				listview.BuildItem(func(_ listview.ItemContext) widget.Widget {
					return primitives.Text("Item").Color(c.Text)
				}),
			)).Height(140)),
			card(theme, "TabView", primitives.Box(component.TabView(theme,
				[]tabview.Tab{
					{Label: "One", Content: primitives.Text("Tab one").Color(c.Text)},
					{Label: "Two", Content: primitives.Text("Tab two").Color(c.Text)},
				},
			)).Height(120).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "TreeView", primitives.Box(component.TreeView(theme,
				treeview.Root(&treeview.TreeNode{
					ID:       "root",
					Label:    "Root",
					Expanded: true,
					Children: []*treeview.TreeNode{
						{ID: "a", Label: "Child A"},
						{ID: "b", Label: "Child B"},
					},
				}),
			)).Height(140)),
			card(theme, "ScrollView", primitives.Box(component.ScrollView(theme,
				primitives.Box(
					primitives.Text("Line 1").Color(c.Text),
					primitives.Text("Line 2").Color(c.Text),
					primitives.Text("Line 3").Color(c.Text),
				).Gap(4),
			)).Height(120)),
		),
		row(
			card(theme, "SplitView", primitives.Box(component.SplitView(theme,
				splitview.First(primitives.Text("Left").Color(c.Text)),
				splitview.Second(primitives.Text("Right").Color(c.Text)),
			)).Height(120)),
			card(theme, "DataTable", primitives.Box(component.DataTable(theme,
				datatable.Columns([]datatable.Column{
					{Key: "name", Title: "Name", Sortable: true},
					{Key: "age", Title: "Age", Align: widget.TextAlignRight},
				}),
				datatable.RowCount(3),
				datatable.RowHeight(28),
				datatable.CellValue(func(row int, col string) string {
					names := []string{"Ada", "Bob", "Cy"}
					ages := []string{"36", "28", "41"}
					if col == "name" {
						return names[row]
					}
					return ages[row]
				}),
			)).Height(140)),
		),
		row(
			card(theme, "Docking", primitives.Box(dockingWidget(theme)).Height(160)),
		),
		row(
			card(theme, "Icons", iconsWidget(theme)),
		),
		row(
			card(theme, "Divider", primitives.Box(
				primitives.Text("Above the rule").FontSize(12).Color(c.TextSecondary),
				component.Divider(theme),
				primitives.Text("Between the rules").FontSize(12).Color(c.TextSecondary),
				component.Divider(theme, component.DividerColor(c.Danger), component.DividerThickness(2)),
				primitives.Text("Below the rule").FontSize(12).Color(c.TextSecondary),
			).Gap(10).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "Card", component.Card(theme,
				component.CardTitle("Card title"),
				component.CardBody(
					primitives.Text("Cards group related content and actions.").FontSize(12).Color(c.TextSecondary),
				),
				component.CardActions(component.Link(theme, "Details", nil)),
			)),
		),
		row(
			card(theme, "Alert", primitives.Box(
				component.Alert(theme,
					component.AlertVariantOpt(component.AlertSuccess),
					component.AlertTitle("Saved"),
					component.AlertText("Your changes have been stored."),
				),
				component.Alert(theme,
					component.AlertVariantOpt(component.AlertDanger),
					component.AlertTitle("Something went wrong"),
					component.AlertText("Your changes could not be stored."),
				),
			).Gap(8)),
			card(theme, "Tag", component.Flow(
				component.FlowItems(
					component.Tag(theme, "Neutral"),
					component.Tag(theme, "Accent", component.TagVariantOpt(component.TagAccent)),
					component.Tag(theme, "Success", component.TagVariantOpt(component.TagSuccess)),
					component.Tag(theme, "Danger", component.TagVariantOpt(component.TagDanger)),
					component.Tag(theme, "Removable", component.TagRemovable(nil)),
				),
				component.FlowGap(8),
			)),
		),
		row(
			card(theme, "Skeleton", primitives.Box(
				primitives.HBox(
					component.Skeleton(theme, component.SkeletonCircle(), component.SkeletonSize(32)),
					primitives.Box(
						component.Skeleton(theme, component.SkeletonWidth(160), component.SkeletonHeight(10)),
						component.Skeleton(theme, component.SkeletonWidth(110), component.SkeletonHeight(10)),
					).Gap(6),
				).Gap(10),
				component.Skeleton(theme, component.SkeletonLines(2)),
			).Gap(14).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "Link", primitives.Box(
				component.Link(theme, "Open documentation", func() {}),
				component.Link(theme, "Subtle link", func() {}, component.LinkNoUnderline()),
				component.Link(theme, "Danger link", func() {}, component.LinkColor(c.Danger)),
			).Gap(10).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "Breadcrumbs", primitives.Box(component.Breadcrumbs(theme,
				component.BreadcrumbItem{Label: "Home", OnClick: func() {}},
				component.BreadcrumbItem{Label: "Library", OnClick: func() {}},
				component.BreadcrumbItem{Label: "Components", Current: true},
			)).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "Card · flat", component.Card(theme,
				component.CardTitle("Tonal card"),
				component.CardBody(
					primitives.Text("Borderless cards use a tonal fill instead of a border.").FontSize(12).Color(c.TextSecondary),
				),
				component.CardBorder(false),
				component.CardShadow(0),
				component.CardBackground(c.SurfaceVariant),
			)),
		),
		row(
			card(theme, "Switch", primitives.Box(
				component.Switch(theme, component.SwitchLabel("Off")),
				component.Switch(theme, component.SwitchLabel("On"), component.SwitchOn(true)),
				component.Switch(theme, component.SwitchLabel("Disabled"),
					component.SwitchDisabled(true)),
			).Gap(12).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "Switch · settings row", primitives.Box(
				primitives.HBox(
					primitives.Text("Notifications").FontSize(13).Color(c.Text),
					primitives.Expanded(primitives.Box()),
					component.Switch(theme, component.SwitchOn(true)),
				),
				primitives.HBox(
					primitives.Text("Auto-save").FontSize(13).Color(c.Text),
					primitives.Expanded(primitives.Box()),
					component.Switch(theme),
				),
			).Gap(12)),
		),
		row(
			card(theme, "Segmented", primitives.Box(
				component.Eyebrow(theme, "View"),
				component.Segmented(theme,
					component.SegmentedItems("Canvas", "Split", "Preview"),
					component.SegmentedSelected(0),
				),
				component.Segmented(theme,
					component.SegmentedItems("Day", "Week", "Month"),
					component.SegmentedSelected(1),
					component.SegmentedDisabled(true),
				),
				// Two levels together: a primary Segmented with a subordinate
				// (small + quiet) second level beneath it, as in a grouped
				// settings sub-navigation.
				component.Eyebrow(theme, "Grouped levels"),
				component.Segmented(theme,
					component.SegmentedItems("Models", "Workspace", "Safety", "System"),
					component.SegmentedSelected(0),
				),
				component.Segmented(theme,
					component.SegmentedItems("Connection", "Model", "Models", "Catalog"),
					component.SegmentedSelected(2),
					component.SegmentedSize(component.SegmentedSizeSmall),
					component.SegmentedQuiet(true),
				),
			).Gap(12).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "Status", primitives.Box(
				component.Eyebrow(theme, "Sync state"),
				component.StatusDot(theme, component.StatusDotLabel("Synced")),
				component.StatusDot(theme,
					component.StatusDotVariant(component.StatusOK),
					component.StatusDotLabel("Saved"),
				),
				component.StatusDot(theme,
					component.StatusDotVariant(component.StatusBusy),
					component.StatusDotLabel("Writing changes"),
				),
				component.StatusDot(theme,
					component.StatusDotVariant(component.StatusError),
					component.StatusDotLabel("Connection lost"),
				),
			).Gap(10).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "ChipGroup", component.ChipGroup(theme,
				component.ChipGroupItems("All", "Running", "Queued", "Paused", "Completed", "Failed", "Cancelled"),
				component.ChipGroupSelected(1),
				component.ChipGroupLabel("Run status"),
			)),
			card(theme, "Flow", component.Flow(
				component.FlowItems(
					component.Tag(theme, "design"),
					component.Tag(theme, "tokens"),
					component.Tag(theme, "layout"),
					component.Tag(theme, "motion"),
					component.Tag(theme, "a11y"),
					component.Tag(theme, "icons"),
				),
			)),
		),
		row(
			card(theme, "ScrollArea", primitives.Box(
				component.ScrollArea(theme, scrollAreaRows(theme),
					component.ScrollAreaOffset(demoScrollOffset),
				),
			).Height(120)),
			card(theme, "PanelSplit", primitives.Box(
				component.PanelSplit(theme,
					component.PanelSplitFirst(primitives.Box(
						primitives.Text("Sidebar").FontSize(12).Color(c.TextSecondary),
					).Padding(8).Background(c.Chrome)),
					component.PanelSplitSecond(primitives.Box(
						primitives.Text("Content").FontSize(12).Color(c.TextSecondary),
					).Padding(8)),
					component.PanelSplitSize(demoPanelSize),
					component.PanelSplitMinFirst(80),
					component.PanelSplitMinSecond(100),
				),
			).Height(120).BorderStyle(1, c.Divider)),
		),
		row(
			card(theme, "Horizontal ScrollArea", primitives.Box(
				// The content row is wider than the viewport by design, so this
				// cannot be clipped to fit. On the CPU/offscreen path gg's bitmap
				// text fast path (drawStringBitmap) ignores the clip stack, so the
				// overflowed cards' labels leak past the viewport in offscreen
				// renders; that is an accepted gogpu/gg bug (see UXPLAN.md). Shapes
				// clip correctly, and GPU renders clip text via the scissor rect.
				component.ScrollArea(theme, demoScrollRow(theme),
					component.ScrollAreaHorizontal(),
				),
			).Height(120)),
			card(theme, "Description", primitives.Box(
				component.Paragraph(theme, "A horizontal scroll region: the scrollbar gutter sits at the bottom, and Left/Right scroll when the area is focused.",
					component.ParagraphSize(tasteful.SizeSecondary),
					component.ParagraphColor(c.TextSecondary),
				),
			).Height(120)),
		),
		row(
			card(theme, "Avatar", primitives.Box(
				primitives.HBox(
					component.Avatar(theme, component.AvatarInitials("Ada Lovelace")),
					component.Avatar(theme,
						component.AvatarInitials("Grace Hopper"),
						component.AvatarSize(40),
						component.AvatarBackground(c.SurfaceVariant),
						component.AvatarForeground(c.Text),
					),
					component.Avatar(theme,
						component.AvatarInitials("Alan Turing"),
						component.AvatarSize(48),
					),
				).Gap(10),
			).Gap(12).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "Field", primitives.Box(
				component.Field(theme,
					component.FieldLabel("Workspace"),
					component.FieldControl(component.TextField(theme,
						textfield.Placeholder("team"),
					)),
					component.FieldHint("Lowercase, no spaces."),
				),
				component.Field(theme,
					component.FieldLabel("Email"),
					component.FieldRequired(true),
					component.FieldControl(component.TextField(theme)),
					component.FieldError("Enter a valid address."),
				),
			).Gap(14).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "Select", selectCard(theme)),
		),
		row(
			card(theme, "Spinner", primitives.Box(
				primitives.HBox(
					component.Spinner(theme, component.SpinnerSize(16)),
					component.Spinner(theme, component.SpinnerSize(24)),
					component.Spinner(theme,
						component.SpinnerSize(32),
						component.SpinnerColor(c.SyncBusy),
					),
				).Gap(16),
				primitives.HBox(
					component.Spinner(theme, component.SpinnerSize(14)),
					primitives.Text("Loading…").FontSize(12).Color(c.TextSecondary),
				).Gap(8),
			).Gap(16).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "Pagination", primitives.Box(
				component.Pagination(theme,
					component.PaginationPage(3),
					component.PaginationCount(12),
				),
				component.Pagination(theme,
					component.PaginationPage(1),
					component.PaginationCount(4),
				),
			).Gap(12).CrossAlign(primitives.CrossAxisStart)),
		),
		row(card(theme, "Steps", component.Steps(theme,
			component.StepsItems("Details", "Review", "Deploy"),
			component.StepsActive(1),
		))),
		row(
			card(theme, "Paragraph", primitives.Box(
				component.Paragraph(theme, "A paragraph wraps at word boundaries instead of clipping, so long body copy stays readable at narrow widths."),
				component.Paragraph(theme, "Secondary prose renders in the muted colour.", component.ParagraphSecondary()),
				component.Paragraph(theme, "A bold lead-in.", component.ParagraphBold()),
			).Gap(10).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "Surface", primitives.Box(
				component.Surface(theme,
					component.SurfaceVariantOpt(component.SurfacePlain),
					component.SurfaceTitle("Plain"),
					component.SurfaceChildren(component.Paragraph(theme, "Borderless card-like container.")),
				),
				component.Surface(theme,
					component.SurfaceVariantOpt(component.SurfaceRaised),
					component.SurfaceTitle("Raised"),
					component.SurfaceChildren(component.Paragraph(theme, "Bordered panel above the background.")),
				),
				component.Surface(theme,
					component.SurfaceVariantOpt(component.SurfaceInset),
					component.SurfaceTitle("Inset"),
					component.SurfaceChildren(component.Paragraph(theme, "Recessed well for field groups.")),
				),
			).Gap(10).CrossAlign(primitives.CrossAxisStretch)),
		),
		row(
			card(theme, "PageHeader", component.PageHeader(theme,
				component.PageHeaderTitle("Models"),
				component.PageHeaderSubtitle("Prompts and parameters for your agents."),
				component.PageHeaderAbove(component.Breadcrumbs(theme,
					component.BreadcrumbItem{Label: "Platform", OnClick: func() {}},
					component.BreadcrumbItem{Label: "Agents", OnClick: func() {}},
					component.BreadcrumbItem{Label: "Models", Current: true},
				)),
				component.PageHeaderActions(
					component.Button(theme, button.TextOpt("New"), button.VariantOpt(button.Filled), button.SizeOpt(button.Small)),
					component.Button(theme, button.TextOpt("Export"), button.VariantOpt(button.TextOnly), button.SizeOpt(button.Small)),
				),
				component.PageHeaderBelow(component.ChipGroup(theme,
					component.ChipGroupItems("All", "Running", "Queued", "Completed", "Failed"),
					component.ChipGroupSelected(0),
				)),
			)),
			card(theme, "PanelHeader", primitives.Box(
				component.PanelHeader(theme, "Inspector",
					component.PanelHeaderClose(func() {}),
				),
				component.PanelHeader(theme, "Properties",
					component.PanelHeaderActions(
						component.Button(theme, button.TextOpt("+"), button.VariantOpt(button.TextOnly)),
					),
					component.PanelHeaderClose(func() {}),
				),
			).Gap(12).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "EmptyState", component.EmptyState(theme,
				"No connections",
				"Create a connection to start pulling data.",
				component.EmptyStateAction(component.Button(theme, button.TextOpt("Create"), button.VariantOpt(button.Filled))),
			)),
			card(theme, "Empty · no action", component.EmptyState(theme,
				"Nothing here",
				"This panel is waiting for its first record.",
			)),
		),
		row(
			card(theme, "LoadingRow", primitives.Box(
				component.LoadingRow(theme, "Loading models…"),
				component.LoadingRow(theme, "Syncing changes", component.LoadingRowSize(16)),
			).Gap(14).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "ErrorRow", primitives.Box(
				component.ErrorRow(theme, "Could not reach the server.",
					component.ErrorRowTitle("Connection failed"),
					component.ErrorRowRetry(func() {}, "Try again"),
				),
			).Gap(10).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "SideNav", sideNavCard(theme)),
			card(theme, "SectionList", component.SectionList(theme,
				component.SectionListItems(
					component.SectionItem{Label: "General", Group: "Appearance"},
					component.SectionItem{Label: "Appearance"},
					component.SectionItem{Label: "Catalog", Group: "Data"},
					component.SectionItem{Label: "Sync"},
				),
				component.SectionListSelected(1),
				component.SectionListOnChange(func(int) {}),
			)),
		),
		row(
			card(theme, "Button · states", primitives.Box(
				component.Button(theme, button.TextOpt("Filled"), button.VariantOpt(button.Filled)),
				component.Button(theme, button.TextOpt("Disabled"), button.VariantOpt(button.Filled), button.Disabled(true)),
				component.Button(theme, button.TextOpt("Outlined"), button.VariantOpt(button.Outlined)),
				component.Button(theme, button.TextOpt("Text only"), button.VariantOpt(button.TextOnly)),
			).Gap(10).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "Checkbox · states", primitives.Box(
				component.Checkbox(theme, checkbox.LabelOpt("Checked"), checkbox.Checked(true)),
				component.Checkbox(theme, checkbox.LabelOpt("Unchecked")),
				component.Checkbox(theme, checkbox.LabelOpt("Disabled"), checkbox.Checked(true), checkbox.Disabled(true)),
				component.Checkbox(theme, checkbox.LabelOpt("Disabled"), checkbox.Disabled(true)),
			).Gap(10).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "TextField · states", primitives.Box(
				component.TextField(theme, textfield.Placeholder("Placeholder")),
				component.TextField(theme, textfield.InitialValue("Filled value")),
				component.TextField(theme, textfield.InitialValue("invalid"), textfield.Validation(func(string) string { return "Enter a valid address." })),
				component.TextField(theme, textfield.Placeholder("Disabled"), textfield.Disabled(true)),
			).Gap(12).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "List & Grid · selection", primitives.Box(
				primitives.Box(component.ListView(theme,
					listview.ItemCount(4),
					listview.FixedItemHeight(28),
					listview.SelectionModeOpt(listview.SelectionSingle),
					listview.SelectedIndex(1),
					listview.BuildItem(func(itemCtx listview.ItemContext) widget.Widget {
						colour := c.Text
						if itemCtx.Selected {
							colour = c.RowSelectedText
						}
						return primitives.Text("Item").Color(colour)
					}),
				)).CrossAlign(primitives.CrossAxisStart).Height(120),
				primitives.Box(component.GridView(theme,
					gridview.ItemCount(6),
					gridview.Columns(3),
					gridview.ItemSize(40, 40),
					gridview.SelectionModeOpt(gridview.SelectionSingle),
					gridview.SelectedIndex(2),
					gridview.BuildCell(func(i int, _ gridview.CellContext) widget.Widget {
						colour := c.Text
						if i == 2 {
							colour = c.RowSelectedText
						}
						return primitives.Text(fmt.Sprintf("%d", i+1)).Color(colour)
					}),
				)).CrossAlign(primitives.CrossAxisStart).Height(100),
			).Gap(12).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "Radio & Tabs · states", primitives.Box(
				component.RadioGroup(theme,
					radio.Items(
						radio.ItemDef{Value: "a", Label: "Alpha"},
						radio.ItemDef{Value: "b", Label: "Beta"},
						radio.ItemDef{Value: "c", Label: "Gamma"},
					),
					radio.Selected("b"),
					radio.DirectionOpt(radio.Vertical),
				),
				component.RadioGroup(theme,
					radio.Items(
						radio.ItemDef{Value: "x", Label: "Disabled"},
						radio.ItemDef{Value: "y", Label: "Group"},
					),
					radio.Selected("x"),
					radio.DirectionOpt(radio.Vertical),
					radio.GroupDisabled(true),
				),
			).Gap(14).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "TabView · states", primitives.Box(component.TabView(theme,
				[]tabview.Tab{
					{Label: "One", Content: primitives.Text("Tab one content").Color(c.Text)},
					{Label: "Two", Content: primitives.Text("Tab two content").Color(c.Text)},
					{Label: "Three", Disabled: true, Content: primitives.Text("Disabled tab").Color(c.TextSecondary)},
				},
			)).Height(120).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "Pressable", primitives.Box(
				component.Pressable(theme,
					primitives.Box(
						primitives.Text("Pressable tile").FontSize(13).Color(c.Text),
						primitives.Text("Focus via Tab, activate with click, Enter or Space.").FontSize(11).Color(c.TextSecondary),
					).Gap(4).Padding(8),
					component.PressableOnClick(func() {}),
				),
				component.Pressable(theme,
					primitives.Box(primitives.Text("Selected row").FontSize(13).Color(c.Text)).Padding(8),
					component.PressableSelected(true),
					component.PressableOnClick(func() {}),
				),
				component.Pressable(theme,
					primitives.Box(primitives.Text("Disabled").FontSize(13).Color(c.TextSecondary)).Padding(8),
					component.PressableDisabled(true),
				),
			).Gap(10).CrossAlign(primitives.CrossAxisStart)),
			card(theme, "ListRow", primitives.Box(
				component.ListRow(theme,
					component.ListRowTitle("Design review"),
					component.ListRowSubtitle("project: tasteful"),
					component.ListRowOnClick(func() {}),
				),
				component.ListRow(theme,
					component.ListRowTitle("Migration"),
					component.ListRowSubtitle("project: core"),
					component.ListRowTrailing(primitives.Text("2d").FontSize(11).Color(c.TextSecondary)),
					component.ListRowSelected(true),
					component.ListRowOnClick(func() {}),
				),
				component.ListRow(theme,
					component.ListRowTitle("A very long title that truncates with an ellipsis when it exceeds the row"),
					component.ListRowSubtitle("A long subtitle that truncates too"),
				),
			).Gap(4).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "Card · clickable", component.Pressable(theme,
				component.Card(theme,
					component.CardTitle("Run #482"),
					component.CardBody(
						primitives.Text("A card that is a button: focus it and press Enter.").FontSize(12).Color(c.TextSecondary),
					),
				),
				component.PressableOverlay(),
				component.PressableOnClick(func() {}),
			)),
			card(theme, "Status · interactive", primitives.Box(
				component.StatusDot(theme,
					component.StatusDotVariant(component.StatusOK),
					component.StatusDotLabel("Connected · click to reconnect"),
					component.StatusDotOnClick(func() {}),
				),
				component.StatusDot(theme,
					component.StatusDotVariant(component.StatusBusy),
					component.StatusDotLabel("Syncing · click to pause"),
					component.StatusDotTooltip("Downloading 3 of 12 items"),
					component.StatusDotOnClick(func() {}),
				),
			).Gap(10).CrossAlign(primitives.CrossAxisStart)),
		),
		row(
			card(theme, "Field · quiet", primitives.Box(
				component.Field(theme,
					component.FieldLabel("Workspace"),
					component.FieldLabelQuiet(),
					component.FieldControl(component.TextField(theme,
						textfield.Placeholder("team"),
					)),
					component.FieldHint("Lowercase, no spaces."),
				),
				component.Field(theme,
					component.FieldLabel("Email"),
					component.FieldLabelQuiet(),
					component.FieldControl(component.TextField(theme)),
					component.FieldError("Enter a valid address."),
				),
			).Gap(14).CrossAlign(primitives.CrossAxisStart)),
		),
	).
		Padding(contentPadding).
		Gap(16).
		CrossAlign(primitives.CrossAxisStretch)
}

// row builds a two-column row whose cards share one height: each card is
// relative-width (split equally) and stretched to the tallest card's height,
// so the bottom edges line up while still sizing to content.
func row(children ...widget.Widget) widget.Widget {
	return newEqualRow(16, children...)
}

// Layout state for the ScrollArea, PanelSplit and SideNav cards lives outside
// the tree, so the offset, the dragged width and the nav collapse survive the
// rebuild a colour-set switch performs. The editor buffers are held the same
// way so edits survive a colour-set switch.
var (
	demoScrollOffset  = state.NewSignal[float32](0)
	demoPanelSize     = state.NewSignal[float32](110)
	demoNavCollapsed  = state.NewSignal[bool](true)
	demoTextAreaSig   = state.NewSignal[string]("Write a system prompt…")
	demoCompletionSig = state.NewSignal[string]("")
	demoEditorSig     = state.NewSignal[string](editorDemoCode)
	demoEditorROSig   = state.NewSignal[string](editorDemoReadOnlyCode)
)

// editorDemoCode is the editable Go snippet seeded into the Editor showcase
// card.
const editorDemoCode = `package main

import "fmt"

func main() {
	// Greet the user.
	name := "world"
	fmt.Printf("hello, %s\n", name)
}
`

// editorDemoReadOnlyCode is the read-only Go snippet shown next to it.
const editorDemoReadOnlyCode = `func readOnly() int {
	// Select and copy only.
	sum := 0
	for i := 1; i <= 4; i++ {
		sum += i
	}
	return sum
}
`

// completionDemoItems returns a small grouped candidate list for the Completion
// showcase card, mirroring how a chat app lists mentionable agents.
func completionDemoItems() []component.CompletionItem {
	return []component.CompletionItem{
		{ID: "opencode/explorer", Label: "explorer", Detail: "Explores codebases", Group: "OpenCode"},
		{ID: "opencode/build", Label: "build", Detail: "Builds and validates", Group: "OpenCode"},
		{ID: "pi", Label: "Pi", Detail: "Whole harness", Group: "Pi"},
	}
}

// scrollAreaRows is the overflowing list shown in the ScrollArea card.
func scrollAreaRows(theme *tasteful.Theme) widget.Widget {
	c := theme.Colors
	rows := make([]widget.Widget, 0, 12)
	for i := 1; i <= 12; i++ {
		rows = append(rows, primitives.HBox(
			primitives.Text(fmt.Sprintf("Row %d", i)).FontSize(13).Color(c.Text),
			primitives.Expanded(primitives.Box()),
			primitives.Text("Action").FontSize(12).Color(c.Accent),
		))
	}
	return primitives.VBox(rows...).Gap(6)
}

// demoScrollRow is the overflowing row shown in the horizontal ScrollArea card.
func demoScrollRow(theme *tasteful.Theme) widget.Widget {
	c := theme.Colors
	items := make([]widget.Widget, 0, 8)
	for i := 1; i <= 8; i++ {
		items = append(items, primitives.Box(
			primitives.Text(fmt.Sprintf("Card %d", i)).FontSize(13).Color(c.Text),
		).Width(120).Height(60).Padding(8).Background(c.Surface).Rounded(6))
	}
	return primitives.HBox(items...).Gap(8)
}

// card wraps a component in a titled, relative-width card.
//
// Keep cards plain: their children need fresh screen positions on scroll,
// and offscreen renders have no compositor for nested list and grid layers.
func card(theme *tasteful.Theme, title string, content widget.Widget) *primitives.BoxWidget {
	c := theme.Colors
	box := primitives.Box(
		primitives.Text(title).FontSize(14).Bold().Color(c.Text),
		content,
	).
		Padding(16).
		Gap(12).
		Rounded(12).
		BorderStyle(1.5, c.InputBorder)
	return box
}

// trainCard renders a Train-style configuration screen: a page header, a tab
// bar, and three rounded cards each led by a green circular icon badge, title
// and subtitle (the signature look of the reference image). It composes the
// existing Tasteful controls so the whole configuration reads as one surface.
func trainCard(theme *tasteful.Theme, desktop bool) widget.Widget {
	c := theme.Colors
	// These three panels have no nested scrolling or compositor layers.
	// Desktop can move their textures without rasterizing the forms again.
	model, dataset, run := modelCard(theme), datasetCard(theme), runCard(theme)
	for _, panel := range []*primitives.BoxWidget{model, dataset, run} {
		panel.SetRepaintBoundary(desktop)
	}
	return primitives.Box(
		component.PageHeader(theme,
			component.PageHeaderTitle("Train"),
			component.PageHeaderSubtitle("Configure and launch a training run."),
		),
		primitives.Box(component.TabView(theme, []tabview.Tab{
			{Label: "Configure", Content: primitives.Text("Configure").Color(c.Text)},
			{Label: "Current Run", Content: primitives.Text("Current Run").Color(c.Text)},
			{Label: "History", Content: primitives.Text("History").Color(c.Text)},
		})).Height(120).CrossAlign(primitives.CrossAxisStart),
		newResponsiveRow(200, 16, model, dataset, run),
	).Gap(16).CrossAlign(primitives.CrossAxisStart)
}

// modelCard is the Model configuration card: model, method, token and target.
func modelCard(theme *tasteful.Theme) *primitives.BoxWidget {
	return component.Card(theme,
		component.CardShadow(0),
		component.CardHeader(component.CardHeading(theme, "sparkle", "Model", "Pick a base model and method",
			component.CardHeadingIconSet(phosphor.Set))),
		component.CardBody(
			component.Field(theme,
				component.FieldLabel("Model"),
				component.FieldControl(component.Select(theme,
					component.SelectPlaceholder("Choose a model"),
					component.SelectSelected("drama-auto"),
				)),
			),
			component.Field(theme,
				component.FieldLabel("Method"),
				component.FieldControl(component.Select(theme,
					component.SelectPlaceholder("Choose a method"),
					component.SelectSelected("sft"),
				)),
			),
			component.Field(theme,
				component.FieldLabel("HF token"),
				component.FieldControl(component.TextField(theme,
					textfield.Placeholder("hf_…"),
				)),
			),
			component.Field(theme,
				component.FieldLabel("Train as"),
				component.FieldControl(component.Select(theme,
					component.SelectPlaceholder("Train as"),
					component.SelectSelected("base"),
				)),
			),
		),
	)
}

// datasetCard is the Dataset configuration card: an upload dropzone and a set
// of data options.
func datasetCard(theme *tasteful.Theme) *primitives.BoxWidget {
	c := theme.Colors
	return component.Card(theme,
		component.CardShadow(0),
		component.CardHeader(component.CardHeading(theme, "database", "Dataset", "Select or upload training data",
			component.CardHeadingIconSet(phosphor.Set))),
		component.CardBody(
			primitives.Box(
				component.IconFrom(theme, phosphor.Set, "upload-simple", icon.Size(component.IconSizeLG)),
				primitives.Text("Drop files here or browse").FontSize(12).Color(c.TextSecondary),
			).Padding(16).Gap(8).
				Background(c.SurfaceVariant).
				Rounded(theme.Radii().M).
				BorderStyle(1, c.InputBorder).
				CrossAlign(primitives.CrossAxisCenter),
			component.Checkbox(theme, checkbox.LabelOpt("Include validation split"), checkbox.Checked(true)),
			component.Checkbox(theme, checkbox.LabelOpt("Shuffle on load")),
			component.Checkbox(theme, checkbox.LabelOpt("Cache dataset")),
		),
	)
}

// runCard is the Run configuration card: mode, project, steps, context and rate.
func runCard(theme *tasteful.Theme) *primitives.BoxWidget {
	c := theme.Colors
	return component.Card(theme,
		component.CardShadow(0),
		component.CardHeader(component.CardHeading(theme, "sliders", "Run", "Tune the training run",
			component.CardHeadingIconSet(phosphor.Set))),
		component.CardBody(
			component.Segmented(theme,
				component.SegmentedItems("Simple", "Advanced"),
				component.SegmentedSelected(0),
			),
			component.Field(theme,
				component.FieldLabel("Project Name"),
				component.FieldControl(component.TextField(theme,
					textfield.Placeholder("my-project"),
				)),
			),
			primitives.HBox(
				primitives.Expanded(component.Field(theme,
					component.FieldLabel("Max Steps"),
					component.FieldControl(component.Slider(theme,
						slider.Value(60),
						slider.Max(100),
					)),
				)),
				primitives.Box(
					primitives.Text("Use Epochs").FontSize(13).Color(c.Text),
					component.Switch(theme, component.SwitchOn(true)),
				).Gap(6).CrossAlign(primitives.CrossAxisCenter),
			).Gap(12).CrossAlign(primitives.CrossAxisCenter),
			component.Field(theme,
				component.FieldLabel("Context"),
				component.FieldControl(component.Select(theme,
					component.SelectPlaceholder("Context"),
					component.SelectSelected("2048"),
				)),
			),
			component.Field(theme,
				component.FieldLabel("Learning Rate"),
				component.FieldControl(component.TextField(theme,
					textfield.Placeholder("2e-5"),
				)),
			),
			component.Collapsible(theme,
				collapsible.Title("Advanced"),
				collapsible.Content(primitives.Text("Advanced options.").FontSize(12).Color(c.TextSecondary)),
			),
		),
	)
}

// staticDialog renders the open dialog state. The gogpu/ui dialog draws its
// surface on the overlay stack, which the offscreen renderer cannot host (it
// has no OverlayManager), so the showcase shows the dialog box statically
// instead of an empty card.
func staticDialog(theme *tasteful.Theme) widget.Widget {
	c := theme.Colors
	return primitives.Box(
		primitives.Text("Confirm").FontSize(tasteful.SizePanelTitle).Bold().Color(c.Text),
		component.Paragraph(theme, "Are you sure you want to delete this model?",
			component.ParagraphSize(tasteful.SizeSecondary),
			component.ParagraphColor(c.TextSecondary),
		),
		primitives.HBox(
			component.Button(theme, button.TextOpt("Cancel"), button.VariantOpt(button.TextOnly)),
			component.Button(theme, button.TextOpt("OK"), button.VariantOpt(button.Filled)),
		).Gap(8).CrossAlign(primitives.CrossAxisEnd),
	).Padding(16).Gap(12).
		Background(c.Surface).
		Rounded(tasteful.Radii().L).
		BorderStyle(1, c.InputBorder)
}

// staticOverlay renders a labelled content box to represent an overlay (popover
// or tooltip) that the offscreen renderer cannot show. It pairs the trigger
// (drawn by the real component above) with a static, clearly-labelled box.
func staticOverlay(theme *tasteful.Theme, label, body string) widget.Widget {
	c := theme.Colors
	return primitives.Box(
		primitives.Text(label).FontSize(11).Color(c.TextSecondary),
		primitives.Box(
			component.Paragraph(theme, body, component.ParagraphSize(12)),
		).Padding(10).
			Rounded(8).
			Background(c.SurfaceVariant).
			BorderStyle(1, c.InputBorder),
	).Gap(4).CrossAlign(primitives.CrossAxisStart)
}

// popupMenuCard renders the PopupMenu in its opened state. The menu is an
// overlay anchored to a trigger (the project-actions pattern from dramallama),
// which the offscreen renderer cannot host (no OverlayManager), so the showcase
// draws the widget statically below a trigger label with the first action
// highlighted — exactly as it appears when opened.
func popupMenuCard(theme *tasteful.Theme) widget.Widget {
	c := theme.Colors
	menu := component.PopupMenu(theme, []component.MenuItem{
		component.ActionItem("New chat in project", nil),
		component.ActionItem("Add folder…", nil),
		component.HeaderItem("Scope"),
		component.CheckItem("Whole project", true, nil),
		func() component.MenuItem {
			it := component.ActionItem("Read-only folder", nil)
			it.Disabled = true
			return it
		}(),
		component.SeparatorItem(),
		func() component.MenuItem {
			it := component.ActionItem("Project memory", nil)
			it.Shortcut = "Ctrl+M"
			return it
		}(),
	}, component.PopupMenuHighlight(0))
	return primitives.Box(
		primitives.HBox(
			primitives.Text("Project actions").FontSize(13).Color(c.Text),
			primitives.Text("▾").FontSize(13).Color(c.Accent),
		).Gap(6).CrossAlign(primitives.CrossAxisCenter),
		menu,
	).Gap(10).CrossAlign(primitives.CrossAxisStart)
}

// selectCard renders the Select in its closed, disabled and opened states. The
// real menu opens on the overlay stack, which the offscreen renderer cannot
// host (no OverlayManager), so the opened state is drawn as a labelled static
// PopupMenu built from the same option rows, with the selected option checked —
// exactly as it appears when opened below the trigger.
func selectCard(theme *tasteful.Theme) widget.Widget {
	c := theme.Colors
	sel := component.Select(theme,
		component.SelectPlaceholder("Choose a model"),
		component.SelectSelected("drama-auto"),
		component.SelectLabel("Model"),
		component.SelectWidth(280),
		component.SelectMenuWidth(280),
		component.SelectGroups(
			component.SelectGroup{Label: "Default", Items: []component.SelectItem{
				{Value: "default", Label: "Default"},
			}},
			component.SelectGroup{Label: "Drama", Items: []component.SelectItem{
				{Value: "drama-auto", Label: "Drama-Auto", Secondary: "auto"},
				{Value: "drama-turbo", Label: "Drama-Turbo", Secondary: "turbo"},
			}},
			component.SelectGroup{Label: "Anthropic", Items: []component.SelectItem{
				{Value: "claude-3.7", Label: "Claude 3.7", Secondary: "fast"},
				{Value: "claude-3.5", Label: "Claude 3.5", Disabled: true},
			}},
		),
	)
	disabled := component.Select(theme,
		component.SelectPlaceholder("Choose a model"),
		component.SelectSelected("claude-3.7"),
		component.SelectDisabled(true),
		component.SelectWidth(280),
	)

	items := sel.MenuItems()
	hi := -1
	for i, it := range items {
		if it.Checked {
			hi = i
			break
		}
	}
	opened := component.PopupMenu(theme, items,
		component.PopupMenuLabel("Model"),
		component.PopupMenuWidth(280),
		component.PopupMenuHighlight(hi),
		component.PopupMenuRowHeight(36),
	)

	return primitives.Box(
		sel,
		disabled,
		primitives.Box(
			primitives.Text("Opened").FontSize(11).Color(c.TextSecondary),
			opened,
		).Gap(4).CrossAlign(primitives.CrossAxisStart),
	).Gap(14).CrossAlign(primitives.CrossAxisStart)
}

// toolbarIcon returns the gogpu/ui built-in icon data for name, or an empty
// value when the name is unknown (the toolbar painter draws nothing for it).
func toolbarIcon(name string) icon.IconData {
	data, _ := icon.DefaultRegistry().Get(name)
	return data
}

// dockingWidget builds a docking host with panels docked into the edge zones so
// the tab bars and content render (a host with only centre content draws just
// the centre widget, which reads as an empty card).
func dockingWidget(theme *tasteful.Theme) widget.Widget {
	c := theme.Colors
	host := component.DockingHost(theme,
		docking.CenterContent(primitives.Text("Editor").FontSize(13).Color(c.Text)),
	)
	// At the narrow 420px content column the docked side panels are too thin to
	// fit a title together with a close button, so the tab bar clips the label
	// ("Explore✕"). The docking host exposes no panel minimum, so the demo
	// keeps the side panels closeable-off: the title has the full tab width and
	// no longer clips. The wide bottom panel keeps its close affordance.
	host.Dock(docking.NewPanel(
		docking.PanelTitle("Explorer"),
		docking.PanelContent(primitives.Text("Files").FontSize(12).Color(c.TextSecondary)),
	), docking.Left)
	host.Dock(docking.NewPanel(
		docking.PanelTitle("Outline"),
		docking.PanelContent(primitives.Text("Symbols").FontSize(12).Color(c.TextSecondary)),
	), docking.Right)
	host.Dock(docking.NewPanel(
		docking.PanelTitle("Terminal"),
		docking.PanelContent(primitives.Text("$").FontSize(12).Color(c.TextSecondary)),
		docking.Closeable(true),
	), docking.Bottom)
	return host
}

// sideNavCard shows the SideNav expanded and collapsed side by side, with the
// collapse state held in the external demoNavCollapsed signal.
func sideNavCard(theme *tasteful.Theme) widget.Widget {
	items := func() []widget.Widget {
		return []widget.Widget{
			component.NavItem(theme, "Home",
				component.NavItemIcon(icon.DefaultRegistry(), "gear"),
				component.NavItemSelected(true),
			),
			component.NavItem(theme, "Search",
				component.NavItemIcon(icon.DefaultRegistry(), "search"),
			),
			component.NavItem(theme, "Add",
				component.NavItemIcon(icon.DefaultRegistry(), "plus"),
				component.NavItemBadge(3),
			),
		}
	}
	return primitives.VBox(
		component.SideNav(theme,
			component.SideNavCollapsed(false),
			component.SideNavItems(items()...),
		),
		component.SideNav(theme,
			component.SideNavCollapsed(demoNavCollapsed.Get()),
			component.SideNavItems(items()...),
		),
	).Gap(12).CrossAlign(primitives.CrossAxisStart)
}

// badgeWidget returns a badge sample wrapped so it keeps its intrinsic pill width.
func badgeWidget(theme *tasteful.Theme) widget.Widget {
	b := component.Badge(theme)
	b.SetCount(5)
	return primitives.Box(b).CrossAlign(primitives.CrossAxisStart)
}

// progressWidget returns a circular progress sample.
func progressWidget(theme *tasteful.Theme) widget.Widget {
	p := component.Progress(theme, progress.ShowLabel(true))
	p.SetValue(0.6)
	return p
}

// progressBarWidget returns a linear progress bar sample.
func progressBarWidget(theme *tasteful.Theme) widget.Widget {
	p := component.ProgressBar(theme)
	p.SetValue(0.65)
	return p
}

// iconsWidget shows the built-in gogpu/ui icon set next to the bundled
// Phosphor set. Both are drawn as vectors in the theme's text color.
func iconsWidget(theme *tasteful.Theme) widget.Widget {
	c := theme.Colors

	caption := func(s string) widget.Widget {
		return primitives.Text(s).FontSize(11).Color(c.TextSecondary)
	}

	builtin := make([]widget.Widget, 0, 4)
	for _, name := range []string{"check", "search", "settings", "plus"} {
		builtin = append(builtin, component.Icon(theme, name, icon.Size(component.IconSizeXL)))
	}

	phosphorIcons := make([]widget.Widget, 0, 4)
	for _, name := range []string{"heart", "star", "bell", "lightning"} {
		phosphorIcons = append(phosphorIcons, component.IconFrom(theme, phosphor.Set, name, icon.Size(component.IconSizeXL)))
	}

	return primitives.Box(
		caption("gogpu/ui built-in"),
		primitives.HBox(builtin...).Gap(16),
		caption("Phosphor"),
		primitives.HBox(phosphorIcons...).Gap(16),
	).Gap(8)
}
