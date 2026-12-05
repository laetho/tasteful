# Card

A bordered or tonal container that groups related content and actions.

**Painter:** `component.Card (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `actions` | `any` | yes | Action widgets pinned to the bottom right. |
| `body` | `any` | yes | Card content widgets. |
| `padding` | `number` | yes | Inner padding in logical pixels (default 16). |
| `title` | `string` | yes | Optional card heading. |

## Usage

Compose a card from a title, body widgets, and an action row. Set `border` to false for a tonal card on a contrasting surface.

