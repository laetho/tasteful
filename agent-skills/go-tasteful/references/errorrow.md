# Error Row

A danger-toned message with an optional retry link, for a failed section.

**Painter:** `component.ErrorRow (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `message` | `string` | no | Error message, rendered in the danger colour and wrapped. |
| `title` | `string` | yes | Optional bold error heading above the message. |

## Usage

Place it inline where a section failed to load. Keep the message to one sentence and offer a single retry affordance.

