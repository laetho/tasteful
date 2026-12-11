# Surface

A one-background container with a consistent radius and optional heading.

**Painter:** `component.Surface (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `gap` | `number` | yes | Vertical spacing between children (default 16). |
| `padding` | `number` | yes | Inner padding in logical pixels (default 16). |
| `title` | `string` | yes | Optional heading shown above the body. |
| `variant` | `enum` (Plain, Raised, Inset) | yes | Visual treatment: plain, bordered, or recessed. |

## Usage

Prefer it over per-app card and field-group helpers so every section shares one radius. Raised adds a border; Inset uses the surface-variant colour for a recessed well.

