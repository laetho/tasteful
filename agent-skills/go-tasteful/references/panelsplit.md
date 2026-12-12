# Panel Split

A sidebar or inspector beside content, kept at a fixed pixel size.

**Painter:** `tasteful.SplitViewPainter`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `collapsed` | `any` | yes | Signal driving the sized pane to zero width; kept across tree rebuilds. |
| `first` | `any` | yes | Widget shown in the first pane. |
| `key` | `string` | yes | Stable key for the split's motion entry, so the rail and a side panel do not share one. |
| `minFirst` | `number` | yes | Minimum size of the first pane. |
| `minSecond` | `number` | yes | Minimum size of the second pane. |
| `motion` | `any` | yes | Shared motion state that lets the collapse/expand animation survive full widget-tree rebuilds. |
| `second` | `any` | yes | Widget shown in the second pane. |
| `size` | `any` | yes | Signal holding the sized pane's width (or height) in logical pixels. |
| `sizeSecond` | `boolean` | yes | Sizes the second pane instead of the first. |

## Usage

Hold the size in a signal outside the widget tree so it survives rebuilds; a divider drag writes the new size back. Both minimum sizes hold at every window size, and the first pane's minimum wins when both cannot fit.

