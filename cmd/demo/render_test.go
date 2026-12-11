//go:build !js

package main

import (
	"image"
	"testing"

	"github.com/gogpu/gg"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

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
			col := primitives.Box(content(tc.theme)).Width(narrowContentWidth)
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
