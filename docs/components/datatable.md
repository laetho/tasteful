# Data Table

A column-aligned table with sortable headers and row selection.

**Painter:** `tasteful.DataTablePainter`

**Package:** `github.com/gogpu/ui/core/datatable`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `columns` | `any` | yes | Column definitions: key, title, width, sortable, align. |
| `rowCount` | `number` | yes | Number of data rows. |
| `rowHeight` | `number` | yes | Row height in logical pixels. |

## Usage

Supply columns and a cell lookup. Right-align numeric columns for a tabular figure rhythm.

