package component

import (
	"image"
	"testing"

	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"

	"github.com/laetho/tasteful"
)

// firstInkedColumn returns the first x inside a rendered field where text ink
// starts, skipping the border. It samples the fill near the top-right (away from
// text and border) and reports the first column with a different colour.
func firstInkedColumn(img *image.RGBA, y0, y1 int) int {
	fr, fg, fb, _ := img.At(img.Bounds().Dx()-30, 6).RGBA()
	for x := 3; x < img.Bounds().Dx()-30; x++ {
		for y := y0; y < y1; y++ {
			r, g, b, _ := img.At(x, y).RGBA()
			dr := int(r>>8) - int(fr>>8)
			dg := int(g>>8) - int(fg>>8)
			db := int(b>>8) - int(fb>>8)
			if dr*dr+dg*dg+db*db > 900 {
				return x
			}
		}
	}
	return -1
}

// TestSelectTextAlignsWithTextField verifies the Select trigger's value text
// starts at the same x as a TextField's text: both use the SpaceSM content
// inset, so a form's value column stays aligned field to field.
func TestSelectTextAlignsWithTextField(t *testing.T) {
	theme := tasteful.New()
	tf := TextField(theme, textfield.InitialValue("Drama-Auto"))
	sel := Select(theme,
		SelectWidth(280),
		SelectSelected("drama-auto"),
		SelectItems(SelectItem{Value: "drama-auto", Label: "Drama-Auto"}),
	)

	rtf := offscreen.NewRenderer(280, 60,
		offscreen.WithTheme(theme.AsTheme()),
		offscreen.WithBackground(theme.Colors.Background),
	)
	rtf.Render(primitives.Box(tf).Width(280))
	tfx := firstInkedColumn(rtf.Image(), 18, 42)

	rsel := offscreen.NewRenderer(280, 60,
		offscreen.WithTheme(theme.AsTheme()),
		offscreen.WithBackground(theme.Colors.Background),
	)
	rsel.Render(primitives.Box(sel).Width(280))
	selx := firstInkedColumn(rsel.Image(), 18, 42)

	if tfx < 0 || selx < 0 {
		t.Fatalf("could not measure text start (textfield=%d select=%d)", tfx, selx)
	}
	if tfx != selx {
		t.Fatalf("Select text starts at x=%d, TextField at x=%d; want equal insets", selx, tfx)
	}
}
