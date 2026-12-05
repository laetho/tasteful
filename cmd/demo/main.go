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
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/gogpu/gg"
	_ "github.com/gogpu/gg/gpu" // register the GPU SDF accelerator
	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/chip"
	"github.com/gogpu/ui/core/collapsible"
	"github.com/gogpu/ui/core/datatable"
	"github.com/gogpu/ui/core/dialog"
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
	"github.com/gogpu/ui/core/toolbar"
	"github.com/gogpu/ui/core/treeview"
	"github.com/gogpu/ui/desktop"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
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
	cardHeight     = 200
)

func main() {
	images := flag.Bool("images", false, "render the showcase to PNGs instead of launching the windowed app")
	themeName := flag.String("theme", "dark", "initial colour set: light, dark or omarchy")
	flag.Parse()

	if *images {
		renderImages()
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
		uiApp.SetRoot(buildUI(theme, sets))
		// The loop is demand-driven, so ask for a frame explicitly.
		gogpuApp.RequestRedraw()
	}

	uiApp.SetRoot(buildUI(theme, sets))

	if err := desktop.Run(gogpuApp, uiApp); err != nil {
		log.Fatal(err)
	}
}

// renderImages renders the showcase to cmd/demo/out/{light,dark}.png.
func renderImages() {
	// The gg/gpu import registers a global GPU accelerator whose presence makes
	// the offscreen rasterizer produce an empty (transparent) image. Shut it
	// down so the PNG path falls back to CPU rendering. The windowed app never
	// calls this function, so its GPU acceleration is unaffected.
	gg.CloseAccelerator()

	outDir := "cmd/demo/out"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	themes := []struct {
		name  string
		theme *tasteful.Theme
	}{
		{"light", tasteful.New()},
		{"dark", tasteful.NewDark()},
	}

	for _, t := range themes {
		img := renderApp(t.theme)
		path := filepath.Join(outDir, t.name+".png")
		f, err := os.Create(path)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			f.Close()
			log.Fatal(err)
		}
		f.Close()
		log.Printf("wrote %s", path)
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
func buildUI(theme *tasteful.Theme, sets *colorSets) widget.Widget {
	c := theme.Colors
	return primitives.HBox(
		sidebar(theme, sets),
		primitives.Expanded(component.ScrollView(theme, content(theme))),
	).Background(c.Background)
}

// renderApp builds the app layout for the given theme and renders it.
func renderApp(theme *tasteful.Theme) *image.RGBA {
	r := offscreen.NewRenderer(canvasW, canvasH, offscreen.WithTheme(theme.AsTheme()))
	// The offscreen renderer supplies loose constraints. A fixed-size Box would
	// not do here: it hands its child a loose height, which leaves the sidebar
	// rail at its natural height instead of filling the canvas. pinned lays the
	// tree out exactly like the windowed app (tight window constraints) does.
	// The offscreen path has no event loop, so the switcher is mounted in a
	// static state: every available set is listed with the one matching the
	// rendered theme selected, and selecting does nothing.
	selected := "light"
	if theme.IsDark() {
		selected = "dark"
	}
	pal, _ := loadOmarchy()
	sets := &colorSets{
		choices:  colorSetChoices(pal),
		selected: selected,
		onSelect: func(string) {},
	}
	r.Render(&pinned{child: buildUI(theme, sets), width: canvasW, height: canvasH})
	return r.Image()
}

// pinned lays its child out with tight constraints of a fixed size, mirroring
// the constraints a window gives its root widget.
type pinned struct {
	child         widget.Widget
	width, height float32
}

func (p *pinned) Layout(ctx widget.Context, _ geometry.Constraints) geometry.Size {
	return widget.LayoutChild(p.child, ctx, geometry.Tight(geometry.Sz(p.width, p.height)))
}

func (p *pinned) Draw(ctx widget.Context, canvas widget.Canvas) {
	widget.DrawChild(p.child, ctx, canvas)
}

func (p *pinned) Event(ctx widget.Context, e event.Event) bool {
	return p.child.Event(ctx, e)
}

func (p *pinned) Children() []widget.Widget { return []widget.Widget{p.child} }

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
func content(theme *tasteful.Theme) *primitives.BoxWidget {
	c := theme.Colors
	return primitives.Box(
		primitives.Text("Components").FontSize(22).Bold().Color(c.Text),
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
			card(theme, "Stripe", component.Stripe(theme,
				stripe.TopItems(
					stripe.Button{ID: "a", Label: "A"},
					stripe.Button{ID: "b", Label: "B"},
				),
				stripe.ShowLabels(true),
			)),
			card(theme, "TextField", component.TextField(theme,
				textfield.Placeholder("Type here..."),
			)),
		),
		row(
			card(theme, "Dropdown", component.Dropdown(theme,
				dropdown.Items("One", "Two", "Three"),
				dropdown.Selected(0),
			)),
			card(theme, "Dialog", component.Dialog(theme,
				dialog.Title("Confirm"),
				dialog.Content(primitives.Text("Are you sure?").Color(c.TextSecondary)),
				dialog.Actions(
					dialog.Action{Label: "Cancel"},
					dialog.Action{Label: "OK"},
				),
			)),
		),
		row(
			card(theme, "TitleBar", component.TitleBar(theme,
				titlebar.Title("Window"),
			)),
			card(theme, "Toolbar", component.Toolbar(theme,
				toolbar.Items(
					toolbar.Item{Kind: toolbar.ItemButton, Label: "Copy"},
					toolbar.Item{Kind: toolbar.ItemSeparator},
					toolbar.Item{Kind: toolbar.ItemButton, Label: "Paste"},
				),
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
		row(
			card(theme, "Popover", component.Popover(theme,
				popover.TriggerWidget(primitives.Text("Hover me").Color(c.Text)),
				popover.Content(primitives.Text("Popover content").Color(c.Text)),
			)),
			card(theme, "Tooltip", component.Tooltip(theme,
				popover.TriggerWidget(primitives.Text("Hover").Color(c.Text)),
				popover.TooltipText("Tooltip text"),
			)),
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
			card(theme, "TabView", component.TabView(theme,
				[]tabview.Tab{
					{Label: "One", Content: primitives.Text("Tab one").Color(c.Text)},
					{Label: "Two", Content: primitives.Text("Tab two").Color(c.Text)},
				},
			)),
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
			card(theme, "Docking", primitives.Box(component.DockingHost(theme,
				docking.CenterContent(primitives.Text("Center").Color(c.Text)),
			)).Height(120)),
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
			card(theme, "Tag", primitives.Box(primitives.HBox(
				component.Tag(theme, "Neutral"),
				component.Tag(theme, "Accent", component.TagVariantOpt(component.TagAccent)),
				component.Tag(theme, "Success", component.TagVariantOpt(component.TagSuccess)),
				component.Tag(theme, "Danger", component.TagVariantOpt(component.TagDanger)),
				component.Tag(theme, "Removable", component.TagRemovable(nil)),
			).Gap(8)).CrossAlign(primitives.CrossAxisStart)),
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
		row(
			card(theme, "Steps", component.Steps(theme,
				component.StepsItems("Details", "Review", "Deploy"),
				component.StepsActive(1),
			)),
			primitives.Box(),
		),
	).
		Padding(contentPadding).
		Gap(16).
		CrossAlign(primitives.CrossAxisStretch)
}

// row builds a two-column row of relative-width widgets.
func row(children ...widget.Widget) widget.Widget {
	expanded := make([]widget.Widget, len(children))
	for i := range children {
		expanded[i] = primitives.Expanded(children[i])
	}
	return primitives.HBox(expanded...).Gap(16)
}

// card wraps a component in a titled, relative-width card.
//
// Every card is a repaint boundary, so an interaction inside it (a slider
// drag, a switch toggle) invalidates only that card's layer. The render loop
// then re-records the sidebar and grid scaffolding and re-renders a single
// card texture, instead of replaying the whole scrollable page per frame.
func card(theme *tasteful.Theme, title string, content widget.Widget) *primitives.BoxWidget {
	c := theme.Colors
	box := primitives.Box(
		primitives.Text(title).FontSize(14).Bold().Color(c.Text),
		content,
		primitives.Expanded(primitives.Box()),
	).
		Height(cardHeight).
		Padding(16).
		Gap(12).
		Rounded(12).
		BorderStyle(1.5, c.InputBorder)
	box.SetRepaintBoundary(true)
	return box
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
		primitives.HBox(builtin...).Gap(12),
		caption("Phosphor"),
		primitives.HBox(phosphorIcons...).Gap(12),
	).Gap(8)
}
