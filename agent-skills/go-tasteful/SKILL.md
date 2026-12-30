---
name: go-tasteful
description: Use the Tasteful Component Design System for gogpu/ui. Provides the theme (root package) and styled component constructors (component). Trigger when building interfaces with gogpu/ui in the Tasteful design language.
---

# go-tasteful

The Tasteful Component Design System for `gogpu/ui`: a violet accent, soft purple surfaces, and a compact Assistant type scale.

## Overview

- Module: `github.com/laetho/tasteful`
- Theme: `github.com/laetho/tasteful` (root package)
- Component package: `github.com/laetho/tasteful/component`
- Components: 65

## Getting started

```go
import (
	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/component"
	"github.com/gogpu/ui/core/button"
)

theme := tasteful.New()
btn := component.Button(theme, button.TextOpt("Submit"), button.VariantOpt(button.Filled))
```

## Usage rules

- Find a component in the table below and read `references/<component>.md`.
- Pass a `*tasteful.Theme` (or nil for the default light palette) as the first argument to each constructor.
- Any painter option you pass overrides the default Tasteful painter.
- Use `theme.AsTheme()` to register the theme with `app.WithTheme`.

## Components

| Component | Constructor | Reference |
| --- | --- | --- |
| alert | `component.Alert(theme, opts...)` | [references/alert.md](references/alert.md) |
| avatar | `component.Avatar(theme, opts...)` | [references/avatar.md](references/avatar.md) |
| badge | `component.Badge(theme, opts...)` | [references/badge.md](references/badge.md) |
| breadcrumbs | `component.Breadcrumbs(theme, opts...)` | [references/breadcrumbs.md](references/breadcrumbs.md) |
| button | `component.Button(theme, opts...)` | [references/button.md](references/button.md) |
| card | `component.Card(theme, opts...)` | [references/card.md](references/card.md) |
| cardheading | `component.Cardheading(theme, opts...)` | [references/cardheading.md](references/cardheading.md) |
| checkbox | `component.Checkbox(theme, opts...)` | [references/checkbox.md](references/checkbox.md) |
| chip | `component.Chip(theme, opts...)` | [references/chip.md](references/chip.md) |
| chipgroup | `component.Chipgroup(theme, opts...)` | [references/chipgroup.md](references/chipgroup.md) |
| collapsible | `component.Collapsible(theme, opts...)` | [references/collapsible.md](references/collapsible.md) |
| completion | `component.Completion(theme, opts...)` | [references/completion.md](references/completion.md) |
| datatable | `component.Datatable(theme, opts...)` | [references/datatable.md](references/datatable.md) |
| dialog | `component.Dialog(theme, opts...)` | [references/dialog.md](references/dialog.md) |
| divider | `component.Divider(theme, opts...)` | [references/divider.md](references/divider.md) |
| docking | `component.Docking(theme, opts...)` | [references/docking.md](references/docking.md) |
| dropdown | `component.Dropdown(theme, opts...)` | [references/dropdown.md](references/dropdown.md) |
| editor | `component.Editor(theme, opts...)` | [references/editor.md](references/editor.md) |
| emptystate | `component.Emptystate(theme, opts...)` | [references/emptystate.md](references/emptystate.md) |
| errorrow | `component.Errorrow(theme, opts...)` | [references/errorrow.md](references/errorrow.md) |
| eyebrow | `component.Eyebrow(theme, opts...)` | [references/eyebrow.md](references/eyebrow.md) |
| field | `component.Field(theme, opts...)` | [references/field.md](references/field.md) |
| flow | `component.Flow(theme, opts...)` | [references/flow.md](references/flow.md) |
| gridview | `component.Gridview(theme, opts...)` | [references/gridview.md](references/gridview.md) |
| icon | `component.Icon(theme, opts...)` | [references/icon.md](references/icon.md) |
| linechart | `component.Linechart(theme, opts...)` | [references/linechart.md](references/linechart.md) |
| link | `component.Link(theme, opts...)` | [references/link.md](references/link.md) |
| listrow | `component.Listrow(theme, opts...)` | [references/listrow.md](references/listrow.md) |
| listview | `component.Listview(theme, opts...)` | [references/listview.md](references/listview.md) |
| loadingrow | `component.Loadingrow(theme, opts...)` | [references/loadingrow.md](references/loadingrow.md) |
| menubar | `component.Menubar(theme, opts...)` | [references/menubar.md](references/menubar.md) |
| pageheader | `component.Pageheader(theme, opts...)` | [references/pageheader.md](references/pageheader.md) |
| pagination | `component.Pagination(theme, opts...)` | [references/pagination.md](references/pagination.md) |
| panelheader | `component.Panelheader(theme, opts...)` | [references/panelheader.md](references/panelheader.md) |
| panelsplit | `component.Panelsplit(theme, opts...)` | [references/panelsplit.md](references/panelsplit.md) |
| paragraph | `component.Paragraph(theme, opts...)` | [references/paragraph.md](references/paragraph.md) |
| popover | `component.Popover(theme, opts...)` | [references/popover.md](references/popover.md) |
| popupmenu | `component.Popupmenu(theme, opts...)` | [references/popupmenu.md](references/popupmenu.md) |
| pressable | `component.Pressable(theme, opts...)` | [references/pressable.md](references/pressable.md) |
| progress | `component.Progress(theme, opts...)` | [references/progress.md](references/progress.md) |
| progressbar | `component.Progressbar(theme, opts...)` | [references/progressbar.md](references/progressbar.md) |
| radio | `component.Radio(theme, opts...)` | [references/radio.md](references/radio.md) |
| scrollarea | `component.Scrollarea(theme, opts...)` | [references/scrollarea.md](references/scrollarea.md) |
| scrollview | `component.Scrollview(theme, opts...)` | [references/scrollview.md](references/scrollview.md) |
| sectionlist | `component.Sectionlist(theme, opts...)` | [references/sectionlist.md](references/sectionlist.md) |
| segmented | `component.Segmented(theme, opts...)` | [references/segmented.md](references/segmented.md) |
| select | `component.Select(theme, opts...)` | [references/select.md](references/select.md) |
| sidenav | `component.Sidenav(theme, opts...)` | [references/sidenav.md](references/sidenav.md) |
| skeleton | `component.Skeleton(theme, opts...)` | [references/skeleton.md](references/skeleton.md) |
| slider | `component.Slider(theme, opts...)` | [references/slider.md](references/slider.md) |
| spinner | `component.Spinner(theme, opts...)` | [references/spinner.md](references/spinner.md) |
| splitview | `component.Splitview(theme, opts...)` | [references/splitview.md](references/splitview.md) |
| statusdot | `component.Statusdot(theme, opts...)` | [references/statusdot.md](references/statusdot.md) |
| steps | `component.Steps(theme, opts...)` | [references/steps.md](references/steps.md) |
| stripe | `component.Stripe(theme, opts...)` | [references/stripe.md](references/stripe.md) |
| surface | `component.Surface(theme, opts...)` | [references/surface.md](references/surface.md) |
| switch | `component.Switch(theme, opts...)` | [references/switch.md](references/switch.md) |
| tabview | `component.Tabview(theme, opts...)` | [references/tabview.md](references/tabview.md) |
| tag | `component.Tag(theme, opts...)` | [references/tag.md](references/tag.md) |
| textarea | `component.Textarea(theme, opts...)` | [references/textarea.md](references/textarea.md) |
| textfield | `component.Textfield(theme, opts...)` | [references/textfield.md](references/textfield.md) |
| titlebar | `component.Titlebar(theme, opts...)` | [references/titlebar.md](references/titlebar.md) |
| toolbar | `component.Toolbar(theme, opts...)` | [references/toolbar.md](references/toolbar.md) |
| tooltip | `component.Tooltip(theme, opts...)` | [references/tooltip.md](references/tooltip.md) |
| treeview | `component.Treeview(theme, opts...)` | [references/treeview.md](references/treeview.md) |

