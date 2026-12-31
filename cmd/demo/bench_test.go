//go:build !js

package main

import (
	"testing"

	"github.com/gogpu/gg"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/render"

	"github.com/laetho/tasteful"
)

// BenchmarkDemoScroll includes event delivery and either CPU rasterization
// or desktop scene recording. Neither measures GPU work or presentation.
func BenchmarkDemoScroll(b *testing.B) {
	b.Run("CPU", func(b *testing.B) { benchmarkScroll(b, false) })
	b.Run("DesktopRecording", func(b *testing.B) { benchmarkScroll(b, true) })
}

func benchmarkScroll(b *testing.B, desktop bool) {
	gg.CloseAccelerator()
	theme := tasteful.NewDark()
	a := app.New(app.WithWindowProvider(&sliderTestWindow{canvasW, canvasH}), app.WithTheme(theme.AsTheme()))
	win := a.Window()
	defer win.Close()
	if !desktop {
		win.SetRenderMode(app.RenderModeFrameworkManaged)
	}
	setDemoRoot(a, theme, nil, desktop)
	dc := gg.NewContext(canvasW, canvasH)
	tree := app.BuildLayerTree(win.Root())
	draw := func() bool {
		a.Frame()
		if desktop {
			if win.NeedsRedraw() {
				win.Root().(interface{ InvalidateScene() }).InvalidateScene()
			}
			win.CollectDirtyRegions()
			win.ClearDirtyBoundaries()
			app.PaintBoundaryLayersWithContext(win.Root(), nil, win.Context())
			tree = app.UpdateLayerTree(win.Root(), tree)
			win.ClearAfterPaint()
			return tree != nil
		}
		return win.DrawTo(render.NewCanvas(dc, canvasW, canvasH))
	}
	draw()
	p := geometry.Pt(sidebarWidth+10, canvasH/2)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dy := float32(1)
		if i%40 >= 20 {
			dy = -1
		}
		a.HandleEvent(event.NewWheelEvent(geometry.Pt(0, dy), p, p, event.ModNone))
		if !draw() {
			b.Fatal("scroll frame skipped")
		}
	}
}
