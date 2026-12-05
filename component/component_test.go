package component_test

import (
	"image"
	"testing"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"

	"github.com/laetho/tasteful/component"
	"github.com/laetho/tasteful/theme"
)

// isBlank reports whether the image is entirely transparent.
func isBlank(img *image.RGBA) bool {
	if img == nil {
		return true
	}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				return false
			}
		}
	}
	return true
}

func TestRenderButton(t *testing.T) {
	theme := tasteful.New()
	btn := component.Button(theme, button.TextOpt("Submit"), button.VariantOpt(button.Filled))
	r := offscreen.NewRenderer(200, 60, offscreen.WithTheme(theme.AsTheme()))
	r.Render(primitives.Box(btn))
	if isBlank(r.Image()) {
		t.Error("rendered button image is blank")
	}
}

func TestRenderButtonDark(t *testing.T) {
	theme := tasteful.NewDark()
	btn := component.Button(theme, button.TextOpt("Submit"), button.VariantOpt(button.Filled))
	r := offscreen.NewRenderer(200, 60, offscreen.WithTheme(theme.AsTheme()))
	r.Render(primitives.Box(btn))
	if isBlank(r.Image()) {
		t.Error("rendered dark button image is blank")
	}
}

func TestRenderCheckbox(t *testing.T) {
	theme := tasteful.New()
	chk := component.Checkbox(theme, checkbox.LabelOpt("Enabled"))
	r := offscreen.NewRenderer(200, 60, offscreen.WithTheme(theme.AsTheme()))
	r.Render(primitives.Box(chk))
	if isBlank(r.Image()) {
		t.Error("rendered checkbox image is blank")
	}
}

func TestRenderBadge(t *testing.T) {
	theme := tasteful.New()
	bdg := component.Badge(theme)
	bdg.SetCount(5)
	r := offscreen.NewRenderer(120, 60, offscreen.WithTheme(theme.AsTheme()))
	r.Render(primitives.Box(bdg))
	if isBlank(r.Image()) {
		t.Error("rendered badge image is blank")
	}
}

func TestRenderProgress(t *testing.T) {
	theme := tasteful.New()
	prg := component.Progress(theme)
	prg.SetValue(0.5)
	r := offscreen.NewRenderer(120, 120, offscreen.WithTheme(theme.AsTheme()))
	r.Render(primitives.Box(prg))
	if isBlank(r.Image()) {
		t.Error("rendered progress image is blank")
	}
}
