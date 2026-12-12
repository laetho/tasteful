# Status Dot

A small coloured dot that reports sync or health state.

**Painter:** `component.StatusDot (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `label` | `string` | yes | Optional text shown beside the dot. |
| `onClick` | `any` | yes | Makes the dot a button: focusable, Enter/Space activatable, role becomes button. |
| `pulse` | `boolean` | yes | Animates the dot; busy pulses by default. |
| `tooltip` | `string` | yes | Hover label shown above the dot. |
| `variant` | `enum` (Neutral, OK, Busy, Error) | yes | Status tone. |

## Usage

Add a label so the state is readable without relying on colour. Busy dots pulse by default. Set `onClick` to make the dot a button (focusable, Enter/Space, role becomes button) and `tooltip` to show a hover label.

