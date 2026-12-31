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
			header: #Prop & {
				type:        "any"
				optional:    true
				description: "Custom heading widget, replacing the title."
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
			gap: #Prop & {
				type:        "number"
				optional:    true
				description: "Spacing between card sections (default 12)."
			}
			shadow: #Prop & {
				type:        "number"
				optional:    true
				description: "Elevation shadow level (default 1; 0 for none)."
			}
			border: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Shows the one-pixel outline (default true)."
			}
			background: #Prop & {
				type:        "any"
				optional:    true
				description: "Overrides the card surface colour."
			}
		}
	}
	cardheading: #Component & {
		name:    "cardheading"
		tag:     "cardheading"
		painter: "component.CardHeading (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			icon: #Prop & {
				type:        "string"
				optional:    true
				description: "Icon name resolved from the icon set, drawn in a circular accent badge."
			}
			title: #Prop & {
				type:        "string"
				optional:    true
				description: "Bold heading shown beside the badge."
			}
			subtitle: #Prop & {
				type:        "string"
				optional:    true
				description: "Muted secondary line that wraps below the title."
			}
			iconSet: #Prop & {
				type:        "any"
				optional:    true
				description: "Icon set the heading resolves its icon from; defaults to the gogpu/ui built-in set."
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
	chipgroup: #Component & {
		name:    "chipgroup"
		tag:     "chipgroup"
		painter: "component.ChipGroup (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			items: #Prop & {
				type:        "any"
				optional:    true
				description: "Chip labels."
			}
			selected: #Prop & {
				type:        "number"
				optional:    true
				description: "Index of the selected chip."
			}
			disabled: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Disables every chip in the group."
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
		package: "github.com/laetho/tasteful/component"
		props: {
			title: #Prop & {
				type:        "string"
				optional:    true
				description: "Dialog heading."
			}
			content: #Prop & {
				type:        "any"
				optional:    true
				description: "Dialog body widget. Measured so the dialog grows to fit it; scrolls when taller than the window."
			}
			actions: #Prop & {
				type:        "any"
				optional:    true
				description: "Action buttons shown at the bottom, right-aligned."
			}
			dismissible: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Allows closing via backdrop or escape."
			}
			escapeToClose: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Allows closing via Escape (default true)."
			}
			onClose: #Prop & {
				type:        "any"
				optional:    true
				description: "Callback invoked when the dialog closes for any reason."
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
	editor: #Component & {
		name:    "editor"
		tag:     "editor"
		painter: "component.Editor (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			value: #Prop & {
				type:        "string"
				optional:    true
				description: "Initial text (the editor is two-way bound to a signal)."
			}
			placeholder: #Prop & {
				type:        "string"
				optional:    true
				description: "Hint shown while empty and unfocused."
			}
			language: #Prop & {
				type:        "string"
				optional:    true
				description: "Language passed to the syntax highlighter; empty renders plain text."
			}
			minLines: #Prop & {
				type:        "number"
				optional:    true
				description: "Minimum visible line count (default 6)."
			}
			maxLines: #Prop & {
				type:        "number"
				optional:    true
				description: "Visible line cap; content past it scrolls (default 24)."
			}
			padding: #Prop & {
				type:        "any"
				optional:    true
				description: "Content padding (horizontal, vertical) in logical pixels."
			}
			readOnly: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Renders the editor selectable but not editable."
			}
			bare: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Draws the editor without a surface fill, border or focus ring."
			}
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Accessibility label for the editor."
			}
			tabWidth: #Prop & {
				type:        "number"
				optional:    true
				description: "Width in spaces a tab is rendered as (default 4)."
			}
			onSubmit: #Prop & {
				type:        "any"
				optional:    true
				description: "Callback invoked on Enter; when set, Shift+Enter inserts a newline."
			}
			onChange: #Prop & {
				type:        "any"
				optional:    true
				description: "Callback invoked with the buffer text after every edit."
			}
		}
	}
	emptystate: #Component & {
		name:    "emptystate"
		tag:     "emptystate"
		painter: "component.EmptyState (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			title: #Prop & {
				type:        "string"
				optional:    false
				description: "Bold heading shown in the centred column."
			}
			hint: #Prop & {
				type:        "string"
				optional:    true
				description: "Secondary hint text that wraps below the title."
			}
			padding: #Prop & {
				type:        "number"
				optional:    true
				description: "Inner padding in logical pixels (default 24)."
			}
		}
	}
	errorrow: #Component & {
		name:    "errorrow"
		tag:     "errorrow"
		painter: "component.ErrorRow (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			message: #Prop & {
				type:        "string"
				optional:    false
				description: "Error message, rendered in the danger colour and wrapped."
			}
			title: #Prop & {
				type:        "string"
				optional:    true
				description: "Optional bold error heading above the message."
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
			labelQuiet: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Renders the label in the secondary quiet style (regular weight, secondary colour)."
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
			gap: #Prop & {
				type:        "number"
				optional:    true
				description: "Vertical spacing between the label, control and hint/error (default 6)."
			}
		}
	}
	flow: #Component & {
		name:    "flow"
		tag:     "flow"
		painter: "component.Flow (layout)"
		package: "github.com/laetho/tasteful/component"
		props: {
			items: #Prop & {
				type:        "any"
				optional:    true
				description: "Widgets laid out in reading order."
			}
			gap: #Prop & {
				type:        "number"
				optional:    true
				description: "Horizontal gap between items (default 8)."
			}
			runGap: #Prop & {
				type:        "number"
				optional:    true
				description: "Vertical gap between wrapped lines (default: the gap)."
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
	listrow: #Component & {
		name:    "listrow"
		tag:     "listrow"
		painter: "component.ListRow (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			title: #Prop & {
				type:        "string"
				optional:    false
				description: "Primary line text, rendered at the body size."
			}
			subtitle: #Prop & {
				type:        "string"
				optional:    true
				description: "Optional muted secondary line."
			}
			leading: #Prop & {
				type:        "any"
				optional:    true
				description: "Widget drawn at the start of the row."
			}
			trailing: #Prop & {
				type:        "any"
				optional:    true
				description: "Widget drawn at the end of the row."
			}
			selected: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Draws the selected-row fill."
			}
			disabled: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Disables interaction and focus."
			}
			onClick: #Prop & {
				type:        "any"
				optional:    true
				description: "Activation callback fired on click or Enter/Space."
			}
			role: #Prop & {
				type:        "any"
				optional:    true
				description: "Accessibility role; defaults to button."
			}
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Accessibility label; defaults to the title."
			}
			radius: #Prop & {
				type:        "number"
				optional:    true
				description: "Corner radius; defaults to the theme's S step."
			}
			motion: #Prop & {
				type:        "any"
				optional:    true
				description: "Shared motion state that lets the hover fill survive full widget-tree rebuilds."
			}
			key: #Prop & {
				type:        "string"
				optional:    true
				description: "Stable key for the row's motion entry."
			}
		}
	}
	loadingrow: #Component & {
		name:    "loadingrow"
		tag:     "loadingrow"
		painter: "component.LoadingRow (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			label: #Prop & {
				type:        "string"
				optional:    false
				description: "Label shown beside the spinner."
			}
			size: #Prop & {
				type:        "number"
				optional:    true
				description: "Spinner diameter in logical pixels (default 20)."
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
	panelsplit: #Component & {
		name:    "panelsplit"
		tag:     "panelsplit"
		painter: "tasteful.SplitViewPainter"
		package: "github.com/laetho/tasteful/component"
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
			size: #Prop & {
				type:        "any"
				optional:    true
				description: "Signal holding the sized pane's width (or height) in logical pixels."
			}
			sizeSecond: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Sizes the second pane instead of the first."
			}
			minFirst: #Prop & {
				type:        "number"
				optional:    true
				description: "Minimum size of the first pane."
			}
			minSecond: #Prop & {
				type:        "number"
				optional:    true
				description: "Minimum size of the second pane."
			}
			collapsed: #Prop & {
				type:        "any"
				optional:    true
				description: "Signal driving the sized pane to zero width; kept across tree rebuilds."
			}
			motion: #Prop & {
				type:        "any"
				optional:    true
				description: "Shared motion state that lets the collapse/expand animation survive full widget-tree rebuilds."
			}
			key: #Prop & {
				type:        "string"
				optional:    true
				description: "Stable key for the split's motion entry, so the rail and a side panel do not share one."
			}
		}
	}
	pageheader: #Component & {
		name:    "pageheader"
		tag:     "pageheader"
		painter: "component.PageHeader (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			title: #Prop & {
				type:        "string"
				optional:    false
				description: "Page title, rendered bold at the page-title size."
			}
			subtitle: #Prop & {
				type:        "string"
				optional:    true
				description: "Secondary subtitle that wraps to the available width."
			}
			above: #Prop & {
				type:        "any"
				optional:    true
				description: "Widget rendered above the title, for an eyebrow or breadcrumb trail that introduces the page."
			}
			gap: #Prop & {
				type:        "number"
				optional:    true
				description: "Vertical spacing between rows (default 8)."
			}
		}
	}
	panelheader: #Component & {
		name:    "panelheader"
		tag:     "panelheader"
		painter: "component.PanelHeader (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			title: #Prop & {
				type:        "string"
				optional:    false
				description: "Panel title, rendered bold at the panel-title size."
			}
			gap: #Prop & {
				type:        "number"
				optional:    true
				description: "Spacing between title, actions and close button (default 8)."
			}
		}
	}
	paragraph: #Component & {
		name:    "paragraph"
		tag:     "paragraph"
		painter: "component.Paragraph (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			text: #Prop & {
				type:        "string"
				optional:    false
				description: "Body text, wrapped at word boundaries."
			}
			size: #Prop & {
				type:        "number"
				optional:    true
				description: "Font size in logical pixels (default BodySize, 13)."
			}
			color: #Prop & {
				type:        "any"
				optional:    true
				description: "Text color; overrides the theme default and secondary."
			}
			secondary: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Uses the muted TextSecondary colour."
			}
			bold: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Renders the text in bold."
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
				description: "Widget that opens the popover. The overlay anchors to the trigger's on-screen bounds, including scroll offsets."
			}
			content: #Prop & {
				type:        "any"
				optional:    true
				description: "Popover body."
			}
		}
	}
	popupmenu: #Component & {
		name:    "popupmenu"
		tag:     "menu"
		painter: "component.PopupMenu (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			items: #Prop & {
				type:        "any"
				optional:    false
				description: "Menu rows: action items (label, icon/check, shortcut, disabled), section headers, separators and select callbacks."
			}
			width: #Prop & {
				type:        "number"
				optional:    true
				description: "Menu width in logical pixels (default 220)."
			}
			rowHeight: #Prop & {
				type:        "number"
				optional:    true
				description: "Action row height in logical pixels (default 36)."
			}
			maxHeight: #Prop & {
				type:        "number"
				optional:    true
				description: "Height cap; taller content scrolls (default derives from maxVisible)."
			}
			maxVisible: #Prop & {
				type:        "number"
				optional:    true
				description: "Rows visible before scrolling (default 10)."
			}
			placement: #Prop & {
				type:        "enum"
				optional:    true
				values:      ["Below", "Above", "Left", "Right"]
				description: "Side of the anchor the menu opens on (default Below)."
			}
			gap: #Prop & {
				type:        "number"
				optional:    true
				description: "Distance between the anchor and the menu (default 2)."
			}
			onClose: #Prop & {
				type:        "any"
				optional:    true
				description: "Callback invoked when the menu closes for any reason."
			}
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Accessibility label for the menu (default Menu)."
			}
			highlight: #Prop & {
				type:        "number"
				optional:    true
				description: "Row highlighted when drawn, for static/offscreen renders."
			}
		}
	}
	pressable: #Component & {
		name:    "pressable"
		tag:     "pressable"
		painter: "component.Pressable (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			onClick: #Prop & {
				type:        "any"
				optional:    true
				description: "Activation callback fired on click or Enter/Space."
			}
			selected: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Draws the selected-row fill."
			}
			disabled: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Disables interaction and focus."
			}
			role: #Prop & {
				type:        "any"
				optional:    true
				description: "Accessibility role; defaults to button."
			}
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Accessibility label; defaults to the child's label."
			}
			radius: #Prop & {
				type:        "number"
				optional:    true
				description: "Corner radius; defaults to the theme's S step."
			}
			overlay: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Draws the hover/press fill over an opaque child such as a Card."
			}
			motion: #Prop & {
				type:        "any"
				optional:    true
				description: "Shared motion state that lets the hover fill survive full widget-tree rebuilds."
			}
			key: #Prop & {
				type:        "string"
				optional:    true
				description: "Stable key for the container's motion entry."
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
	scrollarea: #Component & {
		name:    "scrollarea"
		tag:     "scrollarea"
		painter: "tasteful.ScrollViewPainter"
		package: "github.com/laetho/tasteful/component"
		props: {
			content: #Prop & {
				type:        "any"
				optional:    true
				description: "Scrollable content widget."
			}
			offset: #Prop & {
				type:        "any"
				optional:    true
				description: "Signal holding the vertical offset, kept across tree rebuilds."
			}
			stickToEnd: #Prop & {
				type:        "any"
				optional:    true
				description: "Predicate; while true the view follows the end of the content."
			}
			gutter: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Reserves the scrollbar gutter (default true)."
			}
			scrollStep: #Prop & {
				type:        "number"
				optional:    true
				description: "Pixels scrolled per arrow key (default 40)."
			}
			horizontal: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Scrolls along X: offset signal holds the horizontal offset, gutter at the bottom, Left/Right/Home/End keys."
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
	sectionlist: #Component & {
		name:    "sectionlist"
		tag:     "sectionlist"
		painter: "component.SectionList (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			items: #Prop & {
				type:        "any"
				optional:    true
				description: "Rows: label and optional group heading."
			}
			selected: #Prop & {
				type:        "number"
				optional:    true
				description: "Index of the selected row."
			}
			disabled: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Disables interaction and dims the list."
			}
			motion: #Prop & {
				type:        "any"
				optional:    true
				description: "Shared motion state that lets the selection fade survive full widget-tree rebuilds."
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
			size: #Prop & {
				type:        "any"
				optional:    true
				description: "Control density: SegmentedSizeDefault or SegmentedSizeSmall for a second-level sub-navigation."
			}
			quiet: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Draws a quieter track and muted unselected labels for a subordinate second level."
			}
			motion: #Prop & {
				type:        "any"
				optional:    true
				description: "Shared motion state (plus a stable key) that lets the pill slide survive full widget-tree rebuilds."
			}
		}
	}
	select: #Component & {
		name:    "select"
		tag:     "select"
		painter: "component.Select (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			items: #Prop & {
				type:        "any"
				optional:    true
				description: "Flat options: value, label, optional secondary text, and disabled."
			}
			groups: #Prop & {
				type:        "any"
				optional:    true
				description: "Labelled groups of options; each label becomes a section header in the open menu."
			}
			selected: #Prop & {
				type:        "string"
				optional:    true
				description: "Value of the selected option (app-owned; empty shows the placeholder)."
			}
			onChange: #Prop & {
				type:        "any"
				optional:    true
				description: "Callback invoked with the new value on selection."
			}
			placeholder: #Prop & {
				type:        "string"
				optional:    true
				description: "Text shown while nothing is selected."
			}
			disabled: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Disables interaction, focus and dims the control."
			}
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Accessibility label for the combobox (defaults to the placeholder)."
			}
			width: #Prop & {
				type:        "number"
				optional:    true
				description: "Trigger width in logical pixels; by default the trigger fills the available width like TextField (keep this to pin a fixed width)."
			}
			menuWidth: #Prop & {
				type:        "number"
				optional:    true
				description: "Open menu width in logical pixels (default 220)."
			}
			maxVisible: #Prop & {
				type:        "number"
				optional:    true
				description: "Option rows shown before the menu scrolls (default 10)."
			}
		}
	}
	sidenav: #Component & {
		name:    "sidenav"
		tag:     "sidenav"
		painter: "component.SideNav (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			items: #Prop & {
				type:        "any"
				optional:    true
				description: "Nav items and groups shown in the navigation."
			}
			collapsed: #Prop & {
				type:        "boolean"
				optional:    true
				description: "Drives the icon-only rail mode; label stays accessible."
			}
			gap: #Prop & {
				type:        "number"
				optional:    true
				description: "Vertical spacing between items/groups (default 4)."
			}
			motion: #Prop & {
				type:        "any"
				optional:    true
				description: "Shared motion state that lets each item's selection fade survive full widget-tree rebuilds."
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
			onClick: #Prop & {
				type:        "any"
				optional:    true
				description: "Makes the dot a button: focusable, Enter/Space activatable, role becomes button."
			}
			tooltip: #Prop & {
				type:        "string"
				optional:    true
				description: "Hover label shown above the dot."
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
	surface: #Component & {
		name:    "surface"
		tag:     "surface"
		painter: "component.Surface (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			title: #Prop & {
				type:        "string"
				optional:    true
				description: "Optional heading shown above the body."
			}
			variant: #Prop & {
				type:        "enum"
				optional:    true
				values:      ["Plain", "Raised", "Inset"]
				description: "Visual treatment: plain, bordered, or recessed."
			}
			padding: #Prop & {
				type:        "number"
				optional:    true
				description: "Inner padding in logical pixels (default 16)."
			}
			gap: #Prop & {
				type:        "number"
				optional:    true
				description: "Vertical spacing between children (default 16)."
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
	textarea: #Component & {
		name:    "textarea"
		tag:     "textarea"
		painter: "component.TextArea (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			value: #Prop & {
				type:        "string"
				optional:    true
				description: "Initial text (the field is two-way bound to a signal)."
			}
			placeholder: #Prop & {
				type:        "string"
				optional:    true
				description: "Hint shown while empty and unfocused."
			}
			maxRunes: #Prop & {
				type:        "number"
				optional:    true
				description: "Maximum rune count; 0 = unlimited."
			}
			maxLines: #Prop & {
				type:        "number"
				optional:    true
				description: "Visible line cap (default 12); content past it is clipped."
			}
			minLines: #Prop & {
				type:        "number"
				optional:    true
				description: "Minimum visible line count (default 4), so the field reads as multi-line."
			}
			onSubmit: #Prop & {
				type:        "any"
				optional:    true
				description: "Callback invoked on Enter; when set, Shift+Enter inserts a newline."
			}
			label: #Prop & {
				type:        "string"
				optional:    true
				description: "Accessibility label."
			}
		}
	}
	completion: #Component & {
		name:    "completion"
		tag:     "completion"
		painter: "component.TextAreaCompletion (composition)"
		package: "github.com/laetho/tasteful/component"
		props: {
			trigger: #Prop & {
				type:        "string"
				optional:    true
				description: "The character that opens the popup (default '@')."
			}
			width: #Prop & {
				type:        "number"
				optional:    true
				description: "Popup width in logical pixels (default 260)."
			}
			rowHeight: #Prop & {
				type:        "number"
				optional:    true
				description: "Candidate row height in logical pixels (default 40)."
			}
			maxVisible: #Prop & {
				type:        "number"
				optional:    true
				description: "Candidate rows shown before the popup scrolls (default 7)."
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
				description: "Preferred side of the trigger, measured from its on-screen bounds after the hover delay."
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
