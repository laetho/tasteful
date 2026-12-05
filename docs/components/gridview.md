# Grid View

A scrollable grid of cells built from an index.

**Painter:** `tasteful.GridViewPainter`

**Package:** `github.com/gogpu/ui/core/gridview`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `columns` | `number` | yes | Fixed column count; zero derives it from the width. |
| `itemCount` | `number` | yes | Number of cells. |
| `itemSize` | `any` | yes | Cell width and height. |

## Usage

Fix the column count, or leave it at zero to derive it from the available width.

