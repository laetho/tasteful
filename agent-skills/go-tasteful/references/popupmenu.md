# Popup Menu

A context menu reusing the project-actions pattern: actions with icons/checks and shortcuts, section headers, separators, and mouse, keyboard and assistive support.

**Painter:** `component.PopupMenu (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `gap` | `number` | yes | Distance between the anchor and the menu (default 2). |
| `highlight` | `number` | yes | Row highlighted when drawn, for static/offscreen renders. |
| `items` | `any` | no | Menu rows: action items (label, icon/check, shortcut, disabled), section headers, separators and select callbacks. |
| `label` | `string` | yes | Accessibility label for the menu (default Menu). |
| `maxHeight` | `number` | yes | Height cap; taller content scrolls (default derives from maxVisible). |
| `maxVisible` | `number` | yes | Rows visible before scrolling (default 10). |
| `onClose` | `any` | yes | Callback invoked when the menu closes for any reason. |
| `placement` | `enum` (Below, Above, Left, Right) | yes | Side of the anchor the menu opens on (default Below). |
| `rowHeight` | `number` | yes | Action row height in logical pixels (default 36). |
| `width` | `number` | yes | Menu width in logical pixels (default 220). |

## Usage

Open it anchored to a widget with `OpenAt`; it appears as an overlay below the anchor (flipping or clamping to stay in the window) and closes on select, Escape or an outside click. Hover only highlights enabled actions and clears on MouseLeave; disabled items and headers are never highlighted. Arrow keys (with wrap), Home/End, Enter/Space and Escape drive the keyboard; wheel scrolls an overflowing menu. Because the menu lives on the overlay stack, its open and highlight state survives widget-tree rebuilds.

## Items

Build `items` with `ActionItem` (or `IconItem`/`CheckItem`), `HeaderItem` and `SeparatorItem`. Set `.Shortcut` and `.Disabled` on the returned values. Menu roles are `menu` and `menuitem`/`menuitemcheckbox`.

