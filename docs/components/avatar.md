# Avatar

Circular identity chip showing the initials of a name.

**Painter:** `component.Avatar (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `initials` | `string` | yes | Text used to derive the initials; up to two runs. |
| `size` | `number` | yes | Diameter in logical pixels (default 32). |

## Usage

Pass the display name; the widget keeps the first rune of up to two words. Set `size` to match surrounding rows.

