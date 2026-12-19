package component

import (
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

// CenterRow vertically centres the children of a horizontal box. The gogpu
// HBox places every child at the top of the row, even with
// [primitives.CrossAxisCenter], so mixed-height content (a label beside a
// button, a breadcrumb beside a title) would otherwise sit top-aligned.
//
//	component.CenterRow(primitives.HBox(label, primitives.Expanded(primitives.Box()), action).Gap(tasteful.SpaceS))
//
// The row keeps the box's sizing, padding, gap and Expanded children; only
// the children's vertical offsets change.
func CenterRow(box *primitives.BoxWidget) *CenterRowWidget {
	r := &CenterRowWidget{box: box}
	r.SetVisible(true)
	r.SetEnabled(true)
	return r
}

// CenterRowWidget is the [CenterRow] implementation.
type CenterRowWidget struct {
	widget.WidgetBase
	box *primitives.BoxWidget
}

// Layout lays the box out, then centres each child within the row's content
// height.
func (r *CenterRowWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := widget.LayoutChild(r.box, ctx, c)
	r.box.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	r.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	pad := r.box.Style().Padding
	inner := size.Height - pad.Vertical()
	for _, child := range r.box.Children() {
		b, ok := child.(interface {
			Bounds() geometry.Rect
			SetBounds(geometry.Rect)
		})
		if !ok {
			continue
		}
		cb := b.Bounds()
		y := pad.Top + (inner-cb.Height())/2
		b.SetBounds(geometry.NewRect(cb.Min.X, y, cb.Width(), cb.Height()))
	}
	return size
}

// Draw paints the box in this row's local space.
func (r *CenterRowWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !r.IsVisible() {
		return
	}
	canvas.PushTransform(r.Bounds().Min)
	widget.StampScreenOrigin(r.box, canvas)
	widget.DrawChild(r.box, ctx, canvas)
	canvas.PopTransform()
}

// Event forwards input to the box, translating pointer positions.
func (r *CenterRowWidget) Event(ctx widget.Context, e event.Event) bool {
	if !r.IsVisible() || !r.IsEnabled() {
		return false
	}
	local := e
	switch ev := e.(type) {
	case *event.MouseEvent:
		l := *ev
		l.Position = ev.Position.Sub(r.Bounds().Min)
		local = &l
	case *event.WheelEvent:
		l := *ev
		l.Position = ev.Position.Sub(r.Bounds().Min)
		local = &l
	}
	return r.box.Event(ctx, local)
}

// Children exposes the box for hit testing, focus and accessibility.
func (r *CenterRowWidget) Children() []widget.Widget { return []widget.Widget{r.box} }

var _ widget.Widget = (*CenterRowWidget)(nil)
