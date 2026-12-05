# Slider

A continuous value control with an optional snap step.

**Painter:** `tasteful.SliderPainter`

**Package:** `github.com/gogpu/ui/core/slider`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `max` | `number` | yes | Upper bound. |
| `min` | `number` | yes | Lower bound. |
| `step` | `number` | yes | Snap increment; zero keeps the slider continuous. |
| `value` | `number` | yes | Current value. |

## Usage

Leave `step` at zero for continuous dragging, or set an increment for discrete values.

