# AGENTS.md

Working rules for **Tasteful Component Design System for gogpu/ui**
(module `github.com/laetho/tasteful`).

Read this before changing tokens, components, or the demo. The first section is
the one that matters most.

## CUE is the source of truth

Design tokens, component metadata, and the documentation derived from them are
declared in `cues/`:

| File | Holds |
| --- | --- |
| `cues/lib.cue` | schemas: `#Color`, `#Token`, `#Size`, `#Duration`, `#Prop`, `#Component` |
| `cues/tokens.cue` | every design token: colours, radii, typography, motion, spacing |
| `cues/components.cue` | component metadata (name, tag, painter, props) |
| `cues/render.cue` | the `Render` structure that `cmd/gendocs` evaluates |

**Land every change in CUE as you make it.** A token or value that changes in Go
changes in the same commit as its `cues/` entry, keeping the root package and
`cues/tokens.cue` in lockstep.

When CUE cannot express something yet, extend the schema in `cues/lib.cue` and
the renderer in `cmd/gendocs`, then regenerate.

### Generated files

These paths are outputs. Each has exactly one source:

| Output | Source |
| --- | --- |
| `docs/` | `cues/` via `cmd/gendocs` |
| `agent-skills/go-tasteful/` | `cues/` via `cmd/gendocs` |
| `icons/phosphor/icons_gen.go` | `icons/phosphor/assets/` via `cmd/genicons` |

Edit the source, run the generator, and commit the regenerated output with it.
`README.md` and `Taskfile.yml` are hand-maintained files.

## Commands

| Command | Does |
| --- | --- |
| `task` | list every task |
| `task generate` | evaluate `cues/` → `docs/` + `agent-skills/` |
| `task check:generated` | fail if the generated output is stale |
| `task test` | `go test ./...` |
| `task build` | `go build ./...` |
| `task pipeline` | generate + vet + test |
| `task demo` | run the windowed showcase |
| `task demo:images` | render `cmd/demo/out/{light,dark}.png` |
| `task demo:wasm` | build the showcase to WebAssembly, serve it on `127.0.0.1:9999`, and open it in Chromium with the flags that enable WebGPU (`DEMO_BROWSER` overrides the command) |
| `task demo:wasm:build` | compile `cmd/demo/web/demo.wasm` and copy `wasm_exec.js` |
| `task demo:wasm:clean` | remove the built WebAssembly artefacts |
| `task generate:icons` | rebuild `icons/phosphor/icons_gen.go` from the vendored SVGs |
| `task check:icons` | fail if the icon table is stale |
| `task sync:icons` | vendor a newer `@phosphor-icons/core` release, then regenerate |

Run these before calling work done: `gofmt -l .` (empty output), `go vet ./...`,
`go test ./...`, `task check:generated`, and `task check:icons` after icon work.

## Change a design token

1. Update the entry in `cues/tokens.cue` (name, light, dark, description).
2. Mirror it at the module root: colours in `colors.go` `Light()` **and**
   `Dark()`; radii in `radii.go`; type in `typography.go`; timings in
   `motion.go`.
3. Use the token at the call site, so literals stay confined to the root
   package.
4. Run `task generate` and commit the regenerated docs with the change.

CUE hex is `#RRGGBB` or `#RRGGBBAA`; a Go value built with
`widget.RGBA(r, g, b, a)` maps to the same 8-digit form.

## Add a component

1. `cues/components.cue`: declare the component (name, tag, painter, props) —
   its docs page and agent-skill reference render from this.
2. Styling: `<name>.go` painter at the module root for a `gogpu/ui` core widget, or
   `component/<name>.go` for a composition widget built on `primitives`.
3. Constructor in `component/<name>.go` (returns `widget.Widget`).
4. Demo card in `cmd/demo/main.go` so it is actually exercised.
5. Tests (`component/<name>_test.go`) covering layout, interaction, and a11y
   where the widget is interactive.
6. README components table row.
7. Run `task generate && task test`.

## Layout and code conventions

- The module root is package `tasteful`: `import "github.com/laetho/tasteful"`
  and refer to it as `tasteful.X`.
- Painters: `type XPainter struct{ Theme *Theme }`, a `resolveColors()` that maps
  `Theme.Colors` onto the core widget's colour struct with a package-level
  default fallback, and nil-theme safety.
- Composition widgets get colours through `colorsOf(theme)` (nil-safe →
  `tasteful.Light()`) and reuse `bounded`, `cardRadius()`, `pillRadius()` from
  `component/`.
- Derive tints with `Color.WithAlpha`, promoting them to tokens once two or more
  components share them.
- Motion uses `tasteful.MotionFast` / `tasteful.MotionMedium` with
  `tasteful.SmoothStep` or `tasteful.EaseOutCubic`; drive it with
  `widget.AnimationScheduler` when available and fall back to
  `ctx.InvalidateRect`.
- Interactive widgets embed `widget.WidgetBase` and implement all six
  `a11y.Accessible` methods (`RoleSwitch`, `RoleRadioGroup`, `RoleLink`, …).
- `Layout` returns `constraints.MaxWidth` when the widget stretches; tests
  capture the size `Layout` returns, since some widgets leave `SetBounds` to
  the parent.

## Demo rules (`cmd/demo`)

- Keep every showcase card a repaint boundary (`box.SetRepaintBoundary(true)` in
  `card()`), so an interaction repaints one card instead of the page.
- Call `gg.CloseAccelerator()` at the top of `renderImages()`, so the PNG path
  rasterizes on the CPU (the `gg/gpu` accelerator leaves the buffer
  transparent).
- Keep `renderApp` wrapping the UI in `pinned`: the offscreen renderer supplies
  loose constraints and `pinned` restores the tight canvas ones, which is what
  gives the sidebar its full height.
- Run the demo with `go run ./cmd/demo`. `go build ./cmd/demo` writes a `demo`
  binary at the module root, which `.gitignore` covers; `go build -o /dev/null
  ./cmd/demo` type-checks without leaving the binary behind.
- The browser build uses its own host: `host_wasm.go` renders the tree into a
  single `ggcanvas` and presents it, because `ui/desktop` draws each repaint
  boundary through the `gg/gpu` accelerator and that package has no wasm
  build. Keep `host_native.go` on `desktop.Run`, and keep the `gg/gpu`
  import in `images_native.go` so the accelerator stays out of the wasm
  binary. `-images` needs the offscreen renderer, so it reports that it is
  unavailable in the browser.
- The browser host rasterises on the CPU: `gg/gpu` has no wasm build, so a full
  repaint of the showcase costs 60-100 ms at 1368x695 and only the texture
  upload reaches the GPU. Expect that until the accelerator gains a browser
  backend; the host is shaped to take it when it lands.
- A canvas size change calls `canvas.Resize` and `win.HandleResize` together:
  the window keeps cached boundary scenes recorded against the old pixmap, so
  without the full repaint HandleResize requests, a resized canvas paints only
  the changed corners and shows black elsewhere. Keep the `!important` on the
  canvas width/height in `index.html` too; the platform writes inline styles
  from the configured 900x600 size.

## Icons

- `icons/phosphor` is the Phosphor *regular* set (1512 icons, viewBox 256).
- Source SVGs and the upstream MIT `LICENSE` are vendored in
  `icons/phosphor/assets/`; `assets/upstream.json` records the release that
  produced them.
- Update icons through `task sync:icons` (verifies the registry SHA-512 and
  validates every SVG), then `task generate:icons`.
- Keep the Phosphor MIT notice in `icons/phosphor/assets/LICENSE` and in the
  generated file header.

## Vocabulary

Write about Tasteful in its own terms — the design language, its tokens, its
components — across code, comments, docs, and task descriptions. Keep
third-party attribution to the artwork that ships: the Phosphor MIT notice.

## Documentation

Prose lives in `cues/` descriptions, which render into `docs/` and the agent
skill. Change wording in `cmd/gendocs` or `cues/`, run `task generate`, and
commit the regenerated output.
