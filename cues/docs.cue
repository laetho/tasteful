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
			{heading: "Usage", body: "Compose a card from a title, body widgets, and an action row. Set `border` to false for a tonal card on a contrasting surface. To make a card clickable, wrap it in a `Pressable` with `PressableOverlay` so the interaction fill draws over the opaque surface."},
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
	chipgroup: #DocBlock & {
		title:   "Chip Group"
		summary: "A single-choice set of chips that wraps onto further lines."
		sections: [
			{heading: "Usage", body: "Use it for filters and for section lists too long for a segmented control. The selected chip stays selected when clicked again."},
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
	emptystate: #DocBlock & {
		title:   "Empty State"
		summary: "A centred placeholder for a page or panel with nothing to show yet."
		sections: [
			{heading: "Usage", body: "Give it a bold title, one line of hint, and an action that creates the content. Use it to replace a blank page."},
		]
	}
	errorrow: #DocBlock & {
		title:   "Error Row"
		summary: "A danger-toned message with an optional retry link, for a failed section."
		sections: [
			{heading: "Usage", body: "Place it inline where a section failed to load. Keep the message to one sentence and offer a single retry affordance."},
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
			{heading: "Usage", body: "Wrap an input, set a hint for guidance, and set an error to surface validation. The error replaces the hint. Use `labelQuiet` for an auxiliary label that should recede next to its neighbours."},
		]
	}
	flow: #DocBlock & {
		title:   "Flow"
		summary: "Lays items out left to right and wraps them onto new lines."
		sections: [
			{heading: "Usage", body: "Wrap chip rows, filter bars and toolbars in a flow so they stay reachable in narrow windows instead of being clipped."},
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
	listrow: #DocBlock & {
		title:   "List Row"
		summary: "A clickable two-line row with a title, muted subtitle, leading and trailing slots, and a quiet hover fill."
		sections: [
			{heading: "Usage", body: "Use it for sidebar navigation and selectable list items. It is keyboard-accessible: focus with Tab, activate with click, Enter or Space, and it reports itself to assistive tech as a button. Truncates long titles and subtitles with an ellipsis."},
		]
	}
	loadingrow: #DocBlock & {
		title:   "Loading Row"
		summary: "A spinner beside a label, for a row still fetching its data."
		sections: [
			{heading: "Usage", body: "Use it for a section that loads asynchronously, and swap in the content or an error row when the request settles."},
		]
	}
	menubar: #DocBlock & {
		title:   "Menu Bar"
		summary: "A horizontal bar of top-level menus with nested items."
		sections: [
			{heading: "Usage", body: "Group actions by noun (File, Edit, View) and keep the most frequent action first."},
		]
	}
	pageheader: #DocBlock & {
		title:   "Page Header"
		summary: "A bold page-title, wrapped subtitle, right-aligned actions, and an optional below slot on one baseline."
		sections: [
			{heading: "Usage", body: "Place it at the top of a page. Actions wrap below the title at narrow widths instead of crowding it; the below slot holds tabs or a chip group. Header actions: small buttons — use a compact (small) button so it reads as a secondary row against the larger page title."},
		]
	}
	pagination: #DocBlock & {
		title:   "Pagination"
		summary: "Page navigation with a compact range and ellipses for large counts."
		sections: [
			{heading: "Usage", body: "Pages are one-based. Arrow keys move with focus; `onChange` reports the new page."},
		]
	}
	panelheader: #DocBlock & {
		title:   "Panel Header"
		summary: "A compact header for side panels and inspectors, with a title, actions, and a close button."
		sections: [
			{heading: "Usage", body: "Use it to label a side panel. Match the page-header baseline but keep the title at the panel-title size."},
		]
	}
	panelsplit: #DocBlock & {
		title:   "Panel Split"
		summary: "A sidebar or inspector beside content, kept at a fixed pixel size."
		sections: [
			{heading: "Usage", body: "Hold the size in a signal outside the widget tree so it survives rebuilds; a divider drag writes the new size back. Both minimum sizes hold at every window size, and the first pane's minimum wins when both cannot fit."},
		]
	}
	paragraph: #DocBlock & {
		title:   "Paragraph"
		summary: "Wrapped inline text that grows in height instead of clipping at narrow widths."
		sections: [
			{heading: "Usage", body: "Use for body and description copy that must wrap. `size` sets the font (default BodySize), `secondary` uses the muted colour, `bold` adds weight, and `color` overrides the theme default. Unlike a plain text widget, it actually wraps and draws every line."},
		]
	}
	popover: #DocBlock & {
		title:   "Popover"
		summary: "A floating surface anchored to a trigger widget."
		sections: [
			{heading: "Usage", body: "Use a popover for short, contextual content. Move long forms into a dialog."},
		]
	}
	popupmenu: #DocBlock & {
		title:   "Popup Menu"
		summary: "A context menu reusing the project-actions pattern: actions with icons/checks and shortcuts, section headers, separators, and mouse, keyboard and assistive support."
		sections: [
			{heading: "Usage", body: "Open it anchored to a widget with `OpenAt`; it appears as an overlay below the anchor (flipping or clamping to stay in the window) and closes on select, Escape or an outside click. Hover only highlights enabled actions and clears on MouseLeave; disabled items and headers are never highlighted. Arrow keys (with wrap), Home/End, Enter/Space and Escape drive the keyboard; wheel scrolls an overflowing menu. Because the menu lives on the overlay stack, its open and highlight state survives widget-tree rebuilds."},
			{heading: "Items", body: "Build `items` with `ActionItem` (or `IconItem`/`CheckItem`), `HeaderItem` and `SeparatorItem`. Set `.Shortcut` and `.Disabled` on the returned values. Menu roles are `menu` and `menuitem`/`menuitemcheckbox`."},
		]
	}
	pressable: #DocBlock & {
		title:   "Pressable"
		summary: "A focusable, clickable container that adds button behaviour to any child widget."
		sections: [
			{heading: "Usage", body: "Wrap a non-text surface such as a Card with `PressableOverlay` so the hover/press fill draws over the opaque child. It is keyboard-accessible: focus with Tab, activate with click, Enter or Space, and it reports itself to assistive tech as a button by default."},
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
	scrollarea: #DocBlock & {
		title:   "Scroll Area"
		summary: "A scroll region for sidebars, pages, panels and transcripts, scrolling vertically or horizontally."
		sections: [
			{heading: "Usage", body: "It reserves a gutter so the scrollbar never covers row actions, clamps a stale offset when content shrinks, and can follow the end of growing content. Bind the offset to a signal kept outside the widget tree so it survives rebuilds. Add horizontal to scroll along X: the offset signal holds the horizontal offset, the gutter moves to the bottom, and Left/Right/Home/End scroll when focused."},
		]
	}
	scrollview: #DocBlock & {
		title:   "Scroll View"
		summary: "A clipped viewport over scrollable content."
		sections: [
			{heading: "Usage", body: "Place the content once; the view draws scrollbars only when the content overflows."},
		]
	}
	sectionlist: #DocBlock & {
		title:   "Section List"
		summary: "A vertical single-choice list with group headings, for settings-style screens with many sections."
		sections: [
			{heading: "Usage", body: "Use it in place of a chip group that has grown past about seven items. It is a radio group to assistive tech, and arrow, Home and End keys move the selection when focused."},
		]
	}
	segmented: #DocBlock & {
		title:   "Segmented"
		summary: "A single-select control that switches between a few views."
		sections: [
			{heading: "Usage", body: "Use arrows to move the selection when focused. Keep segment labels to a single word."},
			{heading: "Nested levels", body: "For a two-level choice such as a grouped settings sub-navigation, stack a primary Segmented with a second Segmented beneath it. `SegmentedSize(SegmentedSizeSmall)` and `SegmentedQuiet(true)` make the lower level read as a subordinate second level while keeping the accent pill on the active choice."},
			{heading: "Motion", body: "Pass `SegmentedMotion(state, key)` with an app-owned `MotionState` so the pill slide survives widget-tree rebuilds: a rebuilt control resumes the slide instead of starting settled at the new selection. Use a stable key (e.g. `settings:group`); `reducedMotion` still snaps."},
		]
	}
	select: #DocBlock & {
		title:   "Select"
		summary: "A single-choice picker with a form-control trigger and a popup menu of options."
		sections: [
			{heading: "Usage", body: "Replace Dropdown for select controls: Select builds its menu on Tasteful's PopupMenu, so hover only highlights enabled options, disabled options are never highlighted, and the open menu survives widget-tree rebuilds (it lives on the overlay stack) — the core dropdown's menu discards MouseLeave. Selection is app-owned: pass the value through `Selected` and read changes from `OnChange`; the trigger shows the selected label or the `Placeholder`."},
			{heading: "Keyboard", body: "On the focused trigger, Enter, Space, ArrowDown and ArrowUp all open the menu, which highlights the selected option and scrolls it into view. Value changes only by choosing an option in the open menu — Up/Down are reserved for opening, following the WAI-ARIA select-only combobox pattern. Inside the open menu arrow keys navigate, Enter/Space select, Escape closes and returns focus to the trigger. There is no type-ahead: PopupMenu does not support it."},
			{heading: "Options", body: "Pass a flat list with `Items`, or labelled groups with `Groups`; each group label becomes a section header. Values and labels are plain strings, and an option may carry secondary text (right-aligned in the menu) or be disabled. The trigger has no animation, so reduced motion is honoured."},
		]
	}
	sidenav: #DocBlock & {
		title:   "Side Nav"
		summary: "The app-shell sidebar navigation, stacking nav items and groups with an icon-rail collapse mode."
		sections: [
			{heading: "Usage", body: "Drive the collapsed mode from an external bool so it survives tree rebuilds. Each item reports its label to assistive tech even when collapsed to an icon."},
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
			{heading: "Usage", body: "Add a label so the state is readable without relying on colour. Busy dots pulse by default. Set `onClick` to make the dot a button (focusable, Enter/Space, role becomes button) and `tooltip` to show a hover label."},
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
	surface: #DocBlock & {
		title:   "Surface"
		summary: "A one-background container with a consistent radius and optional heading."
		sections: [
			{heading: "Usage", body: "Prefer it over per-app card and field-group helpers so every section shares one radius. Raised adds a border; Inset uses the surface-variant colour for a recessed well."},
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
