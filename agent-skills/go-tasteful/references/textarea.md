# Textarea

**Painter:** `component.TextArea (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `label` | `string` | yes | Accessibility label. |
| `maxLines` | `number` | yes | Visible line cap (default 12); content past it is clipped. |
| `maxRunes` | `number` | yes | Maximum rune count; 0 = unlimited. |
| `minLines` | `number` | yes | Minimum visible line count (default 4), so the field reads as multi-line. |
| `onSubmit` | `any` | yes | Callback invoked on Enter; when set, Shift+Enter inserts a newline. |
| `placeholder` | `string` | yes | Hint shown while empty and unfocused. |
| `value` | `string` | yes | Initial text (the field is two-way bound to a signal). |

