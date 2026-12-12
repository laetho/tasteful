# Field

A labelled form row that wraps any control with hint and error text.

**Painter:** `component.Field (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `control` | `any` | yes | Input widget wrapped by the field. |
| `error` | `string` | yes | Error text; replaces the hint. |
| `gap` | `number` | yes | Vertical spacing between the label, control and hint/error (default 6). |
| `hint` | `string` | yes | Helper text shown below the control. |
| `label` | `string` | yes | Field label. |
| `labelQuiet` | `boolean` | yes | Renders the label in the secondary quiet style (regular weight, secondary colour). |
| `required` | `boolean` | yes | Marks the label with an asterisk. |

## Usage

Wrap an input, set a hint for guidance, and set an error to surface validation. The error replaces the hint. Use `labelQuiet` for an auxiliary label that should recede next to its neighbours.

