# List Row

A clickable two-line row with a title, muted subtitle, leading and trailing slots, and a quiet hover fill.

**Painter:** `component.ListRow (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `disabled` | `boolean` | yes | Disables interaction and focus. |
| `key` | `string` | yes | Stable key for the row's motion entry. |
| `label` | `string` | yes | Accessibility label; defaults to the title. |
| `leading` | `any` | yes | Widget drawn at the start of the row. |
| `motion` | `any` | yes | Shared motion state that lets the hover fill survive full widget-tree rebuilds. |
| `onClick` | `any` | yes | Activation callback fired on click or Enter/Space. |
| `radius` | `number` | yes | Corner radius; defaults to the theme's S step. |
| `role` | `any` | yes | Accessibility role; defaults to button. |
| `selected` | `boolean` | yes | Draws the selected-row fill. |
| `subtitle` | `string` | yes | Optional muted secondary line. |
| `title` | `string` | no | Primary line text, rendered at the body size. |
| `trailing` | `any` | yes | Widget drawn at the end of the row. |

## Usage

Use it for sidebar navigation and selectable list items. It is keyboard-accessible: focus with Tab, activate with click, Enter or Space, and it reports itself to assistive tech as a button. Truncates long titles and subtitles with an ellipsis.

