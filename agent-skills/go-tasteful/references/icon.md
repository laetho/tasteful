# Icon

A vector icon rendered from a named icon set.

**Painter:** `component.Icon (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `color` | `any` | yes | Stroke/fill colour; defaults to the theme text colour. |
| `name` | `string` | yes | Icon name resolved from the icon set. |
| `size` | `number` | yes | Square size in logical pixels. |

## Usage

The built-in set covers common UI glyphs; `IconFrom` accepts any set that implements `component.IconSet`, such as the bundled Phosphor set.

