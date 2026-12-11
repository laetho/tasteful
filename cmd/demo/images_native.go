//go:build !js

package main

// Native-only rendering path: the offscreen PNG renderer and the helpers it
// needs. The browser build omits it because the gg SDF accelerator depends on
// the native HAL, which the wasm backend does not provide.

import (
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/gogpu/gg"
	_ "github.com/gogpu/gg/gpu" // register the GPU SDF accelerator
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// renderImages renders the showcase to cmd/demo/out/. Four files per theme:
// the windowed first viewport ({light,dark}.png), the full scrolling grid at
// its natural height ({light,dark}-full.png), and the full grid at a narrow
// 420px content width ({light,dark}-narrow.png).
func renderImages(opts renderOptions) {
	// The gg/gpu import registers a global GPU accelerator whose presence makes
	// the offscreen rasterizer produce an empty (transparent) image. Shut it
	// down so the PNG path falls back to CPU rendering. The windowed app never
	// calls this function, so its GPU acceleration is unaffected.
	gg.CloseAccelerator()

	outDir := opts.outDir
	if outDir == "" {
		outDir = "cmd/demo/out"
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	themes := []struct {
		name  string
		theme *tasteful.Theme
	}{
		{"light", tasteful.New()},
		{"dark", tasteful.NewDark()},
	}

	for _, t := range themes {
		theme := t.theme
		// Apply an explicit type scale and/or rounding override (the Omarchy
		// integration check) without mutating the shared default theme.
		if opts.textScale != 0 {
			cp := *theme
			cp.TextScale = float32(opts.textScale)
			theme = &cp
		}
		if opts.rounding >= 0 {
			theme = theme.WithRadii(tasteful.RadiiFromRounding(float32(opts.rounding)))
		}

		renders := []struct {
			suffix string
			img    *image.RGBA
		}{
			{"", renderApp(theme)},
			{"-full", renderContent(theme, fullContentWidth)},
			{"-narrow", renderContent(theme, narrowContentWidth)},
		}
		for _, r := range renders {
			path := filepath.Join(outDir, t.name+r.suffix+".png")
			if err := writePNG(path, r.img); err != nil {
				log.Fatal(err)
			}
			log.Printf("wrote %s", path)
		}
	}
}

// contentWidths for the full-grid renders.
const (
	fullContentWidth   float32 = 660 // the content column width in the window
	narrowContentWidth float32 = 420
)

// writePNG encodes a rendered image to path.
func writePNG(path string, img *image.RGBA) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// renderContent renders the scrollable content column at a fixed width and its
// natural height. The renderer measures the column first (WithFitSize) so the
// whole grid, not just the first viewport, is captured.
func renderContent(theme *tasteful.Theme, width float32) *image.RGBA {
	c := theme.Colors
	// The grid is taller than the renderer's default measure cap (4096px), so
	// raise the fit-to-content ceiling: the whole scrolling grid must be
	// captured, not just the first viewport.
	r := offscreen.NewRenderer(0, 0,
		offscreen.WithFitSize(),
		offscreen.WithMaxSize(0, 20000),
		offscreen.WithBackground(c.Background),
		offscreen.WithTheme(theme.AsTheme()),
	)
	col := primitives.Box(content(theme)).
		Width(width).
		Background(c.Background)
	r.Render(col)
	return r.Image()
}

// renderApp builds the app layout for the given theme and renders it.
func renderApp(theme *tasteful.Theme) *image.RGBA {
	r := offscreen.NewRenderer(canvasW, canvasH, offscreen.WithTheme(theme.AsTheme()))
	// The offscreen renderer supplies loose constraints. A fixed-size Box would
	// not do here: it hands its child a loose height, which leaves the sidebar
	// rail at its natural height instead of filling the canvas. pinned lays the
	// tree out exactly like the windowed app (tight window constraints) does.
	// The offscreen path has no event loop, so the switcher is mounted in a
	// static state: every available set is listed with the one matching the
	// rendered theme selected, and selecting does nothing.
	selected := "light"
	if theme.IsDark() {
		selected = "dark"
	}
	pal, _ := loadOmarchy()
	sets := &colorSets{
		choices:  colorSetChoices(pal),
		selected: selected,
		onSelect: func(string) {},
	}
	r.Render(&pinned{child: buildUI(theme, sets), width: canvasW, height: canvasH})
	return r.Image()
}

// pinned lays its child out with tight constraints of a fixed size, mirroring
// the constraints a window gives its root widget.
type pinned struct {
	child         widget.Widget
	width, height float32
}

func (p *pinned) Layout(ctx widget.Context, _ geometry.Constraints) geometry.Size {
	return widget.LayoutChild(p.child, ctx, geometry.Tight(geometry.Sz(p.width, p.height)))
}

func (p *pinned) Draw(ctx widget.Context, canvas widget.Canvas) {
	widget.DrawChild(p.child, ctx, canvas)
}

func (p *pinned) Event(ctx widget.Context, e event.Event) bool {
	return p.child.Event(ctx, e)
}

func (p *pinned) Children() []widget.Widget { return []widget.Widget{p.child} }
