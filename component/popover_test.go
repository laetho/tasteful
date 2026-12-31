package component

import (
	"testing"
	"time"

	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

func TestOverlayTriggerAfterScroll(t *testing.T) {
	for _, name := range []string{"popover", "tooltip"} {
		t.Run(name, func(t *testing.T) {
			ctx := widget.NewContext()
			ctx.SetWindowSize(geometry.Sz(800, 600))
			om := &popupOverlayRecorder{}
			ctx.SetOverlayManager(om)
			now := time.Now()
			ctx.SetNow(now)
			trigger := primitives.Text("Target")
			opts := []popover.Option{
				popover.TriggerWidget(trigger), popover.Gap(7),
				popover.PlacementOpt(popover.BottomStart),
				popover.Content(primitives.Text("Body")), popover.TooltipText("Hint"),
				popover.Delay(time.Second),
			}
			var w interface {
				widget.Widget
				SetBounds(geometry.Rect)
			}
			if name == "popover" {
				w = Popover(nil, opts...)
			} else {
				w = Tooltip(nil, opts...)
			}
			local := geometry.NewRect(17, 24, 80, 20)
			w.Layout(ctx, geometry.Tight(local.Size()))
			w.SetBounds(local)
			canvas := newTestCanvas()
			canvas.PushTransform(geometry.Pt(240, 280))
			widget.StampScreenOrigin(w, canvas)
			w.Draw(ctx, canvas)
			canvas.PushTransform(geometry.Pt(0, -120))
			widget.StampScreenOrigin(w, canvas)
			w.Draw(ctx, canvas)
			canvas.PopTransform()
			canvas.PopTransform()
			want := local.TranslateXY(240, 160)
			if trigger.Bounds() != local || trigger.ScreenBounds() != want {
				t.Fatalf("trigger local=%v screen=%v, want %v and %v", trigger.Bounds(), trigger.ScreenBounds(), local, want)
			}
			if tip, ok := w.(*TooltipWidget); ok {
				tip.Event(ctx, event.NewMouseEvent(event.MouseEnter, event.ButtonNone, 0, local.Center(), want.Center(), event.ModNone))
				if om.pushed != nil {
					t.Fatal("tooltip ignored hover delay")
				}
				ctx.SetNow(now.Add(time.Second))
				tip.TickAnimation(ctx)
			} else {
				w.Event(ctx, event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, local.Center(), want.Center(), event.ModNone))
			}
			if om.pushed == nil {
				t.Fatal("overlay did not open")
			}
			got := om.pushed.(interface{ Bounds() geometry.Rect }).Bounds().Min
			if got != geometry.Pt(want.Min.X, want.Max.Y+7) {
				t.Fatalf("overlay at %v, expected below %v with gap 7", got, want)
			}
		})
	}
}
