# Page Header

A bold page-title, wrapped subtitle, right-aligned actions, and an optional below slot on one baseline.

**Painter:** `component.PageHeader (composition)`

**Package:** `github.com/laetho/tasteful/component`

## Props

| Prop | Type | Optional | Description |
| --- | --- | --- | --- |
| `above` | `any` | yes | Widget rendered above the title, for an eyebrow or breadcrumb trail that introduces the page. |
| `gap` | `number` | yes | Vertical spacing between rows (default 8). |
| `subtitle` | `string` | yes | Secondary subtitle that wraps to the available width. |
| `title` | `string` | no | Page title, rendered bold at the page-title size. |

## Usage

Place it at the top of a page. Actions wrap below the title at narrow widths instead of crowding it; the below slot holds tabs or a chip group. Header actions: small buttons — use a compact (small) button so it reads as a secondary row against the larger page title.

