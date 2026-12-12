package component_test

import (
	"testing"

	"github.com/gogpu/ui/core/collapsible"
	"github.com/gogpu/ui/core/datatable"
	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/gridview"
	"github.com/gogpu/ui/core/linechart"
	"github.com/gogpu/ui/core/listview"
	"github.com/gogpu/ui/core/menu"
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/core/radio"
	"github.com/gogpu/ui/core/tabview"
	"github.com/gogpu/ui/core/titlebar"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/component"
)

// smokeCase builds one component with a representative configuration.
type smokeCase struct {
	name  string
	build func(th *tasteful.Theme) widget.Widget
}

// smokeCases covers every public constructor in the package.
func smokeCases() []smokeCase {
	return []smokeCase{
		{"Alert", func(th *tasteful.Theme) widget.Widget {
			return component.Alert(th,
				component.AlertTitle("Heads up"),
				component.AlertText("Something changed."),
			)
		}},
		{"Avatar", func(th *tasteful.Theme) widget.Widget {
			return component.Avatar(th, component.AvatarInitials("Ada Lovelace"))
		}},
		{"Badge", func(th *tasteful.Theme) widget.Widget {
			b := component.Badge(th)
			b.SetCount(5)
			return b
		}},
		{"Breadcrumbs", func(th *tasteful.Theme) widget.Widget {
			return component.Breadcrumbs(th,
				component.BreadcrumbItem{Label: "Home"},
				component.BreadcrumbItem{Label: "Library", Current: true},
			)
		}},
		{"Button", func(th *tasteful.Theme) widget.Widget { return component.Button(th) }},
		{"Card", func(th *tasteful.Theme) widget.Widget {
			return component.Card(th,
				component.CardTitle("Card"),
				component.CardBody(primitives.Text("Body")),
			)
		}},
		{"Checkbox", func(th *tasteful.Theme) widget.Widget { return component.Checkbox(th) }},
		{"Chip", func(th *tasteful.Theme) widget.Widget { return component.Chip(th) }},
		{"Collapsible", func(th *tasteful.Theme) widget.Widget {
			return component.Collapsible(th, collapsible.Title("Section"))
		}},
		{"DataTable", func(th *tasteful.Theme) widget.Widget {
			return component.DataTable(th,
				datatable.Columns([]datatable.Column{{Key: "name", Title: "Name"}}),
				datatable.RowCount(2),
				datatable.CellValue(func(int, string) string { return "value" }),
			)
		}},
		{"Dialog", func(th *tasteful.Theme) widget.Widget {
			return component.Dialog(th,
				component.DialogTitle("Confirm"),
				component.DialogContent(primitives.Text("Body")),
				component.DialogActions(dialog.Action{Label: "Cancel"}, dialog.Action{Label: "OK"}),
			)
		}},
		{"Divider", func(th *tasteful.Theme) widget.Widget { return component.Divider(th) }},
		{"DockingHost", func(th *tasteful.Theme) widget.Widget { return component.DockingHost(th) }},
		{"Dropdown", func(th *tasteful.Theme) widget.Widget {
			return component.Dropdown(th, dropdown.Items("One", "Two"))
		}},
		{"Select", func(th *tasteful.Theme) widget.Widget {
			return component.Select(th,
				component.SelectItems(component.SelectItem{Value: "one", Label: "One"}, component.SelectItem{Value: "two", Label: "Two"}),
				component.SelectSelected("one"),
			)
		}},
		{"Eyebrow", func(th *tasteful.Theme) widget.Widget {
			return component.Eyebrow(th, "Section")
		}},
		{"Field", func(th *tasteful.Theme) widget.Widget {
			return component.Field(th,
				component.FieldLabel("Name"),
				component.FieldControl(component.TextField(th)),
				component.FieldHint("Shown in the title bar."),
			)
		}},
		{"GridView", func(th *tasteful.Theme) widget.Widget {
			return component.GridView(th,
				gridview.ItemCount(4),
				gridview.Columns(2),
				gridview.BuildCell(func(int, gridview.CellContext) widget.Widget {
					return primitives.Text("cell")
				}),
			)
		}},
		{"Icon", func(th *tasteful.Theme) widget.Widget {
			return component.Icon(th, "check")
		}},
		{"LineChart", func(th *tasteful.Theme) widget.Widget {
			return component.LineChart(th,
				linechart.SeriesData([]linechart.Series{{
					Label:  "series",
					Points: []linechart.DataPoint{{Value: 1}, {Value: 3}},
				}}),
			)
		}},
		{"Link", func(th *tasteful.Theme) widget.Widget {
			return component.Link(th, "Documentation", func() {})
		}},
		{"ListView", func(th *tasteful.Theme) widget.Widget {
			return component.ListView(th,
				listview.ItemCount(3),
				listview.BuildItem(func(listview.ItemContext) widget.Widget {
					return primitives.Text("row")
				}),
			)
		}},
		{"ListRow", func(th *tasteful.Theme) widget.Widget {
			return component.ListRow(th,
				component.ListRowTitle("Design review"),
				component.ListRowSubtitle("project: tasteful"),
				component.ListRowOnClick(func() {}),
			)
		}},
		{"Pressable", func(th *tasteful.Theme) widget.Widget {
			return component.Pressable(th,
				primitives.Box(primitives.Text("Run")).Padding(8),
				component.PressableOnClick(func() {}),
			)
		}},
		{"MenuBar", func(th *tasteful.Theme) widget.Widget {
			return component.MenuBar(th, []menu.TopMenu{{
				Label: "File",
				Items: []menu.MenuItem{menu.Item("New", "Ctrl+N", nil)},
			}})
		}},
		{"Pagination", func(th *tasteful.Theme) widget.Widget {
			return component.Pagination(th,
				component.PaginationPage(2),
				component.PaginationCount(10),
			)
		}},
		{"Popover", func(th *tasteful.Theme) widget.Widget {
			return component.Popover(th,
				popover.TriggerWidget(primitives.Text("Trigger")),
				popover.Content(primitives.Text("Content")),
			)
		}},
		{"Progress", func(th *tasteful.Theme) widget.Widget { return component.Progress(th) }},
		{"ProgressBar", func(th *tasteful.Theme) widget.Widget { return component.ProgressBar(th) }},
		{"RadioGroup", func(th *tasteful.Theme) widget.Widget {
			return component.RadioGroup(th, radio.Items(radio.ItemDef{Value: "a", Label: "A"}, radio.ItemDef{Value: "b", Label: "B"}), radio.Selected("a"))
		}},
		{"ScrollView", func(th *tasteful.Theme) widget.Widget {
			return component.ScrollView(th, primitives.Text("content"))
		}},
		{"ChipGroup", func(th *tasteful.Theme) widget.Widget {
			return component.ChipGroup(th, component.ChipGroupItems("All", "Running"), component.ChipGroupSelected(1))
		}},
		{"Flow", func(th *tasteful.Theme) widget.Widget {
			return component.Flow(component.FlowItems(component.Tag(th, "One"), component.Tag(th, "Two")))
		}},
		{"PanelSplit", func(th *tasteful.Theme) widget.Widget {
			return component.PanelSplit(th,
				component.PanelSplitFirst(primitives.Text("Side")),
				component.PanelSplitSecond(primitives.Text("Main")),
			)
		}},
		{"ScrollArea", func(th *tasteful.Theme) widget.Widget {
			return component.ScrollArea(th, primitives.Text("Content"))
		}},
		{"Segmented", func(th *tasteful.Theme) widget.Widget {
			return component.Segmented(th,
				component.SegmentedItems("Canvas", "Split"),
				component.SegmentedSelected(0),
			)
		}},
		{"Skeleton", func(th *tasteful.Theme) widget.Widget {
			return component.Skeleton(th, component.SkeletonLines(2))
		}},
		{"Slider", func(th *tasteful.Theme) widget.Widget { return component.Slider(th) }},
		{"Spinner", func(th *tasteful.Theme) widget.Widget { return component.Spinner(th) }},
		{"SplitView", func(th *tasteful.Theme) widget.Widget { return component.SplitView(th) }},
		{"StatusDot", func(th *tasteful.Theme) widget.Widget {
			return component.StatusDot(th, component.StatusDotLabel("Synced"))
		}},
		{"Steps", func(th *tasteful.Theme) widget.Widget {
			return component.Steps(th,
				component.StepsItems("One", "Two", "Three"),
				component.StepsActive(1),
			)
		}},
		{"Stripe", func(th *tasteful.Theme) widget.Widget { return component.Stripe(th) }},
		{"Switch", func(th *tasteful.Theme) widget.Widget {
			return component.Switch(th, component.SwitchLabel("Toggle"))
		}},
		{"TabView", func(th *tasteful.Theme) widget.Widget {
			return component.TabView(th, []tabview.Tab{
				{Label: "One", Content: primitives.Text("one")},
				{Label: "Two", Content: primitives.Text("two")},
			})
		}},
		{"Tag", func(th *tasteful.Theme) widget.Widget { return component.Tag(th, "Tag") }},
		{"TextField", func(th *tasteful.Theme) widget.Widget { return component.TextField(th) }},
		{"TitleBar", func(th *tasteful.Theme) widget.Widget {
			return component.TitleBar(th, titlebar.Title("Window"))
		}},
		{"Toolbar", func(th *tasteful.Theme) widget.Widget { return component.Toolbar(th) }},
		{"Tooltip", func(th *tasteful.Theme) widget.Widget {
			return component.Tooltip(th,
				popover.TriggerWidget(primitives.Text("Trigger")),
				popover.TooltipText("Hint"),
			)
		}},
		{"TreeView", func(th *tasteful.Theme) widget.Widget {
			return component.TreeView(th)
		}},
		{"EmptyState", func(th *tasteful.Theme) widget.Widget {
			return component.EmptyState(th, "No connections", "Create one to begin.")
		}},
		{"ErrorRow", func(th *tasteful.Theme) widget.Widget {
			return component.ErrorRow(th, "Could not reach the server.")
		}},
		{"LoadingRow", func(th *tasteful.Theme) widget.Widget {
			return component.LoadingRow(th, "Loading…")
		}},
		{"PageHeader", func(th *tasteful.Theme) widget.Widget {
			return component.PageHeader(th, component.PageHeaderTitle("Models"))
		}},
		{"PanelHeader", func(th *tasteful.Theme) widget.Widget {
			return component.PanelHeader(th, "Inspector")
		}},
		{"SectionList", func(th *tasteful.Theme) widget.Widget {
			return component.SectionList(th,
				component.SectionListItems(
					component.SectionItem{Label: "General", Group: "Appearance"},
					component.SectionItem{Label: "Appearance"},
				),
			)
		}},
		{"SideNav", func(th *tasteful.Theme) widget.Widget {
			return component.SideNav(th,
				component.SideNavItems(component.NavItem(th, "Models")),
			)
		}},
		{"Surface", func(th *tasteful.Theme) widget.Widget {
			return component.Surface(th, component.SurfaceTitle("Appearance"))
		}},
	}
}

// TestSmokeEveryComponent builds and lays out every component in the light
// theme, the dark theme, and with a nil theme.
func TestSmokeEveryComponent(t *testing.T) {
	themes := []struct {
		name string
		th   *tasteful.Theme
	}{
		{"light", tasteful.New()},
		{"dark", tasteful.NewDark()},
		{"nil", nil},
	}

	constraints := geometry.Loose(geometry.Sz(600, 300))

	for _, tc := range themes {
		for _, c := range smokeCases() {
			t.Run(tc.name+"/"+c.name, func(t *testing.T) {
				ctx := widget.NewContext()
				w := c.build(tc.th)
				if w == nil {
					t.Fatal("constructor returned nil")
				}
				size := w.Layout(ctx, constraints)
				if size.Width < 0 || size.Height < 0 {
					t.Fatalf("negative layout size %v", size)
				}
				// Dialog is an overlay: the window sizes it when presenting,
				// so an empty standalone layout is correct.
				if c.name == "Dialog" {
					return
				}
				if size.Width == 0 && size.Height == 0 {
					t.Fatalf("%s laid out to zero", c.name)
				}
			})
		}
	}
}
