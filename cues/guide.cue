package tasteful

// Guide is the getting-started narrative rendered to docs/getting-started.md.
Guide: {
	title: "Getting started"
	intro: """
Tasteful is a component design system for `gogpu/ui`: a theme, a set of
painters, and styled constructors for every widget. This guide takes you from
an empty module to a running window.
"""

	sections: [{
		heading: "Install"
		body: """
```sh
go get github.com/laetho/tasteful@latest
```

The library targets `github.com/gogpu/ui` and Go 1.24 or newer. A desktop
backend is provided by `gogpu`, so a normal desktop build needs no extra
system packages beyond what `gogpu` itself requires.
"""
	}, {
		heading: "Create a theme"
		body: """
```go
import (
	"github.com/laetho/tasteful/theme"
)

th := tasteful.New()      // light
th = tasteful.NewDark()   // dark
```

The import path is `.../theme` while the package is `tasteful`; refer to it as
`tasteful.New()`. To apply a palette from outside the library, build a
`tasteful.ColorScheme` and call `tasteful.FromScheme(scheme, dark)` — the
`omarchy` package does exactly that for the desktop palette.
"""
	}, {
		heading: "Build a widget tree"
		body: """
Every component is a constructor that returns a `widget.Widget`:

```go
import (
	"github.com/gogpu/ui/primitives"
	"github.com/laetho/tasteful/component"
)

root := primitives.Box(
	primitives.Text("Settings").FontSize(tasteful.SizeHeading).Bold(),
	component.Field(th,
		component.FieldLabel("Name"),
		component.FieldControl(component.TextField(th)),
		component.FieldHint("Shown in the title bar."),
	),
	component.Switch(th,
		component.SwitchLabel("Dark mode"),
		component.SwitchOn(th.IsDark()),
		component.SwitchOnChange(func(on bool) { /* apply theme */ }),
	),
).Padding(24).Gap(16)
```
"""
	}, {
		heading: "Show a window"
		body: """
```go
gogpuApp := gogpu.NewApp(gogpu.DefaultConfig().
	WithTitle("Tasteful").
	WithSize(900, 600))

uiApp := app.New(
	app.WithWindowProvider(gogpuApp),
	app.WithPlatformProvider(gogpuApp),
	app.WithEventSource(gogpuApp.EventSource()),
	app.WithTheme(th.AsTheme()),
)
uiApp.SetRoot(root)

if err := desktop.Run(gogpuApp, uiApp); err != nil {
	log.Fatal(err)
}
```

`th.AsTheme()` projects the Tasteful colour scheme onto the toolkit's generic
palette, so framework defaults — text colour, focus rings, overlays — follow
the theme as well.
"""
	}, {
		heading: "Style with tokens"
		body: """
Painters and composition widgets read every colour, radius, size, and duration
from the theme:

- `th.Colors` holds semantic roles: `Background`, `Surface`, `Chrome`, `Text`,
  `Accent`, `Danger`, `Divider`, and the rest.
- `tasteful.Radii()` returns the corner scale, `tasteful.Typography()` the type
  scale, and the `Size*` constants the individual sizes.
- `tasteful.MotionFast` and `tasteful.MotionMedium` time transitions.

Reach for a token instead of a literal, so light and dark stay consistent and a
custom scheme can replace the palette without touching call sites.
"""
	}, {
		heading: "Compose larger surfaces"
		body: """
The composition widgets cover patterns that `gogpu/ui` leaves to the
application:

```go
component.Card(th,
	component.CardTitle("Deploy"),
	component.CardBody(primitives.Text("Ship the current build.")),
	component.CardActions(
		component.Button(th, button.TextOpt("Deploy")),
	),
)
```

`Card`, `Alert`, `Field`, `Steps`, `Breadcrumbs`, `Segmented`, `StatusDot`, and
the rest live in `component` and are documented one page each under
`docs/components/`.
"""
	}, {
		heading: "Next steps"
		body: """
- Browse `docs/components/` for the props and behaviour of each widget.
- `cmd/demo` is a running showcase of every component, with a colour-set
  switcher in the sidebar.
- `icons/phosphor` provides 1512 vector icons; pass a set to
  `component.IconFrom`.
"""
	}]
}
