package component

import (
	"testing"

	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

func TestSpinnerPausesOutsideViewport(t *testing.T) {
	s := Spinner(nil).(*spinnerWidget)
	offset := state.NewSignal[float32](0)
	view := ScrollView(nil, primitives.Box(primitives.Box().Height(150), s), scrollview.ScrollYSignal(offset))
	ctx := widget.NewContext()
	view.Layout(ctx, geometry.Tight(geometry.Sz(100, 100)))
	scheduled := false
	ctx.SetOnScheduleAnimation(func() { scheduled = true })
	for _, tc := range []struct {
		offset float32
		active bool
	}{{0, false}, {51, true}, {70, true}, {0, false}} {
		offset.Set(tc.offset)
		scheduled = false
		s.ClearSceneDirty()
		s.TickAnimation(ctx)
		if scheduled != tc.active || s.IsSceneDirty() != tc.active {
			t.Fatalf("scroll %v: scheduled=%v dirty=%v, want %v", tc.offset, scheduled, s.IsSceneDirty(), tc.active)
		}
	}
}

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
