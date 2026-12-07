package component

import (
	"testing"

	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// TestSpinnerAnimates verifies the spinner self-schedules continuous frames:
// it implements widget.AnimationTicker, and TickAnimation marks its
// RepaintBoundary scene dirty and requests the next animation frame.
func TestSpinnerAnimates(t *testing.T) {
	spinner := Spinner(tasteful.New())
	if _, ok := spinner.(widget.AnimationTicker); !ok {
		t.Fatal("spinner must implement widget.AnimationTicker")
	}
	sw, ok := spinner.(*spinnerWidget)
	if !ok {
		t.Fatal("Spinner did not return a *spinnerWidget")
	}
	if !sw.IsRepaintBoundary() {
		t.Fatal("spinner must be a RepaintBoundary so its per-frame dirty state stays local")
	}

	ctx := widget.NewContext()
	scheduled := false
	ctx.SetOnScheduleAnimation(func() { scheduled = true })

	// Simulate the boundary having been recorded (clean) on a prior frame.
	sw.ClearSceneDirty()
	if sw.IsSceneDirty() {
		t.Fatal("spinner should be clean after ClearSceneDirty")
	}

	sw.TickAnimation(ctx)

	if !sw.IsSceneDirty() {
		t.Fatal("TickAnimation did not mark the spinner's scene dirty")
	}
	if !scheduled {
		t.Fatal("TickAnimation did not schedule the next animation frame")
	}
}
