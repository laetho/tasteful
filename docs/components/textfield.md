# Text Field

A single-line text input with a focus halo and placeholder.

**Painter:** `tasteful.TextFieldPainter`

**Package:** `github.com/gogpu/ui/core/textfield`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `disabled` | `boolean` | yes | Disables editing and dims the field. |
| `placeholder` | `string` | yes | Hint shown while empty. |
| `value` | `string` | yes | Initial text. |

## Usage

Label the field with `component.Field` and surface validation through its error text.

