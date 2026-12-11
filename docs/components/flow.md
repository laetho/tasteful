# Flow

Lays items out left to right and wraps them onto new lines.

**Painter:** `component.Flow (layout)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `gap` | `number` | yes | Horizontal gap between items (default 8). |
| `items` | `any` | yes | Widgets laid out in reading order. |
| `runGap` | `number` | yes | Vertical gap between wrapped lines (default: the gap). |

## Usage

Wrap chip rows, filter bars and toolbars in a flow so they stay reachable in narrow windows instead of being clipped.

