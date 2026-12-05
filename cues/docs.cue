package tasteful

// Docs holds the prose rendered into docs/components and the agent skill.
Docs: {
	alert: #DocBlock & {
		title:   "Alert"
		summary: "Inline status message for info, success, warning, and danger tones."
		sections: [
			{heading: "Usage", body: "Place an alert next to the content it describes. Give it a short bold title and one sentence of detail."},
		]
	}
	avatar: #DocBlock & {
		title:   "Avatar"
		summary: "Circular identity chip showing the initials of a name."
		sections: [
			{heading: "Usage", body: "Pass the display name; the widget keeps the first rune of up to two words. Set `size` to match surrounding rows."},
		]
	}
	badge: #DocBlock & {
		title:   "Badge"
		summary: "A count or status indicator. Uses the danger red."
		sections: [
			{heading: "Modes", body: "Count mode draws a pill with a number; dot mode draws a small circle."},
		]
	}
	breadcrumbs: #DocBlock & {
		title:   "Breadcrumbs"
		summary: "Trail of links showing the current location."
		sections: [
			{heading: "Usage", body: "Mark the last item as current. Items without a click handler render as secondary text."},
		]
	}
	button: #DocBlock & {
		title:   "Button"
		summary: "A clickable action control. Filled, Outlined, TextOnly, and Tonal variants map to the Tasteful accent palette."
		sections: [
			{heading: "Variants", body: "Filled uses the accent violet with accent-text. Outlined draws a border with accent text. TextOnly shows accent text with no fill. Tonal uses the row-selected tint."},
			{heading: "Sizes", body: "Small (32px), Medium (40px, default), and Large (48px)."},
		]
	}
	card: #DocBlock & {
		title:   "Card"
		summary: "A bordered or tonal container that groups related content and actions."
		sections: [
			{heading: "Usage", body: "Compose a card from a title, body widgets, and an action row. Set `border` to false for a tonal card on a contrasting surface."},
		]
	}
	checkbox: #DocBlock & {
		title:   "Checkbox"
		summary: "A boolean toggle with an optional label. Uses the accent violet when checked."
		sections: [
			{heading: "States", body: "Checked, unchecked, and indeterminate (dash)."},
		]
	}
	chip: #DocBlock & {
		title:   "Chip"
		summary: "A compact label for filters and selections."
		sections: [
			{heading: "Usage", body: "Selectable chips toggle on click and draw the selected state with the accent tint."},
		]
	}
	collapsible: #DocBlock & {
		title:   "Collapsible"
		summary: "A titled section that expands to reveal its content."
		sections: [
			{heading: "Usage", body: "Use the chevron header for secondary content that would otherwise crowd the page."},
		]
	}
	datatable: #DocBlock & {
		title:   "Data Table"
		summary: "A column-aligned table with sortable headers and row selection."
		sections: [
			{heading: "Usage", body: "Supply columns and a cell lookup. Right-align numeric columns for a tabular figure rhythm."},
		]
	}
	dialog: #DocBlock & {
		title:   "Dialog"
		summary: "A modal surface for focused tasks and confirmations."
		sections: [
			{heading: "Usage", body: "Give the dialog a title, a single purpose, and actions ordered from least to most destructive."},
		]
	}
	divider: #DocBlock & {
		title:   "Divider"
		summary: "A hairline rule that separates groups of content."
		sections: [
			{heading: "Usage", body: "Horizontal rules fill the available width; vertical rules fill the available height."},
		]
	}
	docking: #DocBlock & {
		title:   "Docking"
		summary: "A layout host with centre, side, top, and bottom zones."
		sections: [
			{heading: "Usage", body: "Give the host a centre widget and add panels to the zones you need."},
		]
	}
	dropdown: #DocBlock & {
		title:   "Dropdown"
		summary: "A select control that opens a list of options."
		sections: [
			{heading: "Usage", body: "Pass the item labels and listen for the selected index."},
		]
	}
	eyebrow: #DocBlock & {
		title:   "Eyebrow"
		summary: "A small uppercase label with letter tracking, used above a section."
		sections: [
			{heading: "Usage", body: "Keep eyebrow labels to one or two words and pair them with a heading."},
		]
	}
	field: #DocBlock & {
		title:   "Field"
		summary: "A labelled form row that wraps any control with hint and error text."
		sections: [
			{heading: "Usage", body: "Wrap an input, set a hint for guidance, and set an error to surface validation. The error replaces the hint."},
		]
	}
	gridview: #DocBlock & {
		title:   "Grid View"
		summary: "A scrollable grid of cells built from an index."
		sections: [
			{heading: "Usage", body: "Fix the column count, or leave it at zero to derive it from the available width."},
		]
	}
	icon: #DocBlock & {
		title:   "Icon"
		summary: "A vector icon rendered from a named icon set."
		sections: [
			{heading: "Usage", body: "The built-in set covers common UI glyphs; `IconFrom` accepts any set that implements `component.IconSet`, such as the bundled Phosphor set."},
		]
	}
	linechart: #DocBlock & {
		title:   "Line Chart"
		summary: "A multi-series line chart with an optional grid and value labels."
		sections: [
			{heading: "Usage", body: "Set the value range explicitly so a flat series does not amplify noise across the full height."},
		]
	}
	link: #DocBlock & {
		title:   "Link"
		summary: "Text that activates a callback, styled with the accent colour."
		sections: [
			{heading: "Usage", body: "The link is focusable and activates on click, Enter, and Space. Pass a nil handler for non-interactive text."},
		]
	}
	listview: #DocBlock & {
		title:   "List View"
		summary: "A virtualized vertical list built from an item count."
		sections: [
			{heading: "Usage", body: "Fix the row height so scrolling can position rows without measuring every item."},
		]
	}
	menubar: #DocBlock & {
		title:   "Menu Bar"
		summary: "A horizontal bar of top-level menus with nested items."
		sections: [
			{heading: "Usage", body: "Group actions by noun (File, Edit, View) and keep the most frequent action first."},
		]
	}
	pagination: #DocBlock & {
		title:   "Pagination"
		summary: "Page navigation with a compact range and ellipses for large counts."
		sections: [
			{heading: "Usage", body: "Pages are one-based. Arrow keys move with focus; `onChange` reports the new page."},
		]
	}
	popover: #DocBlock & {
		title:   "Popover"
		summary: "A floating surface anchored to a trigger widget."
		sections: [
			{heading: "Usage", body: "Use a popover for short, contextual content. Move long forms into a dialog."},
		]
	}
	progress: #DocBlock & {
		title:   "Progress"
		summary: "A circular progress indicator. Uses the accent violet for the arc."
		sections: [
			{heading: "Modes", body: "Determinate shows a value arc; indeterminate shows a rotating spinner."},
		]
	}
	progressbar: #DocBlock & {
		title:   "Progress Bar"
		summary: "A linear progress indicator for determinate work."
		sections: [
			{heading: "Usage", body: "Set the value in the 0 to 1 range; the bar fills the available width."},
		]
	}
	radio: #DocBlock & {
		title:   "Radio Group"
		summary: "A set of mutually exclusive options."
		sections: [
			{heading: "Usage", body: "Keep the group to a handful of choices and prefer horizontal direction for short labels."},
		]
	}
	scrollview: #DocBlock & {
		title:   "Scroll View"
		summary: "A clipped viewport over scrollable content."
		sections: [
			{heading: "Usage", body: "Place the content once; the view draws scrollbars only when the content overflows."},
		]
	}
	segmented: #DocBlock & {
		title:   "Segmented"
		summary: "A single-select control that switches between a few views."
		sections: [
			{heading: "Usage", body: "Use arrows to move the selection when focused. Keep segment labels to a single word."},
		]
	}
	skeleton: #DocBlock & {
		title:   "Skeleton"
		summary: "A placeholder that holds the shape of content while it loads."
		sections: [
			{heading: "Usage", body: "Match the skeleton to the final layout so the page does not shift when content arrives."},
		]
	}
	slider: #DocBlock & {
		title:   "Slider"
		summary: "A continuous value control with an optional snap step."
		sections: [
			{heading: "Usage", body: "Leave `step` at zero for continuous dragging, or set an increment for discrete values."},
		]
	}
	spinner: #DocBlock & {
		title:   "Spinner"
		summary: "An indeterminate loading indicator drawn as a ring of fading dots."
		sections: [
			{heading: "Usage", body: "Pair the spinner with a label for assistive technology, and prefer a progress bar when the work is measurable."},
		]
	}
	splitview: #DocBlock & {
		title:   "Split View"
		summary: "Two panes separated by a draggable divider."
		sections: [
			{heading: "Usage", body: "Set the initial ratio and let the user adjust it; both panes keep their own layout."},
		]
	}
	statusdot: #DocBlock & {
		title:   "Status Dot"
		summary: "A small coloured dot that reports sync or health state."
		sections: [
			{heading: "Usage", body: "Add a label so the state is readable without relying on colour. Busy dots pulse by default."},
		]
	}
	steps: #DocBlock & {
		title:   "Steps"
		summary: "A horizontal progress trail through ordered steps."
		sections: [
			{heading: "Usage", body: "Completed steps show a check, the current step is emphasised, and upcoming steps stay muted."},
		]
	}
	stripe: #DocBlock & {
		title:   "Stripe"
		summary: "A vertical rail of icon buttons for primary navigation."
		sections: [
			{heading: "Usage", body: "Give each button a stable identifier and set `activeID` to mark the current section."},
		]
	}
	switch: #DocBlock & {
		title:   "Switch"
		summary: "A sliding on/off control that animates between states."
		sections: [
			{heading: "Usage", body: "Use a switch for settings that apply immediately. Use a checkbox when the change is submitted with a form."},
		]
	}
	tabview: #DocBlock & {
		title:   "Tab View"
		summary: "A tab bar with one visible content panel at a time."
		sections: [
			{heading: "Usage", body: "Order tabs by expected use and keep labels short."},
		]
	}
	tag: #DocBlock & {
		title:   "Tag"
		summary: "A small pill that labels content with a tone."
		sections: [
			{heading: "Usage", body: "Use tags for categorical metadata; use chips for filters the user can toggle."},
		]
	}
	textfield: #DocBlock & {
		title:   "Text Field"
		summary: "A single-line text input with a focus halo and placeholder."
		sections: [
			{heading: "Usage", body: "Label the field with `component.Field` and surface validation through its error text."},
		]
	}
	titlebar: #DocBlock & {
		title:   "Title Bar"
		summary: "A window title bar with optional leading and centre widgets."
		sections: [
			{heading: "Usage", body: "Use the chrome surface and window-control glyphs to match the rest of the shell."},
		]
	}
	toolbar: #DocBlock & {
		title:   "Toolbar"
		summary: "A compact horizontal bar of icon buttons and separators."
		sections: [
			{heading: "Usage", body: "Group related actions and separate groups with a separator item."},
		]
	}
	tooltip: #DocBlock & {
		title:   "Tooltip"
		summary: "A short label that appears when a trigger is hovered."
		sections: [
			{heading: "Usage", body: "Reserve tooltips for clarification; keep the text to a few words."},
		]
	}
	treeview: #DocBlock & {
		title:   "Tree View"
		summary: "A hierarchical list of expandable nodes."
		sections: [
			{heading: "Usage", body: "Build a root node with children and let the widget manage expansion state."},
		]
	}
}
