//go:build js && wasm

package main

import (
	"log"
	"syscall/js"

	"github.com/gogpu/gg"
	"github.com/gogpu/gg/integration/ggcanvas"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/render"
)

// runHost drives the showcase in the browser.
//
// The desktop host (ui/desktop) renders every repaint boundary into its own
// GPU texture through the gg accelerator. The accelerator is the one piece of
// the stack that has no browser build, so desktop's per-boundary path falls
// back to the CPU and presents empty textures: the page loads, the WebGPU
// adapter is selected, and the canvas stays blank.
//
// This host draws the whole widget tree into a single ggcanvas instead and
// lets it take the universal CPU path (rasterize, upload the pixmap, present a
// textured quad), which the browser backend supports. The window runs in
// framework-managed mode so the pixmap keeps its pixels between frames and
// only the regions that changed are repainted and uploaded.
func runHost(gogpuApp *gogpu.App, uiApp *app.App) error {
	uiApp.Window().SetRenderMode(app.RenderModeFrameworkManaged)

	var canvas *ggcanvas.Canvas
	var painted bool

	gogpuApp.OnDraw(func(dc *gogpu.Context) {
		w, h := dc.Width(), dc.Height()
		if w <= 0 || h <= 0 {
			return
		}

		win := uiApp.Window()

		if canvas == nil {
			provider := gogpuApp.GPUContextProvider()
			if provider == nil {
				return
			}
			c, err := ggcanvas.New(provider, w, h)
			if err != nil {
				log.Printf("demo: ggcanvas.New: %v", err)
				return
			}
			canvas = c
			// Wire GPU texture creation for GPUView widgets, as desktop does.
			cc := canvas.Context()
			win.Context().SetOnCreateGPUTexture(func(width, height int) (any, func()) {
				return cc.CreateOffscreenTexture(width, height)
			})
		}

		// A size change needs a full tree repaint. The window keeps its cached
		// boundary scenes, which recorded against the old pixmap, so without
		// this a resized canvas paints only the dirty corners and stays black
		// everywhere else. HandleResize raises needsFullRepaint, and running it
		// before Frame lets the same frame lay out and repaint at the new size.
		cw, ch := canvas.Size()
		if cw != w || ch != h {
			if err := canvas.Resize(w, h); err != nil {
				log.Printf("demo: canvas.Resize: %v", err)
				return
			}
			cw, ch = w, h
			win.HandleResize(w, h)
		}

		// Layout, animation ticks, and event delivery for this frame.
		uiApp.Frame()

		// Draw into the canvas context directly so gg's damage tracking can
		// answer "did anything change?". uiApp.Frame delivers the input events
		// and clears the window's invalidation state in the same call, so the
		// window has nothing left to report by the time the draw starts;
		// ggcanvas.Draw would instead mark the whole canvas dirty every frame.
		cc := canvas.Context()
		cc.Push()
		cc.Identity()
		cc.ClearPath()
		cc.ResetFrameDamage()
		drawn := win.DrawTo(render.NewCanvas(cc, cw, ch))
		cc.Pop()
		if !drawn {
			return
		}

		if damage := cc.FrameDamageUnion(); !damage.Empty() {
			canvas.MarkDirtyRegion(damage)
		} else {
			canvas.MarkDirty()
		}

		if !painted {
			painted = true
			// index.html watches for this so a canvas that never receives a
			// frame reports the failure instead of sitting there empty.
			if hook := js.Global().Get("__tastefulPainted"); hook.Type() == js.TypeFunction {
				hook.Invoke()
			}
		}

		if err := canvas.Render(dc.RenderTarget()); err != nil {
			log.Printf("demo: canvas.Render: %v", err)
		}
	})

	gogpuApp.OnClose(func() {
		uiApp.Window().Close()
		gg.CloseAccelerator()
		if canvas != nil {
			_ = canvas.Close()
		}
	})

	return gogpuApp.Run()
}
