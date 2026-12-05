# Scroll View

A clipped viewport over scrollable content.

**Painter:** `tasteful.ScrollViewPainter`

**Package:** `github.com/gogpu/ui/core/scrollview`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `content` | `any` | yes | Scrollable content widget. |
| `orientation` | `enum` (Vertical, Horizontal) | yes | Scroll axis. |

## Usage

Place the content once; the view draws scrollbars only when the content overflows.

