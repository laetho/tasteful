package tasteful

// Components describes every widget in the Tasteful set: its package,
// painter, and props. Generated from the component inventory; edit the
// entries here when a widget gains or loses a prop.
Components: {
	alert: #Component & {
		name:    "alert"
		tag:     "alert"
		painter: "component.Alert (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			title: #Prop & {
				type:        "string"
				optional:    true
				description: "Bold heading shown above the message."
			}
			text: #Prop & {
				type:        "string"
				optional:    true
				description: "Body message."
			}
			variant: #Prop & {
				type:        "enum"
				optional:    true
				values:      ["Info", "Success", "Warning", "Danger"]
				description: "Tone of the alert."
			}
			dismissible: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Shows a close affordance when true."
			}
		}
	}
	avatar: #Component & {
		name:    "avatar"
		tag:     "avatar"
		painter: "component.Avatar (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			initials: #Prop & {
				type:        "string"
				optional:    true
				description: "Text used to derive the initials; up to two runs."
			}
			size: #Prop & {
				type:        "number"
				optional:    true
				description: "Diameter in logical pixels (default 32)."
			}
		}
	}
	badge: #Component & {
		name:    "badge"
		tag:     "badge"
		painter: "tasteful.BadgePainter"
		package: "github.com/gogpu/ui/core/badge"
		props: {
			count: #Prop & {
				type:        "number"
				optional:    true
				description: "Count displayed in the badge."
			}
			dot: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Render a small dot instead of a count pill."
			}
		}
	}
	breadcrumbs: #Component & {
		name:    "breadcrumbs"
		tag:     "breadcrumbs"
		painter: "component.Breadcrumbs (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			items: #Prop & {
				type:        "any"
				optional:    true
				description: "Trail entries: label, optional click handler, current flag."
			}
		}
	}
	button: #Component & {
		name:    "button"
		tag:     "button"
		painter: "tasteful.ButtonPainter"
		package: "github.com/gogpu/ui/core/button"
		props: {
			text: #Prop & {
				type:        "string"
				optional:    true
				description: "Button label text."
			}
			variant: #Prop & {
				type:        "enum"
				optional:    true
				values:      ["Filled", "Outlined", "TextOnly", "Tonal"]
				description: "Visual emphasis variant."
			}
			size: #Prop & {
				type:        "enum"
				optional:    true
				values:      ["Small", "Medium", "Large"]
				description: "Button size (height)."
			}
			disabled: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Disables interaction and dims the button."
			}
			leadingIcon: #Prop & {
				type:        "any"
				optional:    true
				description: "Optional vector icon drawn in the button's leading gutter before the label (left-aligns the label)."
			}
			contentAlign: #Prop & {
				type:        "enum"
				optional:    true
				values:      ["left", "center", "right"]
				description: "Label alignment within the button. Default center; left when a leading icon is set."
			}
		}
	}
	card: #Component & {
		name:    "card"
		tag:     "card"
		painter: "component.Card (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			title: #Prop & {
				type:        "string"
				optional:    true
				description: "Optional card heading."
			}
			body: #Prop & {
				type:        "any"
				optional:    true
				description: "Card content widgets."
			}
			actions: #Prop & {
				type:        "any"
				optional:    true
				description: "Action widgets pinned to the bottom right."
			}
			padding: #Prop & {
				type:        "number"
				optional:    true
				description: "Inner padding in logical pixels (default 16)."
			}
		}
	}
	checkbox: #Component & {
		name:    "checkbox"
		tag:     "checkbox"
		painter: "tasteful.CheckboxPainter"
		package: "github.com/gogpu/ui/core/checkbox"
		props: {
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Label text shown beside the box."
			}
			checked: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Whether the box is checked."
			}
			indeterminate: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Draws a dash instead of a checkmark."
			}
		}
	}
	chip: #Component & {
		name:    "chip"
		tag:     "chip"
		painter: "tasteful.ChipPainter"
		package: "github.com/gogpu/ui/core/chip"
		props: {
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Chip text."
			}
			selected: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Draws the selected state."
			}
			disabled: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Disables interaction and dims the chip."
			}
		}
	}
	collapsible: #Component & {
		name:    "collapsible"
		tag:     "collapsible"
		painter: "tasteful.CollapsiblePainter"
		package: "github.com/gogpu/ui/core/collapsible"
		props: {
			title: #Prop & {
				type:        "string"
				optional:    true
				description: "Header text."
			}
			content: #Prop & {
				type:        "any"
				optional:    true
				description: "Widget revealed when expanded."
			}
			expanded: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Initial expanded state."
			}
		}
	}
	datatable: #Component & {
		name:    "datatable"
		tag:     "datatable"
		painter: "tasteful.DataTablePainter"
		package: "github.com/gogpu/ui/core/datatable"
		props: {
			columns: #Prop & {
				type:        "any"
				optional:    true
				description: "Column definitions: key, title, width, sortable, align."
			}
			rowCount: #Prop & {
				type:        "number"
				optional:    true
				description: "Number of data rows."
			}
			rowHeight: #Prop & {
				type:        "number"
				optional:    true
				description: "Row height in logical pixels."
			}
		}
	}
	dialog: #Component & {
		name:    "dialog"
		tag:     "dialog"
		painter: "tasteful.DialogPainter"
		package: "github.com/gogpu/ui/core/dialog"
		props: {
			title: #Prop & {
				type:        "string"
				optional:    true
				description: "Dialog heading."
			}
			content: #Prop & {
				type:        "any"
				optional:    true
				description: "Dialog body widget."
			}
			dismissible: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Allows closing via backdrop or escape."
			}
		}
	}
	divider: #Component & {
		name:    "divider"
		tag:     "divider"
		painter: "component.Divider (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			orientation: #Prop & {
				type:        "enum"
				optional:    true
				values:      ["Horizontal", "Vertical"]
				description: "Direction of the rule."
			}
			thickness: #Prop & {
				type:        "number"
				optional:    true
				description: "Line thickness in logical pixels (default 1)."
			}
			inset: #Prop & {
				type:        "number"
				optional:    true
				description: "Leading and trailing inset."
			}
		}
	}
	docking: #Component & {
		name:    "docking"
		tag:     "docking"
		painter: "tasteful.DockingPainter"
		package: "github.com/gogpu/ui/core/docking"
		props: {
			centerContent: #Prop & {
				type:        "any"
				optional:    true
				description: "Widget shown in the centre zone."
			}
			leftRatio: #Prop & {
				type:        "number"
				optional:    true
				description: "Width ratio of the left zone."
			}
			rightRatio: #Prop & {
				type:        "number"
				optional:    true
				description: "Width ratio of the right zone."
			}
		}
	}
	dropdown: #Component & {
		name:    "dropdown"
		tag:     "dropdown"
		painter: "tasteful.DropdownPainter"
		package: "github.com/gogpu/ui/core/dropdown"
		props: {
			items: #Prop & {
				type:        "any"
				optional:    true
				description: "Selectable item labels."
			}
			selected: #Prop & {
				type:        "number"
				optional:    true
				description: "Index of the selected item."
			}
			placeholder: #Prop & {
				type:        "string"
				optional:    true
				description: "Text shown when nothing is selected."
			}
		}
	}
	eyebrow: #Component & {
		name:    "eyebrow"
		tag:     "eyebrow"
		painter: "component.Eyebrow (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Label text, rendered uppercase with letter tracking."
			}
			size: #Prop & {
				type:        "number"
				optional:    true
				description: "Font size in logical pixels (default 10)."
			}
		}
	}
	field: #Component & {
		name:    "field"
		tag:     "field"
		painter: "component.Field (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Field label."
			}
			control: #Prop & {
				type:        "any"
				optional:    true
				description: "Input widget wrapped by the field."
			}
			hint: #Prop & {
				type:        "string"
				optional:    true
				description: "Helper text shown below the control."
			}
			error: #Prop & {
				type:        "string"
				optional:    true
				description: "Error text; replaces the hint."
			}
			required: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Marks the label with an asterisk."
			}
		}
	}
	gridview: #Component & {
		name:    "gridview"
		tag:     "gridview"
		painter: "tasteful.GridViewPainter"
		package: "github.com/gogpu/ui/core/gridview"
		props: {
			itemCount: #Prop & {
				type:        "number"
				optional:    true
				description: "Number of cells."
			}
			columns: #Prop & {
				type:        "number"
				optional:    true
				description: "Fixed column count; zero derives it from the width."
			}
			itemSize: #Prop & {
				type:        "any"
				optional:    true
				description: "Cell width and height."
			}
		}
	}
	icon: #Component & {
		name:    "icon"
		tag:     "icon"
		painter: "component.Icon (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			name: #Prop & {
				type:        "string"
				optional:    true
				description: "Icon name resolved from the icon set."
			}
			size: #Prop & {
				type:        "number"
				optional:    true
				description: "Square size in logical pixels."
			}
			color: #Prop & {
				type:        "any"
				optional:    true
				description: "Stroke/fill colour; defaults to the theme text colour."
			}
		}
	}
	linechart: #Component & {
		name:    "linechart"
		tag:     "linechart"
		painter: "tasteful.LineChartPainter"
		package: "github.com/gogpu/ui/core/linechart"
		props: {
			series: #Prop & {
				type:        "any"
				optional:    true
				description: "Series data: label, colour, and points."
			}
			showGrid: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Draws horizontal grid lines."
			}
			yMin: #Prop & {
				type:        "number"
				optional:    true
				description: "Lower bound of the value axis."
			}
			yMax: #Prop & {
				type:        "number"
				optional:    true
				description: "Upper bound of the value axis."
			}
		}
	}
	link: #Component & {
		name:    "link"
		tag:     "link"
		painter: "component.Link (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Link text."
			}
			onClick: #Prop & {
				type:        "any"
				optional:    true
				description: "Activation callback; nil renders a non-interactive link."
			}
			color: #Prop & {
				type:        "any"
				optional:    true
				description: "Text colour; defaults to the accent."
			}
		}
	}
	listview: #Component & {
		name:    "listview"
		tag:     "listview"
		painter: "tasteful.ListViewPainter"
		package: "github.com/gogpu/ui/core/listview"
		props: {
			itemCount: #Prop & {
				type:        "number"
				optional:    true
				description: "Number of rows."
			}
			itemHeight: #Prop & {
				type:        "number"
				optional:    true
				description: "Fixed row height in logical pixels."
			}
			selectedIndex: #Prop & {
				type:        "number"
				optional:    true
				description: "Index of the selected row."
			}
		}
	}
	menubar: #Component & {
		name:    "menubar"
		tag:     "menu"
		painter: "tasteful.MenuPainter"
		package: "github.com/gogpu/ui/core/menu"
		props: {
			menus: #Prop & {
				type:        "any"
				optional:    true
				description: "Top-level menus with their items."
			}
		}
	}
	pagination: #Component & {
		name:    "pagination"
		tag:     "pagination"
		painter: "component.Pagination (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			page: #Prop & {
				type:        "number"
				optional:    true
				description: "Current page, one-based."
			}
			count: #Prop & {
				type:        "number"
				optional:    true
				description: "Total number of pages."
			}
			disabled: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Disables interaction and dims the control."
			}
		}
	}
	popover: #Component & {
		name:    "popover"
		tag:     "popover"
		painter: "tasteful.PopoverPainter"
		package: "github.com/gogpu/ui/core/popover"
		props: {
			trigger: #Prop & {
				type:        "any"
				optional:    true
				description: "Widget that opens the popover."
			}
			content: #Prop & {
				type:        "any"
				optional:    true
				description: "Popover body."
			}
		}
	}
	progress: #Component & {
		name:    "progress"
		tag:     "progress"
		painter: "tasteful.ProgressPainter"
		package: "github.com/gogpu/ui/core/progress"
		props: {
			value: #Prop & {
				type:        "number"
				optional:    true
				description: "Progress value clamped to [0, 1]."
			}
			indeterminate: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Render a rotating spinner instead of a value arc."
			}
		}
	}
	progressbar: #Component & {
		name:    "progressbar"
		tag:     "progressbar"
		painter: "tasteful.ProgressBarPainter"
		package: "github.com/gogpu/ui/core/progressbar"
		props: {
			value: #Prop & {
				type:        "number"
				optional:    true
				description: "Progress value clamped to [0, 1]."
			}
		}
	}
	radio: #Component & {
		name:    "radio"
		tag:     "radio"
		painter: "tasteful.RadioPainter"
		package: "github.com/gogpu/ui/core/radio"
		props: {
			items: #Prop & {
				type:        "any"
				optional:    true
				description: "Radio entries: value and label."
			}
			selected: #Prop & {
				type:        "string"
				optional:    true
				description: "Value of the selected item."
			}
			direction: #Prop & {
				type:        "enum"
				optional:    true
				values:      ["Vertical", "Horizontal"]
				description: "Layout direction of the group."
			}
		}
	}
	scrollview: #Component & {
		name:    "scrollview"
		tag:     "scrollview"
		painter: "tasteful.ScrollViewPainter"
		package: "github.com/gogpu/ui/core/scrollview"
		props: {
			content: #Prop & {
				type:        "any"
				optional:    true
				description: "Scrollable content widget."
			}
			orientation: #Prop & {
				type:        "enum"
				optional:    true
				values:      ["Vertical", "Horizontal"]
				description: "Scroll axis."
			}
		}
	}
	segmented: #Component & {
		name:    "segmented"
		tag:     "segmented"
		painter: "component.Segmented (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			items: #Prop & {
				type:        "any"
				optional:    true
				description: "Segment labels."
			}
			selected: #Prop & {
				type:        "number"
				optional:    true
				description: "Index of the selected segment."
			}
			disabled: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Disables interaction and dims the control."
			}
		}
	}
	skeleton: #Component & {
		name:    "skeleton"
		tag:     "skeleton"
		painter: "component.Skeleton (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			width: #Prop & {
				type:        "number"
				optional:    true
				description: "Placeholder width; zero fills the available width."
			}
			height: #Prop & {
				type:        "number"
				optional:    true
				description: "Placeholder height."
			}
			lines: #Prop & {
				type:        "number"
				optional:    true
				description: "Number of stacked lines."
			}
			circle: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Draws a circle instead of lines."
			}
		}
	}
	slider: #Component & {
		name:    "slider"
		tag:     "slider"
		painter: "tasteful.SliderPainter"
		package: "github.com/gogpu/ui/core/slider"
		props: {
			value: #Prop & {
				type:        "number"
				optional:    true
				description: "Current value."
			}
			min: #Prop & {
				type:        "number"
				optional:    true
				description: "Lower bound."
			}
			max: #Prop & {
				type:        "number"
				optional:    true
				description: "Upper bound."
			}
			step: #Prop & {
				type:        "number"
				optional:    true
				description: "Snap increment; zero keeps the slider continuous."
			}
		}
	}
	spinner: #Component & {
		name:    "spinner"
		tag:     "spinner"
		painter: "component.Spinner (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			size: #Prop & {
				type:        "number"
				optional:    true
				description: "Diameter in logical pixels (default 20)."
			}
			color: #Prop & {
				type:        "any"
				optional:    true
				description: "Dot colour; defaults to the accent."
			}
		}
	}
	splitview: #Component & {
		name:    "splitview"
		tag:     "splitview"
		painter: "tasteful.SplitViewPainter"
		package: "github.com/gogpu/ui/core/splitview"
		props: {
			first: #Prop & {
				type:        "any"
				optional:    true
				description: "Widget shown in the first pane."
			}
			second: #Prop & {
				type:        "any"
				optional:    true
				description: "Widget shown in the second pane."
			}
			initialRatio: #Prop & {
				type:        "number"
				optional:    true
				description: "Initial size ratio of the first pane."
			}
		}
	}
	statusdot: #Component & {
		name:    "statusdot"
		tag:     "statusdot"
		painter: "component.StatusDot (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			variant: #Prop & {
				type:        "enum"
				optional:    true
				values:      ["Neutral", "OK", "Busy", "Error"]
				description: "Status tone."
			}
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Optional text shown beside the dot."
			}
			pulse: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Animates the dot; busy pulses by default."
			}
		}
	}
	steps: #Component & {
		name:    "steps"
		tag:     "steps"
		painter: "component.Steps (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			items: #Prop & {
				type:        "any"
				optional:    true
				description: "Step labels."
			}
			active: #Prop & {
				type:        "number"
				optional:    true
				description: "Zero-based index of the current step."
			}
		}
	}
	stripe: #Component & {
		name:    "stripe"
		tag:     "stripe"
		painter: "tasteful.StripePainter"
		package: "github.com/gogpu/ui/core/stripe"
		props: {
			topItems: #Prop & {
				type:        "any"
				optional:    true
				description: "Buttons shown in the top group."
			}
			activeID: #Prop & {
				type:        "string"
				optional:    true
				description: "Identifier of the active button."
			}
			showLabels: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Draws labels below the icons."
			}
		}
	}
	switch: #Component & {
		name:    "switch"
		tag:     "switch"
		painter: "component.Switch (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Label shown beside the track."
			}
			on: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Initial on state."
			}
			disabled: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Disables interaction and dims the control."
			}
		}
	}
	tabview: #Component & {
		name:    "tabview"
		tag:     "tabview"
		painter: "tasteful.TabViewPainter"
		package: "github.com/gogpu/ui/core/tabview"
		props: {
			tabs: #Prop & {
				type:        "any"
				optional:    true
				description: "Tab definitions: label and content widget."
			}
			selectedIndex: #Prop & {
				type:        "number"
				optional:    true
				description: "Index of the active tab."
			}
		}
	}
	tag: #Component & {
		name:    "tag"
		tag:     "tag"
		painter: "component.Tag (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Tag text."
			}
			variant: #Prop & {
				type:        "enum"
				optional:    true
				values:      ["Neutral", "Accent", "Success", "Warning", "Danger"]
				description: "Tone of the tag."
			}
			removable: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Shows a remove affordance."
			}
		}
	}
	textfield: #Component & {
		name:    "textfield"
		tag:     "textfield"
		painter: "tasteful.TextFieldPainter"
		package: "github.com/gogpu/ui/core/textfield"
		props: {
			placeholder: #Prop & {
				type:        "string"
				optional:    true
				description: "Hint shown while empty."
			}
			value: #Prop & {
				type:        "string"
				optional:    true
				description: "Initial text."
			}
			disabled: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Disables editing and dims the field."
			}
		}
	}
	titlebar: #Component & {
		name:    "titlebar"
		tag:     "titlebar"
		painter: "tasteful.TitleBarPainter"
		package: "github.com/gogpu/ui/core/titlebar"
		props: {
			title: #Prop & {
				type:        "string"
				optional:    true
				description: "Window title."
			}
			height: #Prop & {
				type:        "number"
				optional:    true
				description: "Bar height in logical pixels."
			}
		}
	}
	toolbar: #Component & {
		name:    "toolbar"
		tag:     "toolbar"
		painter: "tasteful.ToolbarPainter"
		package: "github.com/gogpu/ui/core/toolbar"
		props: {
			items: #Prop & {
				type:        "any"
				optional:    true
				description: "Toolbar items: buttons, separators, spacers."
			}
			height: #Prop & {
				type:        "number"
				optional:    true
				description: "Bar height in logical pixels."
			}
		}
	}
	tooltip: #Component & {
		name:    "tooltip"
		tag:     "popover"
		painter: "tasteful.PopoverPainter"
		package: "github.com/gogpu/ui/core/popover"
		props: {
			text: #Prop & {
				type:        "string"
				optional:    true
				description: "Tooltip text."
			}
			placement: #Prop & {
				type:        "enum"
				optional:    true
				values:      ["Top", "Right", "Bottom", "Left"]
				description: "Preferred side of the trigger."
			}
		}
	}
	treeview: #Component & {
		name:    "treeview"
		tag:     "treeview"
		painter: "tasteful.TreeViewPainter"
		package: "github.com/gogpu/ui/core/treeview"
		props: {
			root: #Prop & {
				type:        "any"
				optional:    true
				description: "Root node of the tree."
			}
			showLines: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Draws connector lines between nodes."
			}
		}
	}
}
