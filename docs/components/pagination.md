# Pagination

Page navigation with a compact range and ellipses for large counts.

**Painter:** `component.Pagination (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `count` | `number` | yes | Total number of pages. |
| `disabled` | `boolean` | yes | Disables interaction and dims the control. |
| `page` | `number` | yes | Current page, one-based. |

## Usage

Pages are one-based. Arrow keys move with focus; `onChange` reports the new page.

