package component

import (
	"image"
	"testing"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"

	"github.com/laetho/tasteful"
)

// TestDrawerScrimIsThemeAware guards the audit fix: a dark theme must draw a
// clearly visible, stronger scrim over the covered content so it reads as
// behind the modal rather than live, while a light theme uses the theme
// Backdrop token.
func TestDrawerScrimIsThemeAware(t *testing.T) {
	light := Drawer(tasteful.New(), fixedBox(10, 10), DrawerPanel(fixedBox(10, 10)), DrawerOpen(true))
	if got, want := light.scrim().A, tasteful.Light().Backdrop.A; got != want {
		t.Fatalf("light scrim alpha = %v, want %v (theme Backdrop)", got, want)
	}

	dark := Drawer(tasteful.NewDark(), fixedBox(10, 10), DrawerPanel(fixedBox(10, 10)), DrawerOpen(true))
	got := dark.scrim().A
	tok := tasteful.Dark().Backdrop.A
	if got <= tok {
		t.Fatalf("dark scrim alpha = %v, want > %v (the weak token left content readable)", got, tok)
	}
	if got < 0.6 {
		t.Fatalf("dark scrim alpha = %v, want >= 0.6 so covered content clearly dims", got)
	}
	if got >= 1 {
		t.Fatalf("dark scrim alpha = %v, must stay translucent so the layout stays faintly visible", got)
	}
}

// maxLuminanceIn returns the peak relative luminance over an RGBA image in the
// given x/y pixel range (used to verify a scrim dims covered content).
func maxLuminanceIn(img *image.RGBA, x0, x1, y0, y1 int) float64 {
	b := img.Bounds()
	best := 0.0
	for y := y0; y < y1 && y < b.Max.Y; y++ {
		for x := x0; x < x1 && x < b.Max.X; x++ {
			r, g, bb, a := img.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			lum := 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(bb)
			lum /= 65535.0
			if lum > best {
				best = lum
			}
		}
	}
	return best
}

// TestDrawerDarkScrimDimsContent renders a dark drawer closed and open and
// verifies the covered content area is dimmed well below its un-scrimmed
// brightness (so it reads as behind the modal, not live).
func TestDrawerDarkScrimDimsContent(t *testing.T) {
	th := tasteful.NewDark()
	panel := primitives.Box(primitives.Text("Panel")).Padding(20).Background(th.Colors.Chrome)
	content := primitives.Box(primitives.Text("Content behind")).Padding(20).Width(400).Height(120).Background(th.Colors.Surface)

	// Sample the same content region in both states: the right-hand area that is
	// covered by the scrim when the panel (left 200px) is open.
	const (
		x0, x1, y0, y1 = 210, 380, 10, 50
	)

	closed := Drawer(th, content, DrawerPanel(panel), DrawerOpen(false), DrawerWidth(200))
	rc := offscreen.NewRenderer(400, 120, offscreen.WithTheme(th.AsTheme()))
	rc.Render(primitives.Expanded(closed))
	closedLum := maxLuminanceIn(rc.Image(), x0, x1, y0, y1)

	open := Drawer(th, content, DrawerPanel(panel), DrawerOpen(true), DrawerWidth(200))
	ro := offscreen.NewRenderer(400, 120, offscreen.WithTheme(th.AsTheme()))
	ro.Render(primitives.Expanded(open))
	openLum := maxLuminanceIn(ro.Image(), x0, x1, y0, y1)

	if closedLum <= 0 {
		t.Fatalf("closed render had no ink in the sampled region (luminance %v)", closedLum)
	}
	// The scrim is black at 0.65, so the covered content should drop to ~35% of
	// its un-scrimmed brightness; allow a little antialiasing slack.
	if openLum >= closedLum*0.7 {
		t.Fatalf("dark scrim did not clearly dim covered content: open %v vs closed %v (want < 70%%)", openLum, closedLum)
	}
}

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

// TestDialogSharesDrawerScrim: a Dialog's backdrop is the same theme-aware
// scrim as a Drawer's, so a dark dialog dims the content behind it as clearly.
func TestDialogSharesDrawerScrim(t *testing.T) {
	for _, theme := range []*tasteful.Theme{tasteful.New(), tasteful.NewDark()} {
		d := Dialog(theme)
		dr := Drawer(theme, fixedBox(10, 10), DrawerPanel(fixedBox(10, 10)), DrawerOpen(true))
		if got, want := modalScrim(d.theme), dr.scrim(); got != want {
			t.Fatalf("dark=%v: dialog scrim %v, drawer scrim %v", theme.IsDark(), got, want)
		}
	}
}
