# Button

A clickable action control. Filled, Outlined, TextOnly, and Tonal variants map to the Tasteful accent palette.

**Painter:** `tasteful.ButtonPainter`

**Package:** `github.com/gogpu/ui/core/button`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `contentAlign` | `enum` (left, center, right) | yes | Label alignment within the button. Default center; left when a leading icon is set. |
| `disabled` | `boolean` | yes | Disables interaction and dims the button. |
| `leadingIcon` | `any` | yes | Optional vector icon drawn in the button's leading gutter before the label (left-aligns the label). |
| `size` | `enum` (Small, Medium, Large) | yes | Button size (height). |
| `text` | `string` | yes | Button label text. |
| `variant` | `enum` (Filled, Outlined, TextOnly, Tonal) | yes | Visual emphasis variant. |

## Variants

Filled uses the accent violet with accent-text. Outlined draws a border with accent text. TextOnly shows accent text with no fill. Tonal uses the row-selected tint.

## Sizes

Small (32px), Medium (40px, default), and Large (48px).

