# Button

A clickable action control. Filled, Outlined, TextOnly, and Tonal variants map to the Tasteful accent palette.

**Painter:** `tasteful.ButtonPainter`

**Package:** `github.com/gogpu/ui/core/button`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `disabled` | `boolean` | yes | Disables interaction and dims the button. |
| `size` | `enum` (Small, Medium, Large) | yes | Button size (height). |
| `text` | `string` | yes | Button label text. |
| `variant` | `enum` (Filled, Outlined, TextOnly, Tonal) | yes | Visual emphasis variant. |

## Variants

Filled uses the accent violet with accent-text. Outlined draws a border with accent text. TextOnly shows accent text with no fill. Tonal uses the row-selected tint.

## Sizes

Small (32px), Medium (40px, default), and Large (48px).

