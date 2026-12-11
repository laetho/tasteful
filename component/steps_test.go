package component_test

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/component"
)

// TestStepsRespectsNarrowWidth verifies the Steps indicator lays itself out at
// the available width (it does not demand its natural per-step width) and that,
// at a width where a step cell is narrower than the label, the label is
// truncated so nothing spills past the widget's right edge.
func TestStepsRespectsNarrowWidth(t *testing.T) {
	theme := tasteful.New()
	steps := component.Steps(theme,
		component.StepsItems("Details", "Review", "Deploy"),
		component.StepsActive(1),
	)

	const maxW float32 = 80
	if size := steps.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(maxW, 60))); size.Width > maxW+0.5 {
		t.Errorf("Steps width = %v, want <= %v", size.Width, maxW)
	}

	// Render into a canvas wider than the widget so a label spilling past the
	// right edge is detected.
	const leakW = 60
	container := primitives.Box(steps).Width(maxW).Height(48)
	r := offscreen.NewRenderer(int(maxW)+leakW, 48, offscreen.WithTheme(theme.AsTheme()))
	r.Render(container)
	img := r.Image()
	if img == nil {
		t.Fatal("nil image")
	}
	for y := 0; y < 48; y++ {
		for x := int(maxW); x < int(maxW)+leakW; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				t.Fatalf("Steps label/connector leaked past width %v at (%d,%d)", maxW, x, y)
			}
		}
	}
}
