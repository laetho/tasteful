//go:build js && wasm

package main

import (
	"log"
	"syscall/js"

	"github.com/gogpu/gg"
	"github.com/gogpu/gg/integration/ggcanvas"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/render"
	"github.com/gogpu/ui/widget"
)

// runHost drives the showcase in the browser.
//
// Direct rendering needs a complete scene for each new WebGPU surface.
// CPU fallback instead retains the pixmap and uploads only damaged regions.
func runHost(gogpuApp *gogpu.App, uiApp *app.App) error {
	params := js.Global().Get("URLSearchParams").New(js.Global().Get("location").Get("search"))
	if params.Call("get", "renderer").String() == "cpu" {
		gg.CloseAccelerator()
	}
	uiApp.Window().SetRenderMode(app.RenderModeFrameworkManaged)

	var canvas *ggcanvas.Canvas
	var painted bool
	var overlayCount int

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
			if gg.AcceleratorCanRenderDirect() {
				win.SetRenderMode(app.RenderModeHostManaged)
				log.Print("demo: direct WebGPU rendering")
			} else {
				gg.CloseAccelerator()
				log.Print("demo: CPU rasterization, WebGPU presentation")
			}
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

		// Host-managed DrawTo always paints. Skip idle callbacks before
		// queuing any GPU work, but keep animation and overlay frames.
		direct := win.RenderMode() == app.RenderModeHostManaged
		if direct {
			if painted && !win.NeedsRedraw() && !win.NeedsAnimationFrame() &&
				overlayCount == win.OverlayCount() && !win.HasDirtyOverlays() &&
				!widget.NeedsRedrawInTree(win.Root()) {
				return
			}
			overlayCount = win.OverlayCount()
			win.ClearAnimationFrame()
		}

		cc := canvas.Context()
		cc.Push()
		cc.Identity()
		cc.ClearPath()
		cc.ResetFrameDamage()
		target := render.NewCanvas(cc, cw, ch)
		if direct {
			// Clear only updates the CPU pixmap. Queue the background as a
			// GPU draw instead, including on frames with just a hover change.
			target.DrawRect(geometry.NewRect(0, 0, float32(cw), float32(ch)), win.ThemeBackground())
		}
		drawn := win.DrawTo(target)
		cc.Pop()
		if !drawn {
			return
		}

		if direct {
			win.ClearOverlayRedraw()
			canvas.MarkDirty()
		} else if damage := cc.FrameDamageUnion(); !damage.Empty() {
			canvas.MarkDirtyRegion(damage)
		} else {
			canvas.MarkDirty()
		}

		if err := canvas.Render(dc.RenderTarget()); err != nil {
			log.Printf("demo: canvas.Render: %v", err)
			return
		}
		if !painted {
			painted = true
			// index.html watches for this so a canvas that never receives a
			// frame reports the failure instead of sitting there empty.
			if hook := js.Global().Get("__tastefulPainted"); hook.Type() == js.TypeFunction {
				hook.Invoke()
			}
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
