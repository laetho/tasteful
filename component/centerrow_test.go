package component

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

func TestCenterRowCentresMixedHeights(t *testing.T) {
	short := primitives.Box().Width(20).Height(10)
	tall := primitives.Box().Width(20).Height(40)
	fill := primitives.Expanded(primitives.Box().Height(6))
	row := CenterRow(primitives.HBox(short, fill, tall).Gap(4).PaddingXY(0, 2))
	size := row.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(200, 100)))
	if size.Height != 44 || size.Width != 200 {
		t.Fatalf("size = %v, want 200x44", size)
	}
	for _, c := range []struct {
		w    widget.Widget
		want float32
	}{{short, 17}, {tall, 2}, {fill, 19}} {
		if got := c.w.(interface{ Bounds() geometry.Rect }).Bounds().Min.Y; got != c.want {
			t.Fatalf("child y = %v, want %v", got, c.want)
		}
	}
}
