# List View

A virtualized vertical list built from an item count.

**Painter:** `tasteful.ListViewPainter`

**Package:** `github.com/gogpu/ui/core/listview`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `itemCount` | `number` | yes | Number of rows. |
| `itemHeight` | `number` | yes | Fixed row height in logical pixels. |
| `selectedIndex` | `number` | yes | Index of the selected row. |

## Usage

Fix the row height so scrolling can position rows without measuring every item.

