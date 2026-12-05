# Progress

A circular progress indicator. Uses the accent violet for the arc.

**Painter:** `tasteful.ProgressPainter`

**Package:** `github.com/gogpu/ui/core/progress`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `indeterminate` | `boolean` | yes | Render a rotating spinner instead of a value arc. |
| `value` | `number` | yes | Progress value clamped to [0, 1]. |

## Modes

Determinate shows a value arc; indeterminate shows a rotating spinner.

