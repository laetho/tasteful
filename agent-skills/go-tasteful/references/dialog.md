# Dialog

A modal surface for focused tasks and confirmations.

**Painter:** `tasteful.DialogPainter`

**Package:** `github.com/gogpu/ui/core/dialog`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `content` | `any` | yes | Dialog body widget. |
| `dismissible` | `boolean` | yes | Allows closing via backdrop or escape. |
| `title` | `string` | yes | Dialog heading. |

## Usage

Give the dialog a title, a single purpose, and actions ordered from least to most destructive.

