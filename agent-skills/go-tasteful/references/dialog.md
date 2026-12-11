# Dialog

A modal surface for focused tasks and confirmations.

**Painter:** `tasteful.DialogPainter`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `actions` | `any` | yes | Action buttons shown at the bottom, right-aligned. |
| `content` | `any` | yes | Dialog body widget. Measured so the dialog grows to fit it; scrolls when taller than the window. |
| `dismissible` | `boolean` | yes | Allows closing via backdrop or escape. |
| `escapeToClose` | `boolean` | yes | Allows closing via Escape (default true). |
| `onClose` | `any` | yes | Callback invoked when the dialog closes for any reason. |
| `title` | `string` | yes | Dialog heading. |

## Usage

Give the dialog a title, a single purpose, and actions ordered from least to most destructive.

