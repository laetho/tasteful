# Section List

A vertical single-choice list with group headings, for settings-style screens with many sections.

**Painter:** `component.SectionList (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `disabled` | `boolean` | yes | Disables interaction and dims the list. |
| `items` | `any` | yes | Rows: label and optional group heading. |
| `motion` | `any` | yes | Shared motion state that lets the selection fade survive full widget-tree rebuilds. |
| `selected` | `number` | yes | Index of the selected row. |

## Usage

Use it in place of a chip group that has grown past about seven items. It is a radio group to assistive tech, and arrow, Home and End keys move the selection when focused.

