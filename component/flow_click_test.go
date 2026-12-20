package component

import (
	"testing"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/primitives"

	"github.com/laetho/tasteful"
)

// TestFlowButtonsGetRealPointerClicks: a button inside a Flow that is not at
// the window origin receives a click through the window's real pointer path.
// The window hit-tests by screen bounds, which a container stamps on its
// children while drawing; without that a Flow's buttons never got clicks.
func TestFlowButtonsGetRealPointerClicks(t *testing.T) {
	th := tasteful.New()
	clicked := ""
	a := Button(th, button.TextOpt("Alpha"), button.OnClick(func() { clicked = "alpha" }))
	b := Button(th, button.TextOpt("Beta"), button.OnClick(func() { clicked = "beta" }))
	flow := Flow(FlowItems(a, b), FlowGap(12))
	root := primitives.VBox(primitives.Box().Height(40), primitives.HBox(primitives.Box().Width(30), flow)).Padding(20)
	app := pointerApp(t, root, 400, 300)
	// The hosted window lays out but does not draw; draw once offscreen so
	// containers stamp their children's screen origins, as a real frame does.
	renderImage(t, app.Window().Root(), th, 400, 300)
	sb := b.ScreenBounds()
	if sb.Min.X < 50 || sb.Min.Y < 60 {
		t.Fatalf("second button screen bounds %v: not offset by the surrounding layout", sb)
	}
	x, y := (sb.Min.X+sb.Max.X)/2, (sb.Min.Y+sb.Max.Y)/2
	sendPointer(app, pointerDown(x, y), pointerUp(x, y))
	if clicked != "beta" {
		t.Fatalf("clicked = %q, want beta", clicked)
	}
}
