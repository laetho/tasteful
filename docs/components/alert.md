# Alert

Inline status message for info, success, warning, and danger tones.

**Painter:** `component.Alert (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `dismissible` | `boolean` | yes | Shows a close affordance when true. |
| `text` | `string` | yes | Body message. |
| `title` | `string` | yes | Bold heading shown above the message. |
| `variant` | `enum` (Info, Success, Warning, Danger) | yes | Tone of the alert. |

## Usage

Place an alert next to the content it describes. Give it a short bold title and one sentence of detail.

