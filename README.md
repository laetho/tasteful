# Tasteful Component Design System for gogpu/ui

A component design system for [`gogpu/ui`](https://github.com/gogpu/ui): an Oxide-neutral palette with the Dramasearch green accent, near-neutral surfaces,
surfaces, and a compact Assistant type scale for desktop apps.

Design tokens and component metadata are declared in CUE, then rendered to documentation and an
agent skill. The runtime deliverable is Go painters and styled widget constructors for
`gogpu/ui`'s retained-mode toolkit.

## Packages

| Package | Purpose |
| --- | --- |
| `omarchy` | Reads the active Omarchy desktop palette (`colors.toml`) and converts it into a Tasteful `ColorScheme` — `Discover()`, `Load(dir)`, `(*Palette).Scheme()`, `(*Palette).Theme()`. `ThemeFromSystem` and `Watch` additionally fold in the live desktop signals: Hyprland corner rounding, the shell text size, the monospace family, and the reduced-motion flag. |
| `tasteful` | The module root: a `ColorScheme` (light + dark), a `Theme` with `AsTheme() *theme.Theme`, and per-component painters (`ButtonPainter`, `CheckboxPainter`, `BadgePainter`, `ProgressPainter`). |
| `component` | Tasteful-styled convenience constructors that wire the matching painter by default. |
| `cmd/gendocs` | Generates `docs/` and `agent-skills/go-tasteful/` from the CUE metadata in `cues/`. |
| `cmd/demo` | Interactive showcase of every component (windowed app with a colour-set switcher in the sidebar: light, dark, and the desktop palette when one is available) plus `-images` PNG rendering into `cmd/demo/out/`. It also builds for WebAssembly; see [Browser demo](#browser-demo). |
| `cmd/wasmserve` | Serves `cmd/demo/web/` over HTTP with the MIME type the WebAssembly loader needs. |
| `cues/` | CUE source of truth: design tokens, component registry, and docs. |

## Browser demo

The showcase compiles to WebAssembly and renders through WebGPU:

```sh
task demo:wasm        # build, serve, and open http://127.0.0.1:9999
```

The task opens the address in Google Chrome with the flags that switch WebGPU on
there (`--enable-unsafe-webgpu --enable-features=Vulkan --use-angle=vulkan`).
Name another command with `task demo:wasm DEMO_BROWSER="chromium"`,
or forward `-browser` after `--`; a machine without Chrome falls back to the
default handler. Pass `-open=false` to keep the server windowless.

Use a WebGPU-capable browser (Chrome or Edge 113+ with hardware acceleration).
When the browser reports no GPU adapter the page says so above the canvas
rather than leaving an empty rectangle, and a frame that never reaches the
canvas is reported after ten seconds.

`task demo:wasm:build` writes `cmd/demo/web/demo.wasm`, and
`task demo:wasm:clean` removes it again; both artefacts are gitignored, so
`index.html` stays the only file to maintain.

The task build draws directly to the WebGPU surface when available. Open
`http://127.0.0.1:9999/?renderer=cpu` to compare CPU rasterisation with
WebGPU presentation. Both paths require WebGPU. The browser console logs
which renderer started.

`cmd/demo/build-wasm.sh` builds against a temporary copy of `gg` v0.52.14
with corrected WGSL uniform padding and the optional Vello compute path
disabled. The desktop dependency and Go module cache stay unchanged.
A plain `GOOS=js GOARCH=wasm go build` without the task uses CPU rasterisation.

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

- **Accent:** Dramasearch green — `#1F5F4A` (light) / `#8FD3B8` (dark).
- **Surfaces:** Oxide neutrals, with a soft green `row-selected` highlight.
- **Type:** the `Assistant` font family at a 13px base size.
- **Radii:** buttons/inputs 6px, cards 8px, modals 12px, pills `full`.
- **Spacing:** a shared `SpaceXXS`…`SpaceXXXL` scale (2/4/8/16/24/32/48/64) in `spacing.go`.
- **Size:** `ControlHeight` (32) and `ControlHeightCompact` (24) in `sizes.go`; icons use `IconSizeSM`…`IconSizeXL` (14/16/18/21).
- **Type:** the `SizeEyebrow`…`SizeHeading` scale (10/11/12/13/14/16/20) in `typography.go`.

The full token set (light + dark) lives in `cues/tokens.cue` and is documented in `docs/index.md`.

## Components

Tasteful ships **57 components**. The table below lists the ones with a distinct
implementation; every other `gogpu/ui` core widget is ported as
`component.X(theme, opts...)` with a matching `tasteful.XPainter`.

| Component | Constructor | Implementation |
| --- | --- | --- |
| Button | `component.Button(theme, opts...)` | `tasteful.ButtonPainter` |
| Checkbox | `component.Checkbox(theme, opts...)` | `tasteful.CheckboxPainter` |
| Badge | `component.Badge(theme, opts...)` | `tasteful.BadgePainter` |
| Progress | `component.Progress(theme, opts...)` | `tasteful.ProgressPainter` |
| Icon | `component.Icon(theme, name, opts...)` | gogpu/ui `icon` package (vector) |
| Divider | `component.Divider(theme, opts...)` | composition (`primitives`) |
| Card | `component.Card(theme, opts...)` | composition (`primitives`) |
| CardHeading | `component.CardHeading(theme, icon, title, subtitle, opts...)` | composition (circular accent badge + title + subtitle) |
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
| Flow | `component.Flow(opts...)` | custom layout (wrapping row) |
| ChipGroup | `component.ChipGroup(theme, opts...)` | custom widget (wrapping single-choice chips, a11y) |
| ScrollArea | `component.ScrollArea(theme, content, opts...)` | custom widget over `scrollview` (gutter, persisted offset, clamping, stick-to-end) |
| PanelSplit | `component.PanelSplit(theme, opts...)` | custom widget over `splitview` (pixel-sized pane, min sizes at every width) |
| Paragraph | `component.Paragraph(theme, text, opts...)` | composition (`RichText`; wraps words) |
| Surface | `component.Surface(theme, opts...)` | composition (`primitives`) |
| PageHeader | `component.PageHeader(theme, opts...)` | custom widget (wrapping subtitle, wrapping actions, below slot) |
| PanelHeader | `component.PanelHeader(theme, title, opts...)` | composition (`primitives`, icon-only close) |
| EmptyState | `component.EmptyState(theme, title, hint, opts...)` | composition (centred, wrapping) |
| LoadingRow | `component.LoadingRow(theme, label, opts...)` | composition (`spinner` + text) |
| ErrorRow | `component.ErrorRow(theme, message, opts...)` | composition (danger, retry link) |
| SideNav | `component.SideNav(theme, opts...)` | custom widget (nav items, icon-rail collapse, a11y) |
| SectionList | `component.SectionList(theme, opts...)` | custom widget (single-choice, group headings, a11y) |
| PopupMenu | `component.PopupMenu(theme, items, opts...)` | custom widget (overlay menu: icons/checks, shortcuts, headers, separators, mouse+keyboard, a11y) |
| TextAreaCompletion | `component.TextAreaCompletion(theme, text, opts...)` | custom widget (overlay completion popup anchored to a `TextArea` caret: triggers on a char, groups, filters as you type, keyboard select) |
| Editor | `component.Editor(theme, opts...)` | custom widget (syntax-highlighted editable code view with a line-number gutter and undo/redo) |

Divider, Card, Alert, Tag, Skeleton, Link, Breadcrumbs, Surface, PanelHeader,
EmptyState, LoadingRow and ErrorRow have no `gogpu/ui` core widget; they are
composed from `primitives` and reuse the Tasteful color scheme, radii, and
typography. `Link` is focusable and clickable; the other styling wrappers and
compositions are static. Paragraph is a word-wrapping `RichText` line, and
PageHeader, PanelHeader, SideNav and SectionList are interactive compositions
with their own a11y roles.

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
cmd/demo/web/         browser shell, plus the built wasm and wasm_exec.js
cmd/wasmserve/        static server for the browser demo
docs/                 generated markdown documentation
agent-skills/go-tasteful/  generated agent skill
```

## License

MIT — see [LICENSE](LICENSE). The bundled Phosphor icon artwork is MIT; see
`icons/phosphor/assets/LICENSE`.
