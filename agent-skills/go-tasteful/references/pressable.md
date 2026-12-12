# Pressable

A focusable, clickable container that adds button behaviour to any child widget.

**Painter:** `component.Pressable (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `disabled` | `boolean` | yes | Disables interaction and focus. |
| `key` | `string` | yes | Stable key for the container's motion entry. |
| `label` | `string` | yes | Accessibility label; defaults to the child's label. |
| `motion` | `any` | yes | Shared motion state that lets the hover fill survive full widget-tree rebuilds. |
| `onClick` | `any` | yes | Activation callback fired on click or Enter/Space. |
| `overlay` | `boolean` | yes | Draws the hover/press fill over an opaque child such as a Card. |
| `radius` | `number` | yes | Corner radius; defaults to the theme's S step. |
| `role` | `any` | yes | Accessibility role; defaults to button. |
| `selected` | `boolean` | yes | Draws the selected-row fill. |

## Usage

Wrap a non-text surface such as a Card with `PressableOverlay` so the hover/press fill draws over the opaque child. It is keyboard-accessible: focus with Tab, activate with click, Enter or Space, and it reports itself to assistive tech as a button by default.

