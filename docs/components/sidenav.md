# Side Nav

The app-shell sidebar navigation, stacking nav items and groups with an icon-rail collapse mode.

**Painter:** `component.SideNav (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `collapsed` | `boolean` | yes | Drives the icon-only rail mode; label stays accessible. |
| `gap` | `number` | yes | Vertical spacing between items/groups (default 4). |
| `items` | `any` | yes | Nav items and groups shown in the navigation. |
| `motion` | `any` | yes | Shared motion state that lets each item's selection fade survive full widget-tree rebuilds. |

## Usage

Drive the collapsed mode from an external bool so it survives tree rebuilds. Each item reports its label to assistive tech even when collapsed to an icon.

