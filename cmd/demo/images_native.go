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
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// renderImages renders the showcase to cmd/demo/out/{light,dark}.png.
func renderImages() {
	// The gg/gpu import registers a global GPU accelerator whose presence makes
	// the offscreen rasterizer produce an empty (transparent) image. Shut it
	// down so the PNG path falls back to CPU rendering. The windowed app never
	// calls this function, so its GPU acceleration is unaffected.
	gg.CloseAccelerator()

	outDir := "cmd/demo/out"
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
		img := renderApp(t.theme)
		path := filepath.Join(outDir, t.name+".png")
		f, err := os.Create(path)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			f.Close()
			log.Fatal(err)
		}
		f.Close()
		log.Printf("wrote %s", path)
	}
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
