package component

import (
	"testing"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/primitives"

	"github.com/laetho/tasteful"
)

// TestDrawerRoutesPointerAndDismisses drives the real window pointer path:
// a closed drawer is transparent, an open one routes presses inside the panel
// to the panel, swallows presses over covered content and dismisses on a
// scrim click.
func TestDrawerRoutesPointerAndDismisses(t *testing.T) {
	th := tasteful.New()
	var contentClicks, panelClicks, dismissed int
	content := func() *primitives.BoxWidget {
		return primitives.VBox(Button(th, button.TextOpt("Content"), button.OnClick(func() { contentClicks++ }))).PaddingLeft(400).PaddingTop(400)
	}
	panel := func() *primitives.BoxWidget {
		return primitives.VBox(Button(th, button.TextOpt("Panel"), button.OnClick(func() { panelClicks++ }))).Padding(20).Background(th.Colors.Chrome)
	}
	build := func(open bool) *DrawerWidget {
		return Drawer(th, content(), DrawerPanel(panel()), DrawerOpen(open), DrawerWidth(280), DrawerOnDismiss(func() { dismissed++ }))
	}
	click := func(d *DrawerWidget, x, y float32) {
		a := pointerApp(t, d, 900, 600)
		sendPointer(a, pointerDown(x, y), pointerUp(x, y))
	}

	closed := build(false)
	click(closed, 430, 420)
	if contentClicks != 1 || closed.IsOpen() || !closed.PanelBounds().IsEmpty() {
		t.Fatalf("closed drawer blocked content: clicks=%d", contentClicks)
	}

	open := build(true)
	pointerApp(t, open, 900, 600)
	if got := open.PanelBounds(); got.Min.X != 0 || got.Width() != 280 || got.Height() != 600 {
		t.Fatalf("panel bounds = %v", got)
	}
	click(open, 45, 35)
	if panelClicks != 1 || dismissed != 0 {
		t.Fatalf("panel press: panel=%d dismissed=%d", panelClicks, dismissed)
	}
	click(open, 430, 420)
	if contentClicks != 1 || dismissed != 1 {
		t.Fatalf("scrim press reached content or did not dismiss: content=%d dismissed=%d", contentClicks, dismissed)
	}
	if kids := open.Children(); len(kids) != 1 || kids[0] == open.content {
		t.Fatal("covered content is still reachable by hit-testing and focus traversal")
	}
	if contentClicks != 1 || dismissed != 1 {
		t.Fatalf("scrim press reached content or did not dismiss: content=%d dismissed=%d", contentClicks, dismissed)
	}

	right := Drawer(th, content(), DrawerPanel(panel()), DrawerOpen(true), DrawerSideOpt(DrawerRight), DrawerWidth(2000))
	pointerApp(t, right, 900, 600)
	if got := right.PanelBounds(); got.Max.X != 900 || got.Width() > 900*0.86+0.5 {
		t.Fatalf("right panel not capped against trailing edge: %v", got)
	}
}
