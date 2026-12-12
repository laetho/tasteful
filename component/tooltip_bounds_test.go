package component_test

import (
	"testing"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/component"
)

// TestTooltipHeaderButtonBounds reproduces the rail header case: a Tooltip is
// placed in an HBox after an Expanded spacer (the same measuring pass the rail
// header uses). The tooltip's trigger (a Button) must end up laid out and
// positioned inside the tooltip's bounds — non-zero and contained — otherwise
// the button silently renders with a zero/stale bounds rectangle.
func TestTooltipHeaderButtonBounds(t *testing.T) {
	th := tasteful.New()
	btn := component.Button(th, button.TextOpt("+"), button.VariantOpt(button.Filled), button.SizeOpt(button.Small))
	tt := component.Tooltip(th, popover.TriggerWidget(btn), popover.TooltipText("New chat"))

	row := primitives.HBox(
		primitives.Expanded(primitives.Box()),
		tt,
	).Gap(4).CrossAlign(primitives.CrossAxisCenter)

	row.Layout(widget.NewContext(), geometry.Tight(geometry.Sz(300, 40)))

	b := btn.Bounds()
	if b.Width() <= 0 || b.Height() <= 0 {
		t.Fatalf("tooltip-wrapped button has zero bounds: %v", b)
	}

	tb := tt.Bounds()
	if tb.Width() <= 0 || tb.Height() <= 0 {
		t.Fatalf("tooltip has zero bounds: %v", tb)
	}
	if b.Min.X < tb.Min.X || b.Min.Y < tb.Min.Y ||
		b.Min.X+b.Width() > tb.Min.X+tb.Width() || b.Min.Y+b.Height() > tb.Min.Y+tb.Height() {
		t.Fatalf("button bounds %v not inside tooltip bounds %v", b, tb)
	}
}
