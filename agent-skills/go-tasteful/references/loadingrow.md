# Loading Row

A spinner beside a label, for a row still fetching its data.

**Painter:** `component.LoadingRow (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `label` | `string` | no | Label shown beside the spinner. |
| `size` | `number` | yes | Spinner diameter in logical pixels (default 20). |

## Usage

Use it for a section that loads asynchronously, and swap in the content or an error row when the request settles.

