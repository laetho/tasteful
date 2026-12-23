package component

import (
	"testing"

	"github.com/gogpu/ui/core/chip"
	"github.com/gogpu/ui/core/collapsible"
	"github.com/gogpu/ui/core/datatable"
	"github.com/gogpu/ui/core/docking"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/gridview"
	"github.com/gogpu/ui/core/listview"
	"github.com/gogpu/ui/core/menu"
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/core/progressbar"
	"github.com/gogpu/ui/core/radio"
	"github.com/gogpu/ui/core/splitview"
	"github.com/gogpu/ui/core/stripe"
	"github.com/gogpu/ui/core/tabview"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/core/titlebar"
	"github.com/gogpu/ui/core/toolbar"
	"github.com/gogpu/ui/core/treeview"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// renderCase builds one core wrapper in a particular state and renders it
// offscreen, asserting the output is not blank.
type renderCase struct {
	name string
	// w,h is the offscreen render size.
	w, h float32
	// build returns the widget to render.
	build func(th *tasteful.Theme) widget.Widget
}

// wrapperRenderCases covers every core widget the package wraps, each in its
// default state plus the state variants that matter (disabled, selected,
// expanded, active, focused, value set). Rendering offscreen exercises the
// Tasteful painter against the core widget's state machine, so a blank frame
// means the painter failed to draw that state.
func wrapperRenderCases() []renderCase {
	return []renderCase{
		{"Chip", 160, 40, func(th *tasteful.Theme) widget.Widget {
			return Chip(th, chip.Label("Chip"))
		}},
		{"Chip selected", 160, 40, func(th *tasteful.Theme) widget.Widget {
			return Chip(th, chip.Label("Chip"), chip.Selected(true))
		}},
		{"Chip disabled", 160, 40, func(th *tasteful.Theme) widget.Widget {
			return Chip(th, chip.Label("Chip"), chip.Disabled(true))
		}},
		{"Collapsible collapsed", 240, 60, func(th *tasteful.Theme) widget.Widget {
			return Collapsible(th, collapsible.Title("Section"), collapsible.Content(primitives.Text("Body")))
		}},
		{"Collapsible expanded", 240, 120, func(th *tasteful.Theme) widget.Widget {
			return Collapsible(th, collapsible.Title("Section"), collapsible.Content(primitives.Text("Body")), collapsible.Expanded(true))
		}},
		{"DataTable", 300, 120, func(th *tasteful.Theme) widget.Widget {
			return DataTable(th,
				datatable.Columns([]datatable.Column{{Key: "name", Title: "Name"}}),
				datatable.RowCount(3),
				datatable.CellValue(func(int, string) string { return "value" }),
			)
		}},
		{"DataTable disabled", 300, 120, func(th *tasteful.Theme) widget.Widget {
			return DataTable(th,
				datatable.Columns([]datatable.Column{{Key: "name", Title: "Name"}}),
				datatable.RowCount(3),
				datatable.CellValue(func(int, string) string { return "value" }),
				datatable.Disabled(true),
			)
		}},
		{"DataTable selected row", 300, 120, func(th *tasteful.Theme) widget.Widget {
			return DataTable(th,
				datatable.Columns([]datatable.Column{{Key: "name", Title: "Name"}}),
				datatable.RowCount(3),
				datatable.CellValue(func(int, string) string { return "value" }),
				datatable.SelectedRow(1),
			)
		}},
		{"Dropdown", 200, 40, func(th *tasteful.Theme) widget.Widget {
			return Dropdown(th, dropdown.Items("One", "Two", "Three"), dropdown.Selected(1))
		}},
		{"Dropdown disabled", 200, 40, func(th *tasteful.Theme) widget.Widget {
			return Dropdown(th, dropdown.Items("One", "Two", "Three"), dropdown.Selected(0), dropdown.Disabled(true))
		}},
		{"GridView", 200, 140, func(th *tasteful.Theme) widget.Widget {
			return GridView(th,
				gridview.ItemCount(6),
				gridview.Columns(3),
				gridview.ItemSize(50, 50),
				gridview.BuildCell(func(i int, _ gridview.CellContext) widget.Widget {
					return primitives.Text("cell").Color(th.Colors.Text)
				}),
			)
		}},
		{"GridView selected", 200, 140, func(th *tasteful.Theme) widget.Widget {
			return GridView(th,
				gridview.ItemCount(6),
				gridview.Columns(3),
				gridview.ItemSize(50, 50),
				gridview.SelectionModeOpt(gridview.SelectionSingle),
				gridview.SelectedIndex(2),
				gridview.BuildCell(func(i int, _ gridview.CellContext) widget.Widget {
					return primitives.Text("cell").Color(th.Colors.Text)
				}),
			)
		}},
		{"ListView", 200, 140, func(th *tasteful.Theme) widget.Widget {
			return ListView(th,
				listview.ItemCount(4),
				listview.FixedItemHeight(28),
				listview.BuildItem(func(_ listview.ItemContext) widget.Widget {
					return primitives.Text("item").Color(th.Colors.Text)
				}),
			)
		}},
		{"ListView selected", 200, 140, func(th *tasteful.Theme) widget.Widget {
			return ListView(th,
				listview.ItemCount(4),
				listview.FixedItemHeight(28),
				listview.SelectionModeOpt(listview.SelectionSingle),
				listview.SelectedIndex(1),
				listview.BuildItem(func(_ listview.ItemContext) widget.Widget {
					return primitives.Text("item").Color(th.Colors.Text)
				}),
			)
		}},
		{"MenuBar", 300, 40, func(th *tasteful.Theme) widget.Widget {
			return MenuBar(th, []menu.TopMenu{
				{Label: "File", Items: []menu.MenuItem{menu.Item("New", "Ctrl+N", nil)}},
				{Label: "Edit"},
			})
		}},
		{"Popover", 200, 60, func(th *tasteful.Theme) widget.Widget {
			return Popover(th,
				popover.TriggerWidget(primitives.Text("Trigger").Color(th.Colors.Text)),
				popover.Content(primitives.Text("Content").Color(th.Colors.Text)),
			)
		}},
		{"ProgressBar", 200, 40, func(th *tasteful.Theme) widget.Widget {
			return ProgressBar(th, progressbar.Value(0.65))
		}},
		{"ProgressBar disabled", 200, 40, func(th *tasteful.Theme) widget.Widget {
			return ProgressBar(th, progressbar.Value(0.65), progressbar.Disabled(true))
		}},
		{"RadioGroup", 200, 60, func(th *tasteful.Theme) widget.Widget {
			return RadioGroup(th,
				radio.Items(radio.ItemDef{Value: "a", Label: "Alpha"}, radio.ItemDef{Value: "b", Label: "Beta"}),
				radio.Selected("a"),
			)
		}},
		{"RadioGroup disabled", 200, 60, func(th *tasteful.Theme) widget.Widget {
			return RadioGroup(th,
				radio.Items(radio.ItemDef{Value: "a", Label: "Alpha"}, radio.ItemDef{Value: "b", Label: "Beta"}),
				radio.Selected("a"),
				radio.GroupDisabled(true),
			)
		}},
		{"ScrollView", 200, 120, func(th *tasteful.Theme) widget.Widget {
			return ScrollView(th, primitives.Box(
				primitives.Text("Line 1").Color(th.Colors.Text),
				primitives.Text("Line 2").Color(th.Colors.Text),
			).Gap(4))
		}},
		{"SplitView", 300, 120, func(th *tasteful.Theme) widget.Widget {
			return SplitView(th,
				splitview.First(primitives.Text("Left").Color(th.Colors.Text)),
				splitview.Second(primitives.Text("Right").Color(th.Colors.Text)),
			)
		}},
		{"Stripe", 240, 90, func(th *tasteful.Theme) widget.Widget {
			return Stripe(th,
				stripe.TopItems(stripe.Button{ID: "a", Label: "A"}, stripe.Button{ID: "b", Label: "B"}),
				stripe.ShowLabels(true),
			)
		}},
		{"Stripe active", 240, 90, func(th *tasteful.Theme) widget.Widget {
			return Stripe(th,
				stripe.TopItems(stripe.Button{ID: "a", Label: "A"}, stripe.Button{ID: "b", Label: "B"}),
				stripe.ActiveID("b"),
				stripe.ShowLabels(true),
			)
		}},
		{"TabView", 260, 120, func(th *tasteful.Theme) widget.Widget {
			return TabView(th, []tabview.Tab{
				{Label: "One", Content: primitives.Text("one").Color(th.Colors.Text)},
				{Label: "Two", Content: primitives.Text("two").Color(th.Colors.Text)},
			})
		}},
		{"TabView disabled tab", 260, 120, func(th *tasteful.Theme) widget.Widget {
			return TabView(th, []tabview.Tab{
				{Label: "One", Content: primitives.Text("one").Color(th.Colors.Text)},
				{Label: "Two", Disabled: true, Content: primitives.Text("two").Color(th.Colors.TextSecondary)},
			})
		}},
		{"TextField", 200, 40, func(th *tasteful.Theme) widget.Widget {
			return TextField(th, textfield.Placeholder("Type here..."))
		}},
		{"TextField value", 200, 40, func(th *tasteful.Theme) widget.Widget {
			return TextField(th, textfield.InitialValue("Filled"))
		}},
		{"TextField disabled", 200, 40, func(th *tasteful.Theme) widget.Widget {
			return TextField(th, textfield.Placeholder("Disabled"), textfield.Disabled(true))
		}},
		{"TitleBar", 300, 40, func(th *tasteful.Theme) widget.Widget {
			return TitleBar(th, titlebar.Title("Window"))
		}},
		{"Toolbar", 300, 40, func(th *tasteful.Theme) widget.Widget {
			add, _ := icon.DefaultRegistry().Get("add")
			del, _ := icon.DefaultRegistry().Get("trash")
			return Toolbar(th, toolbar.Items(
				toolbar.TextIconButton("Add", add, nil),
				toolbar.Separator(),
				toolbar.TextIconButton("Delete", del, nil),
			))
		}},
		{"TreeView", 240, 140, func(th *tasteful.Theme) widget.Widget {
			return TreeView(th, treeview.Root(&treeview.TreeNode{
				ID: "root", Label: "Root", Expanded: true,
				Children: []*treeview.TreeNode{{ID: "a", Label: "Child A"}},
			}))
		}},
		{"TreeView selected", 240, 140, func(th *tasteful.Theme) widget.Widget {
			return TreeView(th, treeview.Root(&treeview.TreeNode{
				ID: "root", Label: "Root", Expanded: true,
				Children: []*treeview.TreeNode{{ID: "a", Label: "Child A"}},
			}), treeview.SelectedNodeID("a"))
		}},
		{"DockingHost", 360, 160, func(th *tasteful.Theme) widget.Widget {
			host := DockingHost(th, docking.CenterContent(primitives.Text("Editor").Color(th.Colors.Text)))
			host.Dock(docking.NewPanel(
				docking.PanelTitle("Explorer"),
				docking.PanelContent(primitives.Text("Files").Color(th.Colors.TextSecondary)),
			), docking.Left)
			return host
		}},
	}
}

func TestWrapperStatesRenderNotBlank(t *testing.T) {
	themes := []struct {
		name string
		th   *tasteful.Theme
	}{
		{"light", tasteful.New()},
		{"dark", tasteful.NewDark()},
	}
	for _, tc := range themes {
		for _, c := range wrapperRenderCases() {
			t.Run(tc.name+"/"+c.name, func(t *testing.T) {
				w := c.build(tc.th)
				if w == nil {
					t.Fatal("constructor returned nil")
				}
				r := offscreen.NewRenderer(int(c.w), int(c.h), offscreen.WithTheme(tc.th.AsTheme()))
				r.Render(primitives.Box(w))
				if isBlankImage(r.Image()) {
					t.Error("rendered widget is blank")
				}
			})
		}
	}
}
