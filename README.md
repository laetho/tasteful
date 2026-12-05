# Tasteful Component Design System for gogpu/ui

A component design system for [`gogpu/ui`](https://github.com/gogpu/ui): a violet accent, soft purple
surfaces, and a compact Assistant type scale for desktop apps.

Design tokens and component metadata are declared in CUE, then rendered to documentation and an
agent skill. The runtime deliverable is Go painters and styled widget constructors for
`gogpu/ui`'s retained-mode toolkit.

## Packages

| Package | Purpose |
| --- | --- |
| `omarchy` | Reads the active Omarchy desktop palette (`colors.toml`) and converts it into a Tasteful `ColorScheme` — `Discover()`, `Load(dir)`, `(*Palette).Scheme()`, `(*Palette).Theme()`. |
| `tasteful` | The module root: a `ColorScheme` (light + dark), a `Theme` with `AsTheme() *theme.Theme`, and per-component painters (`ButtonPainter`, `CheckboxPainter`, `BadgePainter`, `ProgressPainter`). |
| `component` | Tasteful-styled convenience constructors that wire the matching painter by default. |
| `cmd/gendocs` | Generates `docs/` and `agent-skills/go-tasteful/` from the CUE metadata in `cues/`. |
| `cmd/demo` | Interactive showcase of every component (windowed app with a colour-set switcher in the sidebar: light, dark, and the desktop palette when one is available) plus `-images` PNG rendering into `cmd/demo/out/`. |
| `cues/` | CUE source of truth: design tokens, component registry, and docs. |

## Getting started

```go
import (
	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/component"
	"github.com/gogpu/ui/core/button"
)

theme := tasteful.New() // or tasteful.NewDark()

// Register the theme with the app.
app.New(app.WithTheme(theme.AsTheme()))

// Build a Tasteful-styled button.
btn := component.Button(theme, button.TextOpt("Submit"), button.VariantOpt(button.Filled))
```

Pass `nil` as the theme to use the default (light) palette. Any painter option you pass
overrides the default Tasteful painter.

## The Tasteful design language

- **Accent:** violet — `#6965DB` (light) / `#A8A5FF` (dark).
- **Surfaces:** soft purple-tinted greys, with a violet `row-selected` highlight.
- **Type:** the `Assistant` font family at a 13px base size.
- **Radii:** buttons/inputs 6px, cards 8px, modals 12px, pills `full`.

The full token set (light + dark) lives in `cues/tokens.cue` and is documented in `docs/index.md`.

## Components

| Component | Constructor | Implementation |
| --- | --- | --- |
| Button | `component.Button(theme, opts...)` | `tasteful.ButtonPainter` |
| Checkbox | `component.Checkbox(theme, opts...)` | `tasteful.CheckboxPainter` |
| Badge | `component.Badge(theme, opts...)` | `tasteful.BadgePainter` |
| Progress | `component.Progress(theme, opts...)` | `tasteful.ProgressPainter` |
| Icon | `component.Icon(theme, name, opts...)` | gogpu/ui `icon` package (vector) |
| Divider | `component.Divider(theme, opts...)` | composition (`primitives`) |
| Card | `component.Card(theme, opts...)` | composition (`primitives`) |
| Alert | `component.Alert(theme, opts...)` | composition (`primitives`) |
| Tag | `component.Tag(theme, label, opts...)` | composition (`primitives`) |
| Skeleton | `component.Skeleton(theme, opts...)` | composition (`primitives`) |
| Link | `component.Link(theme, label, onClick, opts...)` | composition (`primitives`) |
| Breadcrumbs | `component.Breadcrumbs(theme, items...)` | composition (`primitives`) |
| Switch | `component.Switch(theme, opts...)` | composition (`primitives`, animated) |
| Avatar | `component.Avatar(theme, opts...)` | custom widget (initials chip) |
| Field | `component.Field(theme, opts...)` | composition (`primitives`) |
| Pagination | `component.Pagination(theme, opts...)` | custom widget (keyboard, a11y) |
| Spinner | `component.Spinner(theme, opts...)` | custom widget (animated) |
| Steps | `component.Steps(theme, opts...)` | custom widget |
| Eyebrow | `component.Eyebrow(theme, label, opts...)` | composition (`primitives`, letter-tracked caps caption) |
| Segmented | `component.Segmented(theme, opts...)` | custom widget (animated indicator, arrow keys) |
| StatusDot | `component.StatusDot(theme, opts...)` | custom widget (sync dot, pulsing when busy) |

Divider, Card, Alert, Tag, Skeleton, Link and Breadcrumbs have no `gogpu/ui` core
widget; they are composed from `primitives` and reuse the Tasteful color scheme,
radii, and typography. `Link` is focusable and clickable; `Card`, `Alert`, `Tag`
and `Divider` are styling wrappers.

Every other `gogpu/ui` core component (radio, slider, progress bar, chip, stripe,
text field, dropdown, dialog, title bar, toolbar, line chart, menu bar, popover,
tooltip, collapsible, grid view, list view, tab view, tree view, scroll view,
split view, data table, docking) is ported as `component.X(theme, opts...)` with a
matching `tasteful.XPainter`.

Icons are pluggable. `component.Icon` uses the gogpu/ui built-in set; any type
with a `Get(name) (icon.IconData, bool)` method is an `IconSet`, and sets that
also expose `Names()` merge via `component.MergeIconSets`. The full Phosphor
collection ships as `icons/phosphor`, with the source SVGs vendored next to it
so the generated table can always be rebuilt:

```go
import (
    "github.com/gogpu/ui/icon"
    "github.com/laetho/tasteful/icons/phosphor"
)

component.IconFrom(theme, phosphor.Set, "heart", icon.Size(component.IconSizeLG))
svg := component.IconSVG(data) // standalone SVG markup
```

`icons/phosphor/assets/regular/` holds the 1512 Phosphor regular SVGs (MIT,
see `icons/phosphor/assets/LICENSE`). `task generate:icons` re-extracts them
into `icons/phosphor/icons_gen.go`; `task check:icons` fails if that table is
stale.

`icons/phosphor/assets/upstream.json` records the npm release the assets came
from. `task sync:icons` resolves `@phosphor-icons/core` (the latest release by
default, or `VERSION=2.1.1`), verifies the registry's SHA-512, validates every
SVG, and swaps the vendor directory; `task check:icons:upstream` reports when a
newer release exists.

See `docs/components/` for per-component reference.

## Pipeline

The design system is driven by CUE. Edit `cues/`, then regenerate:

```sh
task                 # list every task
task pipeline        # generate + test (the full pipeline)
task generate        # regenerate docs/ + agent-skills/
task generate:icons  # regenerate the Phosphor icon table from the vendored SVGs
task sync:icons      # update the vendored SVGs from npm (VERSION=<tag|version>)
task check:icons:upstream # report whether a newer Phosphor release exists
task test            # go vet + go test
task verify:generated # regenerate and fail if output is stale
```

## Layout

```
cues/                 CUE source of truth (tokens, components, docs)
cmd/gendocs/          docs + agent-skill generator
cmd/genicons/         Phosphor icon table generator (reads the vendored SVGs)
cmd/syncicons/        vendors the Phosphor SVGs from npm (integrity + provenance)
omarchy/              reads the desktop palette (Omarchy colors.toml)
(module root)         theme, color scheme, and component painters
component/            Tasteful-styled widget constructors
icons/phosphor/       the Phosphor regular icon set, 1512 icons + vendored SVGs
cmd/demo/out/         rendered showcase PNGs
docs/                 generated markdown documentation
agent-skills/go-tasteful/  generated agent skill
```

## License

MIT — see [LICENSE](LICENSE). The bundled Phosphor icon artwork is MIT; see
`icons/phosphor/assets/LICENSE`.
