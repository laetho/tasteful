# Steps

A horizontal progress trail through ordered steps.

**Painter:** `component.Steps (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `active` | `number` | yes | Zero-based index of the current step. |
| `items` | `any` | yes | Step labels. |

## Usage

Completed steps show a check, the current step is emphasised, and upcoming steps stay muted.

