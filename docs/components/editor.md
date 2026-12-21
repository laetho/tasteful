# Editor

**Painter:** `component.Editor (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `bare` | `boolean` | yes | Draws the editor without a surface fill, border or focus ring. |
| `label` | `string` | yes | Accessibility label for the editor. |
| `language` | `string` | yes | Language passed to the syntax highlighter; empty renders plain text. |
| `maxLines` | `number` | yes | Visible line cap; content past it scrolls (default 24). |
| `minLines` | `number` | yes | Minimum visible line count (default 6). |
| `onChange` | `any` | yes | Callback invoked with the buffer text after every edit. |
| `onSubmit` | `any` | yes | Callback invoked on Enter; when set, Shift+Enter inserts a newline. |
| `padding` | `any` | yes | Content padding (horizontal, vertical) in logical pixels. |
| `placeholder` | `string` | yes | Hint shown while empty and unfocused. |
| `readOnly` | `boolean` | yes | Renders the editor selectable but not editable. |
| `tabWidth` | `number` | yes | Width in spaces a tab is rendered as (default 4). |
| `value` | `string` | yes | Initial text (the editor is two-way bound to a signal). |

