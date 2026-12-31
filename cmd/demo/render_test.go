//go:build !js

package main

import (
	"bytes"
	"image"
	"testing"

	"github.com/gogpu/gg"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/render"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/component"
)

func TestDesktopTooltipHover(t *testing.T) {
	trigger := primitives.Text("Hover target")
	tip := component.Tooltip(nil, popover.TriggerWidget(trigger), popover.TooltipText("Hint"), popover.Delay(0))
	root := primitives.Box(primitives.HBox(tip)).Padding(32)
	a := app.New(app.WithWindowProvider(&sliderTestWindow{400, 200}))
	a.SetRoot(root)
	win := a.Window()
	defer win.Close()
	a.Frame()
	app.PaintBoundaryLayersWithContext(root, nil, win.Context())
	win.ClearAfterPaint()
	move := func(p geometry.Point) {
		a.HandleEvent(event.NewMouseEvent(event.MouseMove, event.ButtonNone, 0, p, p, event.ModNone))
		a.Frame()
	}
	move(trigger.ScreenBounds().Center())
	if win.OverlayCount() != 1 {
		t.Fatal("hover over the trigger did not open the tooltip")
	}
	move(geometry.Pt(1, 1))
	if win.HasOverlays() {
		t.Fatal("tooltip stayed open after pointer left the trigger")
	}
}

func TestDesktopPanelReuseAndHitTargets(t *testing.T) {
	theme := tasteful.NewDark()
	a := app.New(app.WithWindowProvider(&sliderTestWindow{canvasW, canvasH}), app.WithTheme(theme.AsTheme()))
	win := a.Window()
	defer win.Close()
	setDemoRoot(a, theme, nil, true)
	paint := func() {
		a.Frame()
		app.PaintBoundaryLayersWithContext(win.Root(), nil, win.Context())
		win.ClearAfterPaint()
	}
	paint()
	view := win.Root().Children()[1].Children()[0].(*scrollview.Widget)
	var panels *responsiveRow
	var field *component.SelectWidget
	var find func(widget.Widget)
	find = func(w widget.Widget) {
		if row, ok := w.(*responsiveRow); ok {
			panels = row
		}
		if s, ok := w.(*component.SelectWidget); ok && field == nil {
			field = s
		}
		for _, child := range w.Children() {
			find(child)
		}
	}
	find(view)
	if panels == nil || field == nil || !field.IsScreenOriginValid() {
		t.Fatal("expected visible model selector")
	}
	panel := panels.children[0].(*primitives.BoxWidget)
	version := panel.SceneCacheVersion()
	before := field.ScreenOrigin()
	p := geometry.Pt(sidebarWidth+10, canvasH/2)
	a.HandleEvent(event.NewWheelEvent(geometry.Pt(0, 1), p, p, event.ModNone))
	paint()
	_, y := view.ScrollOffset()
	if y <= 0 || field.ScreenOrigin() != before.Sub(geometry.Pt(0, y)) {
		t.Fatalf("selector origin %v -> %v after scrolling %v", before, field.ScreenOrigin(), y)
	}
	if version == 0 || panel.SceneCacheVersion() != version {
		t.Fatal("scroll did not reuse the panel scene")
	}
	p = field.ScreenBounds().Center()
	a.HandleEvent(event.NewMouseEvent(event.MouseMove, event.ButtonNone, 0, p, p, event.ModNone))
	paint()
	if panel.SceneCacheVersion() == version {
		t.Fatal("hover did not repaint the cached panel")
	}
}

func TestDemoScrollAndIdle(t *testing.T) {
	gg.CloseAccelerator()
	for _, desktop := range []bool{false, true} {
		theme := tasteful.NewDark()
		a := app.New(app.WithWindowProvider(&sliderTestWindow{canvasW, canvasH}), app.WithTheme(theme.AsTheme()))
		win := a.Window()
		defer win.Close()
		if !desktop {
			win.SetRenderMode(app.RenderModeFrameworkManaged)
		}
		setDemoRoot(a, theme, nil, desktop)
		dc := gg.NewContext(canvasW, canvasH)
		draw := func() {
			a.Frame()
			if desktop {
				app.PaintBoundaryLayersWithContext(win.Root(), nil, win.Context())
				win.ClearAfterPaint()
			} else if !win.DrawTo(render.NewCanvas(dc, canvasW, canvasH)) {
				t.Fatal("skipped dirty frame")
			}
		}
		draw()
		win.ClearAnimationFrame()
		a.Frame()
		if win.NeedsAnimationFrame() {
			t.Fatalf("desktop=%v: offscreen animations kept the window awake", desktop)
		}
		if !desktop && win.DrawTo(render.NewCanvas(dc, canvasW, canvasH)) {
			t.Fatal("idle CPU canvas repainted")
		}
		p := geometry.Pt(sidebarWidth+10, canvasH/2)
		scroll := func(delta float32) {
			a.HandleEvent(event.NewWheelEvent(geometry.Pt(0, delta), p, p, event.ModNone))
			draw()
		}
		view := win.Root().Children()[1].Children()[0].(interface{ ScrollOffset() (float32, float32) })
		var before []byte
		if !desktop {
			before = bytes.Clone(dc.Image().(*image.RGBA).Pix)
		}
		scroll(1)
		if _, y := view.ScrollOffset(); y <= 0 {
			t.Fatal("wheel did not move the viewport")
		}
		if !desktop && bytes.Equal(before, dc.Image().(*image.RGBA).Pix) {
			t.Fatal("scroll did not change the CPU canvas")
		}
		scroll(-1)
		if _, y := view.ScrollOffset(); y != 0 {
			t.Fatal("viewport did not return to the top")
		}
		if !desktop && !bytes.Equal(before, dc.Image().(*image.RGBA).Pix) {
			t.Fatal("scrolling back left stale pixels on the CPU canvas")
		}
	}
}

// TestRenderContentNotBlankAndFitsWidth verifies the showcase grid renders
// offscreen for both themes, is not blank, and that no widget's laid-out bounds
// escape the content column at the narrow 420px width.
func TestRenderContentNotBlankAndFitsWidth(t *testing.T) {
	// The gg/gpu accelerator leaves the offscreen buffer blank; shut it down so
	// the PNG path rasterizes on the CPU (see the alias rule in AGENTS.md).
	gg.CloseAccelerator()

	themes := []struct {
		name  string
		theme *tasteful.Theme
	}{
		{"light", tasteful.New()},
		{"dark", tasteful.NewDark()},
		// A scaled, squared theme mirrors the Omarchy integration render
		// (base text size 16 -> TextScale 16/12, Hyprland rounding 0). It must
		// still fit the 420px column so no chip, button or field clips its
		// now-larger text behind a fixed panel edge.
		{"scaled", scaledForCheck()},
	}

	for _, tc := range themes {
		t.Run(tc.name, func(t *testing.T) {
			img := renderContent(tc.theme, narrowContentWidth)
			if img == nil {
				t.Fatal("renderContent returned a nil image")
			}
			if got := img.Bounds().Dx(); got < 2 {
				t.Fatalf("narrow render width = %d, want a rendered grid", got)
			}
			if !hasNonBackground(img, tc.theme.Colors.Background) {
				t.Fatal("rendered full grid is blank (only the background is present)")
			}

			// Lay the narrow column out and walk the tree asserting bounds.
			col := primitives.Box(content(tc.theme, false)).Width(narrowContentWidth)
			ctx := widget.NewContext()
			col.Layout(ctx, geometry.Loose(geometry.Sz(narrowContentWidth, 9000)))

			var fails []string
			var walk func(w widget.Widget, clipped bool, vw, vh float32, haveVP bool)
			walk = func(w widget.Widget, clipped bool, vw, vh float32, haveVP bool) {
				if b, ok := w.(interface{ Bounds() geometry.Rect }); ok {
					bb := b.Bounds()
					if clipped {
						// Content of a scroll view is unconstrained along the
						// scroll axis, so its bounds may grow past the viewport
						// and the column; the view clips it. It must still fit
						// on the cross axis, so a horizontal scroll area cannot
						// hide a too-tall item (and vice versa).
						if haveVP {
							overX := bb.Max.X > vw+0.5 || bb.Min.X < -0.5
							overY := bb.Max.Y > vh+0.5 || bb.Min.Y < -0.5
							if overX && overY {
								fails = append(fails, "scroll content exceeds the viewport on both axes")
							}
						}
						// Without a measurable viewport, treat it as a plain
						// viewport clip and exempt it (the historical behaviour).
					} else {
						if bb.Max.X > narrowContentWidth+0.5 {
							fails = append(fails, "right edge exceeds content width")
						}
						if bb.Min.X < -0.5 {
							fails = append(fails, "left edge is negative")
						}
					}
				}
				nextClipped, nvw, nvh, nhvp := clipped, vw, vh, haveVP
				if c, ok := w.(interface{ IsViewportClip() bool }); ok && c.IsViewportClip() {
					nextClipped = true
					if v, ok := w.(interface{ ViewportSize() geometry.Size }); ok {
						nvw, nvh = v.ViewportSize().Width, v.ViewportSize().Height
						nhvp = true
					}
				}
				for _, ch := range w.Children() {
					walk(ch, nextClipped, nvw, nvh, nhvp)
				}
			}
			walk(col, false, 0, 0, false)

			if len(fails) > 0 {
				t.Fatalf("widget bounds overflow the 420px content column: %v", fails)
			}
		})
	}
}

// hasNonBackground reports whether img has any pixel that differs from the
// background colour, i.e. whether anything was drawn.
func hasNonBackground(img *image.RGBA, bg widget.Color) bool {
	b := img.Bounds()
	bgR, bgG, bgB, bgA := float64(bg.R)*255, float64(bg.G)*255, float64(bg.B)*255, float64(bg.A)*255
	for y := b.Min.Y; y < b.Max.Y; y += 3 {
		for x := b.Min.X; x < b.Max.X; x += 3 {
			c := img.RGBAAt(x, y)
			if float64(c.R) != bgR || float64(c.G) != bgG || float64(c.B) != bgB || float64(c.A) != bgA {
				return true
			}
		}
	}
	return false
}

// scaledForCheck returns a dark theme with the Omarchy integration scaling: a
// 16px base text size (TextScale 16/12) and squared corners (rounding 0). It is
// dark so its light glyph pixels are plainly non-background in the blank check.
func scaledForCheck() *tasteful.Theme {
	t := tasteful.NewDark()
	t.TextScale = 16.0 / 12.0
	return t.WithRadii(tasteful.RadiiFromRounding(0))
}
