# Docking

A layout host with centre, side, top, and bottom zones.

**Painter:** `tasteful.DockingPainter`

**Package:** `github.com/gogpu/ui/core/docking`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `centerContent` | `any` | yes | Widget shown in the centre zone. |
| `leftRatio` | `number` | yes | Width ratio of the left zone. |
| `rightRatio` | `number` | yes | Width ratio of the right zone. |

## Usage

Give the host a centre widget and add panels to the zones you need.

