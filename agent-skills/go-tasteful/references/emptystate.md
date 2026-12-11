# Empty State

A centred placeholder for a page or panel with nothing to show yet.

**Painter:** `component.EmptyState (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `hint` | `string` | yes | Secondary hint text that wraps below the title. |
| `padding` | `number` | yes | Inner padding in logical pixels (default 24). |
| `title` | `string` | no | Bold heading shown in the centred column. |

## Usage

Give it a bold title, one line of hint, and an action that creates the content. Use it to replace a blank page.

