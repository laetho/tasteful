# Segmented

A single-select control that switches between a few views.

**Painter:** `component.Segmented (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `disabled` | `boolean` | yes | Disables interaction and dims the control. |
| `items` | `any` | yes | Segment labels. |
| `motion` | `any` | yes | Shared motion state (plus a stable key) that lets the pill slide survive full widget-tree rebuilds. |
| `quiet` | `boolean` | yes | Draws a quieter track and muted unselected labels for a subordinate second level. |
| `selected` | `number` | yes | Index of the selected segment. |
| `size` | `any` | yes | Control density: SegmentedSizeDefault or SegmentedSizeSmall for a second-level sub-navigation. |

## Usage

Use arrows to move the selection when focused. Keep segment labels to a single word.

## Nested levels

For a two-level choice such as a grouped settings sub-navigation, stack a primary Segmented with a second Segmented beneath it. `SegmentedSize(SegmentedSizeSmall)` and `SegmentedQuiet(true)` make the lower level read as a subordinate second level while keeping the accent pill on the active choice.

## Motion

Pass `SegmentedMotion(state, key)` with an app-owned `MotionState` so the pill slide survives widget-tree rebuilds: a rebuilt control resumes the slide instead of starting settled at the new selection. Use a stable key (e.g. `settings:group`); `reducedMotion` still snaps.

