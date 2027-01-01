package component

import (
	"image"
	"testing"

	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// --- test doubles ---

// overlayRecorder captures the pushed overlay and its dismiss callback.
type overlayRecorder struct {
	pushed    widget.Widget
	onDismiss func()
	removed   widget.Widget
}

func (m *overlayRecorder) PushOverlay(w widget.Widget, onDismiss func()) {
	m.pushed = w
	m.onDismiss = onDismiss
}
func (m *overlayRecorder) PopOverlay()                   {}
func (m *overlayRecorder) RemoveOverlay(w widget.Widget) { m.removed = w }

// mockContent is a leaf widget that reports a fixed natural height and records
// whether it was laid out and drawn.
type mockContent struct {
	widget.WidgetBase
	height  float32
	laidOut bool
	drawn   bool
}

func (c *mockContent) Layout(_ widget.Context, cons geometry.Constraints) geometry.Size {
	c.laidOut = true
	return cons.Constrain(geometry.Sz(200, c.height))
}
func (c *mockContent) Draw(_ widget.Context, _ widget.Canvas)     { c.drawn = true }
func (c *mockContent) Event(_ widget.Context, _ event.Event) bool { return false }

// recordingCanvas records draw calls for assertions.
type recordingCanvas struct {
	drawRects        []geometry.Rect
	drawRoundRects   []geometry.Rect
	strokeRoundRects []geometry.Rect
	drawTexts        []string
}

func (c *recordingCanvas) Clear(_ widget.Color) {}
func (c *recordingCanvas) DrawRect(r geometry.Rect, _ widget.Color) {
	c.drawRects = append(c.drawRects, r)
}
func (c *recordingCanvas) FillRectDirect(_ geometry.Rect, _ widget.Color)        {}
func (c *recordingCanvas) StrokeRect(_ geometry.Rect, _ widget.Color, _ float32) {}
func (c *recordingCanvas) DrawRoundRect(r geometry.Rect, _ widget.Color, _ float32) {
	c.drawRoundRects = append(c.drawRoundRects, r)
}
func (c *recordingCanvas) StrokeRoundRect(_ geometry.Rect, _ widget.Color, _ float32, _ float32) {
	// ignore
}
func (c *recordingCanvas) DrawCircle(_ geometry.Point, _ float32, _ widget.Color)              {}
func (c *recordingCanvas) StrokeCircle(_ geometry.Point, _ float32, _ widget.Color, _ float32) {}
func (c *recordingCanvas) StrokeArc(_ geometry.Point, _ float32, _, _ float64, _ widget.Color, _ float32) {
}
func (c *recordingCanvas) DrawLine(_, _ geometry.Point, _ widget.Color, _ float32) {}
func (c *recordingCanvas) DrawText(text string, _ geometry.Rect, _ float32, _ widget.Color, _ bool, _ widget.TextAlign) {
	c.drawTexts = append(c.drawTexts, text)
}
func (c *recordingCanvas) MeasureText(text string, fontSize float32, _ bool) float32 {
	return float32(len([]rune(text))) * fontSize * 0.5
}
func (c *recordingCanvas) DrawImage(_ image.Image, _ geometry.Point)    {}
func (c *recordingCanvas) PushClip(_ geometry.Rect)                     {}
func (c *recordingCanvas) PushClipRoundRect(_ geometry.Rect, _ float32) {}
func (c *recordingCanvas) PopClip()                                     {}
func (c *recordingCanvas) PushTransform(_ geometry.Point)               {}
func (c *recordingCanvas) PopTransform()                                {}
func (c *recordingCanvas) TransformOffset() geometry.Point              { return geometry.Point{} }
func (c *recordingCanvas) ScreenOriginBase() geometry.Point             { return geometry.Point{} }
func (c *recordingCanvas) ClipBounds() geometry.Rect                    { return geometry.NewRect(0, 0, 10000, 10000) }
func (c *recordingCanvas) ReplayScene(_ widget.SceneCache)              {}

// newDialogTestContext builds a context with a 800x600 window and an overlay
// recorder, and returns the recorder.
func newDialogTestContext(window geometry.Size) (widget.Context, *overlayRecorder) {
	ctx := widget.NewContext()
	ctx.SetWindowSize(window)
	om := &overlayRecorder{}
	ctx.SetOverlayManager(om)
	return ctx, om
}

// frame draws a dialog surface once: layout to fill the window, then draw.
func frameDialogSurface(t *testing.T, surface widget.Widget, ctx widget.Context) *recordingCanvas {
	t.Helper()
	size := surface.Layout(ctx, geometry.Tight(ctx.WindowSize()))
	if setter, ok := surface.(interface{ SetBounds(geometry.Rect) }); ok {
		setter.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	}
	canvas := &recordingCanvas{}
	surface.Draw(ctx, canvas)
	return canvas
}

// --- tests ---

func TestDialog_GrowsToMeasuredContentHeight(t *testing.T) {
	content := &mockContent{height: 96}
	dlg := Dialog(tasteful.New(),
		DialogTitle("Approve action?"),
		DialogContent(content),
		DialogActions(dialog.Action{Label: "Allow", Variant: dialog.VariantFilled}),
	)

	// The dialog grows to fit the measured content.
	ctx := widget.NewContext()
	ctx.SetWindowSize(geometry.Sz(800, 600))
	bounds := dlg.computeBounds(ctx, geometry.Sz(800, 600))

	titleArea := dialogPadding + dialogTitleHeight   // 52
	actionArea := dialogPadding + dialogActionHeight // 60
	contentArea := content.height + 2*dialogPadding  // 96 + 48
	want := titleArea + actionArea + contentArea
	if bounds.Height() < want {
		t.Errorf("dialog height = %.0f, want >= %.0f (content measured)", bounds.Height(), want)
	}

	// The content is measured during sizing.
	if !content.laidOut {
		t.Error("content was not measured when computing dialog bounds")
	}

	// Showing pushes an overlay; framing and drawing lays the content out and
	// draws it inside the content area.
	ctx2, om := newDialogTestContext(geometry.Sz(800, 600))
	dlg2 := Dialog(tasteful.New(),
		DialogTitle("Approve action?"),
		DialogContent(content),
		DialogActions(dialog.Action{Label: "Allow", Variant: dialog.VariantFilled}),
	)
	dlg2.Show(ctx2)
	if om.pushed == nil {
		t.Fatal("Show did not push an overlay")
	}
	surface, ok := om.pushed.(*dialogSurface)
	if !ok {
		t.Fatalf("pushed overlay is %T, want *dialogSurface", om.pushed)
	}
	frameDialogSurface(t, surface, ctx2)

	if !content.drawn {
		t.Error("content was not drawn")
	}
	if !content.laidOut {
		t.Error("content was not laid out when drawing")
	}
	// The content area is non-empty.
	contentBounds := dlg2.dialogContentBounds(bounds)
	if contentBounds.Height() <= 0 {
		t.Errorf("content area height = %.0f, want > 0", contentBounds.Height())
	}
}

func TestDialog_ParagraphContentLaidOutAndDrawn(t *testing.T) {
	// A real multi-line Paragraph: every line is measured and drawn, and the
	// dialog grows to fit all of them.
	paragraph := Paragraph(tasteful.New(), "Run command:\n\nls -la\n\nThis runs outside the project sandbox. Allow it?")

	dlg := Dialog(tasteful.New(),
		DialogTitle("Run a command?"),
		DialogContent(paragraph),
		DialogActions(dialog.Action{Label: "Allow", Variant: dialog.VariantFilled}),
	)

	ctx, om := newDialogTestContext(geometry.Sz(800, 600))
	dlg.Show(ctx)
	surface := om.pushed.(*dialogSurface)
	canvas := frameDialogSurface(t, surface, ctx)

	// The paragraph was laid out to a non-zero size (it has several lines).
	bounds := dlg.computeBounds(ctx, geometry.Sz(800, 600))
	if bounds.Height() <= dialogMinHeight {
		t.Errorf("dialog height = %.0f, expected it to grow beyond the 120px floor for multi-line content", bounds.Height())
	}

	// Every wrapped line is drawn with DrawText.
	lines := 0
	for _, text := range canvas.drawTexts {
		if text == "" {
			continue
		}
		lines++
	}
	if lines < 4 {
		t.Errorf("drew %d text lines, want >= 4 for multi-line paragraph content", lines)
	}
}

func TestDialog_LongContentScrollsWithinWindow(t *testing.T) {
	content := &mockContent{height: 100000}
	dlg := Dialog(tasteful.New(),
		DialogTitle("Approve"),
		DialogContent(content),
		DialogActions(dialog.Action{Label: "Allow", Variant: dialog.VariantFilled}),
	)

	ctx, om := newDialogTestContext(geometry.Sz(400, 300))
	dlg.Show(ctx)
	surface := om.pushed.(*dialogSurface)
	frameDialogSurface(t, surface, ctx)

	// The dialog height is capped to the window margin (0.9 * 300 = 270).
	bounds := dlg.computeBounds(ctx, geometry.Sz(400, 300))
	if bounds.Height() > 270 {
		t.Errorf("dialog height = %.0f, want capped to %.0f (window margin)", bounds.Height(), float32(270))
	}

	// Content is scrollable within the capped dialog.
	area, ok := dlg.contentArea.(*ScrollAreaWidget)
	if !ok {
		t.Fatalf("contentArea is %T, want *ScrollAreaWidget", dlg.contentArea)
	}
	if area.MaxOffset() <= 0 {
		t.Errorf("scroll offset = %.0f, want > 0 for content taller than the dialog", area.MaxOffset())
	}

	// A wheel over the content scrolls it (the surface forwards to the area).
	contentBounds := dlg.dialogContentBounds(bounds)
	start := area.cfg.offset.Get()
	wheel := event.NewWheelEvent(geometry.Pt(0, 40), contentBounds.Min.Add(geometry.Pt(20, 20)), contentBounds.Min.Add(geometry.Pt(20, 20)), event.ModNone)
	if !surface.Event(ctx, wheel) {
		t.Error("wheel should be consumed by the modal dialog")
	}
	if area.cfg.offset.Get() <= start {
		t.Errorf("content did not scroll: offset %v -> %v", start, area.cfg.offset.Get())
	}
}

func TestDialog_EnterActivatesDefaultActionNotLast(t *testing.T) {
	// Initial focus lands on the action marked Default, not the last action.
	// Enter on a freshly shown dialog activates it (safe default).
	denied := false
	allowed := false
	closed := false
	dlg := Dialog(tasteful.New(),
		DialogTitle("Run a command?"),
		DialogContent(&mockContent{height: 40}),
		DialogActions(
			dialog.Action{Label: "Deny", Default: true, OnClick: func() { denied = true }},
			dialog.Action{Label: "Allow", Variant: dialog.VariantFilled, OnClick: func() { allowed = true }},
		),
		DialogOnClose(func() { closed = true }),
	)
	ctx, om := newDialogTestContext(geometry.Sz(800, 600))
	dlg.Show(ctx)
	surface := om.pushed.(*dialogSurface)

	if !surface.Event(ctx, event.NewKeyEvent(event.KeyPress, event.KeyEnter, 0, event.ModNone)) {
		t.Error("Enter should be consumed")
	}
	if !closed {
		t.Error("Enter on the focused action should close the dialog")
	}
	if !denied {
		t.Error("Enter should activate the Default (Deny) action, not the last one")
	}
	if allowed {
		t.Error("the non-default (Allow) action must not fire on Enter")
	}
}

func TestDialog_CloseBehaviour(t *testing.T) {
	closed := false
	dlg := Dialog(tasteful.New(),
		DialogTitle("T"),
		DialogContent(&mockContent{height: 40}),
		DialogActions(dialog.Action{Label: "OK", Variant: dialog.VariantFilled}),
		DialogOnClose(func() { closed = true }),
	)
	ctx, om := newDialogTestContext(geometry.Sz(800, 600))

	dlg.Show(ctx)
	if !dlg.IsOpen() {
		t.Fatal("dialog should be open after Show")
	}
	if om.pushed == nil {
		t.Fatal("Show should push an overlay")
	}
	surface := om.pushed.(*dialogSurface)

	// Escape closes.
	if !surface.Event(ctx, event.NewKeyEvent(event.KeyPress, event.KeyEscape, 0, event.ModNone)) {
		t.Error("Escape should be consumed")
	}
	if dlg.IsOpen() {
		t.Error("dialog should be closed after Escape")
	}
	if !closed {
		t.Error("OnClose should fire after Escape")
	}
	if om.removed == nil {
		t.Error("Close should remove the overlay")
	}
}

func TestDialog_BackdropDismissAndAction(t *testing.T) {
	// A click outside the dialog surface dismisses (when dismissible).
	closed := false
	dlg := Dialog(tasteful.New(),
		DialogTitle("T"),
		DialogContent(&mockContent{height: 40}),
		DialogActions(dialog.Action{Label: "OK", Variant: dialog.VariantFilled}),
		DialogOnClose(func() { closed = true }),
	)
	ctx, om := newDialogTestContext(geometry.Sz(800, 600))
	dlg.Show(ctx)
	surface := om.pushed.(*dialogSurface)

	outside := event.NewMouseEvent(event.MousePress, event.ButtonLeft, 0, geometry.Pt(5, 5), geometry.Pt(5, 5), event.ModNone)
	if !surface.Event(ctx, outside) {
		t.Error("backdrop press should be consumed")
	}
	if !closed {
		t.Error("backdrop click should close a dismissible dialog")
	}

	// Escape/backdrop disabled via options.
	closed = false
	dlg2 := Dialog(tasteful.New(),
		DialogTitle("T"),
		DialogContent(&mockContent{height: 40}),
		DialogActions(dialog.Action{Label: "OK", Variant: dialog.VariantFilled}),
		DialogOnClose(func() { closed = true }),
		DialogDismissible(false),
		DialogEscapeToClose(false),
	)
	ctx2, om2 := newDialogTestContext(geometry.Sz(800, 600))
	dlg2.Show(ctx2)
	surface2 := om2.pushed.(*dialogSurface)
	_ = surface2.Event(ctx2, outside)
	_ = surface2.Event(ctx2, event.NewKeyEvent(event.KeyPress, event.KeyEscape, 0, event.ModNone))
	if closed {
		t.Error("dialog should not close when dismissible/esc disabled")
	}
}

func TestDialogActionRequiresPrimaryReleaseInside(t *testing.T) {
	ctx, om := newDialogTestContext(geometry.Sz(800, 600))
	calls := 0
	d := Dialog(tasteful.New(), DialogActions(
		dialog.Action{Label: "Cancel", Default: true},
		dialog.Action{Label: "Delete", Variant: tasteful.DialogActionDanger, OnClick: func() { calls++ }},
	))
	d.Show(ctx)
	frameDialogSurface(t, om.pushed, ctx)
	s := om.pushed.(*dialogSurface)
	deleteAt := s.actionRects[1].Center()
	cancelAt := s.actionRects[0].Center()
	s.Event(ctx, event.NewMouseEvent(event.MousePress, event.ButtonRight, event.ButtonStateRight, deleteAt, deleteAt, event.ModNone))
	s.Event(ctx, event.NewMouseEvent(event.MouseRelease, event.ButtonRight, 0, deleteAt, deleteAt, event.ModNone))
	s.Event(ctx, event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, deleteAt, deleteAt, event.ModNone))
	s.Event(ctx, event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, cancelAt, cancelAt, event.ModNone))
	s.Event(ctx, event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, deleteAt, deleteAt, event.ModNone))
	if calls != 0 || !d.IsOpen() {
		t.Fatal("secondary click, drag-away or press activated an action")
	}
	s.Event(ctx, event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, deleteAt, deleteAt, event.ModNone))
	if calls != 1 || d.IsOpen() {
		t.Fatal("primary release inside did not activate exactly once and close")
	}
}

func TestDialog_ActionButtonActivatesAndCloses(t *testing.T) {
	activated := false
	closed := false
	dlg := Dialog(tasteful.New(),
		DialogTitle("T"),
		DialogContent(&mockContent{height: 40}),
		DialogActions(
			dialog.Action{Label: "Deny", OnClick: func() { activated = true }},
			dialog.Action{Label: "Allow", Variant: dialog.VariantFilled, OnClick: func() {}},
		),
		DialogOnClose(func() { closed = true }),
	)
	ctx, om := newDialogTestContext(geometry.Sz(800, 600))
	dlg.Show(ctx)
	surface := om.pushed.(*dialogSurface)
	_ = om

	// Enter/Space activates the focused action (last action, "Allow").
	if !surface.Event(ctx, event.NewKeyEvent(event.KeyPress, event.KeyEnter, 0, event.ModNone)) {
		t.Error("Enter should be consumed")
	}
	if !closed {
		t.Error("activating an action should close the dialog")
	}
	if activated {
		t.Error("the non-focused action should not fire")
	}

	// Tab cycles focus to the first action, then Enter activates it.
	closed = false
	activated = false
	dlg2 := Dialog(tasteful.New(),
		DialogTitle("T"),
		DialogContent(&mockContent{height: 40}),
		DialogActions(
			dialog.Action{Label: "Deny", OnClick: func() { activated = true }},
			dialog.Action{Label: "Allow", Variant: dialog.VariantFilled, OnClick: func() {}},
		),
		DialogOnClose(func() { closed = true }),
	)
	ctx2, om2 := newDialogTestContext(geometry.Sz(800, 600))
	dlg2.Show(ctx2)
	surface2 := om2.pushed.(*dialogSurface)
	if !surface2.Event(ctx2, event.NewKeyEvent(event.KeyPress, event.KeyTab, 0, event.ModNone)) {
		t.Error("Tab should be consumed")
	}
	_ = surface2.Event(ctx2, event.NewKeyEvent(event.KeyPress, event.KeyEnter, 0, event.ModNone))
	if !activated {
		t.Error("Tab + Enter should activate the focused action")
	}
}
