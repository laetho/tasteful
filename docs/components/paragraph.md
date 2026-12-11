# Paragraph

Wrapped inline text that grows in height instead of clipping at narrow widths.

**Painter:** `component.Paragraph (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `bold` | `boolean` | yes | Renders the text in bold. |
| `color` | `any` | yes | Text color; overrides the theme default and secondary. |
| `secondary` | `boolean` | yes | Uses the muted TextSecondary colour. |
| `size` | `number` | yes | Font size in logical pixels (default BodySize, 13). |
| `text` | `string` | no | Body text, wrapped at word boundaries. |

## Usage

Use for body and description copy that must wrap. `size` sets the font (default BodySize), `secondary` uses the muted colour, `bold` adds weight, and `color` overrides the theme default. Unlike a plain text widget, it actually wraps and draws every line.

