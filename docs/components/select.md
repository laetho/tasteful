# Select

A single-choice picker with a form-control trigger and a popup menu of options.

**Painter:** `component.Select (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `disabled` | `boolean` | yes | Disables interaction, focus and dims the control. |
| `groups` | `any` | yes | Labelled groups of options; each label becomes a section header in the open menu. |
| `items` | `any` | yes | Flat options: value, label, optional secondary text, and disabled. |
| `label` | `string` | yes | Accessibility label for the combobox (defaults to the placeholder). |
| `maxVisible` | `number` | yes | Option rows shown before the menu scrolls (default 10). |
| `menuWidth` | `number` | yes | Open menu width in logical pixels (default 220). |
| `onChange` | `any` | yes | Callback invoked with the new value on selection. |
| `placeholder` | `string` | yes | Text shown while nothing is selected. |
| `selected` | `string` | yes | Value of the selected option (app-owned; empty shows the placeholder). |
| `width` | `number` | yes | Trigger width in logical pixels; by default the trigger fills the available width like TextField (keep this to pin a fixed width). |

## Usage

Replace Dropdown for select controls: Select builds its menu on Tasteful's PopupMenu, so hover only highlights enabled options, disabled options are never highlighted, and the open menu survives widget-tree rebuilds (it lives on the overlay stack) — the core dropdown's menu discards MouseLeave. Selection is app-owned: pass the value through `Selected` and read changes from `OnChange`; the trigger shows the selected label or the `Placeholder`.

## Keyboard

On the focused trigger, Enter, Space, ArrowDown and ArrowUp all open the menu, which highlights the selected option and scrolls it into view. Value changes only by choosing an option in the open menu — Up/Down are reserved for opening, following the WAI-ARIA select-only combobox pattern. Inside the open menu arrow keys navigate, Enter/Space select, Escape closes and returns focus to the trigger. There is no type-ahead: PopupMenu does not support it.

## Options

Pass a flat list with `Items`, or labelled groups with `Groups`; each group label becomes a section header. Values and labels are plain strings, and an option may carry secondary text (right-aligned in the menu) or be disabled. The trigger has no animation, so reduced motion is honoured.

