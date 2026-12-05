# Line Chart

A multi-series line chart with an optional grid and value labels.

**Painter:** `tasteful.LineChartPainter`

**Package:** `github.com/gogpu/ui/core/linechart`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `series` | `any` | yes | Series data: label, colour, and points. |
| `showGrid` | `boolean` | yes | Draws horizontal grid lines. |
| `yMax` | `number` | yes | Upper bound of the value axis. |
| `yMin` | `number` | yes | Lower bound of the value axis. |

## Usage

Set the value range explicitly so a flat series does not amplify noise across the full height.

