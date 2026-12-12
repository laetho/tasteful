# Card

A bordered or tonal container that groups related content and actions.

**Painter:** `component.Card (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `actions` | `any` | yes | Action widgets pinned to the bottom right. |
| `background` | `any` | yes | Overrides the card surface colour. |
| `body` | `any` | yes | Card content widgets. |
| `border` | `boolean` | yes | Shows the one-pixel outline (default true). |
| `gap` | `number` | yes | Spacing between card sections (default 12). |
| `header` | `any` | yes | Custom heading widget, replacing the title. |
| `padding` | `number` | yes | Inner padding in logical pixels (default 16). |
| `shadow` | `number` | yes | Elevation shadow level (default 1; 0 for none). |
| `title` | `string` | yes | Optional card heading. |

## Usage

Compose a card from a title, body widgets, and an action row. Set `border` to false for a tonal card on a contrasting surface. To make a card clickable, wrap it in a `Pressable` with `PressableOverlay` so the interaction fill draws over the opaque surface.

