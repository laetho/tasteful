# Link

Text that activates a callback, styled with the accent colour.

**Painter:** `component.Link (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `color` | `any` | yes | Text colour; defaults to the accent. |
| `label` | `string` | yes | Link text. |
| `onClick` | `any` | yes | Activation callback; nil renders a non-interactive link. |

## Usage

The link is focusable and activates on click, Enter, and Space. Pass a nil handler for non-interactive text.

