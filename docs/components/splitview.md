# Split View

Two panes separated by a draggable divider.

**Painter:** `tasteful.SplitViewPainter`

**Package:** `github.com/gogpu/ui/core/splitview`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `first` | `any` | yes | Widget shown in the first pane. |
| `initialRatio` | `number` | yes | Initial size ratio of the first pane. |
| `second` | `any` | yes | Widget shown in the second pane. |

## Usage

Set the initial ratio and let the user adjust it; both panes keep their own layout.

