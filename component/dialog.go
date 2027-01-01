package component

import (
	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// Dialog is a modal dialog that sizes itself to its content, styled with the
// Tasteful design language.
//
// The content is measured with the dialog's content width (dialog width minus
// the two content paddings), so a multi-line Paragraph grows the dialog to fit
// every line. The height is capped to the window margin and, when the content
// is too tall, it scrolls inside a Tasteful ScrollArea rather than clipping.
//
// theme may be nil to use the default (light) Tasteful palette. The Tasteful
// DialogPainter is installed by default; a [DialogPainterOpt] in opts overrides
// it.
//
// The returned *[DialogWidget] mirrors the core dialog surface: Show pushes it
// as a modal overlay, Close removes it, and Escape, a backdrop click, the
// action buttons and OnClose all behave like the gogpu/ui dialog.
func Dialog(theme *tasteful.Theme, opts ...DialogOption) *DialogWidget {
	cfg := dialogConfig{
		dismissible: true,
		escToClose:  true,
		maxWidth:    dialogDefaultMaxWidth,
	}
	for _, o := range opts {
		o(&cfg)
	}
	painter := tasteful.DialogPainter{Theme: theme}

	// Wrap the content in a ScrollArea so tall content scrolls instead of
	// overflowing the dialog. The raw content is still measured directly so the
	// dialog can grow to its natural (uncapped) height first.
	w := &DialogWidget{cfg: cfg, theme: theme, painter: painter}
	if cfg.content != nil {
		w.contentArea = ScrollArea(theme, cfg.content)
	}
	w.SetEnabled(true)
	return w
}

// DialogWidget is a Tasteful modal dialog with content-based sizing.
//
// Unlike the gogpu/ui core dialog (which gives content a fixed 48px box and
// never calls its Layout — see the draft at
// /tmp/opencode/gogpu-ui-drafts/dialog-content-height-issue.md), this widget
// measures the content and grows to fit, with a ScrollArea when it is taller
// than the window.
type DialogWidget struct {
	widget.WidgetBase

	cfg     dialogConfig
	theme   *tasteful.Theme
	painter dialog.Painter
	visible bool
	surface *dialogSurface

	// contentArea wraps cfg.content in a ScrollArea for drawing; cfg.content is
	// measured directly for sizing.
	contentArea widget.Widget
}

// dialogConfig holds the resolved dialog options.
type dialogConfig struct {
	title       string
	content     widget.Widget
	actions     []dialog.Action
	dismissible bool
	escToClose  bool
	onClose     func()
	maxWidth    float32
	maxHeight   float32
	painter     dialog.Painter
}

// DialogOption configures a [Dialog].
type DialogOption func(*dialogConfig)

// DialogTitle sets the dialog's heading.
func DialogTitle(title string) DialogOption { return func(c *dialogConfig) { c.title = title } }

// DialogContent sets the widget shown between the title and the action buttons.
// It is measured and the dialog grows to fit it; when it is taller than the
// window it scrolls.
func DialogContent(content widget.Widget) DialogOption {
	return func(c *dialogConfig) { c.content = content }
}

// DialogActions sets the buttons at the bottom of the dialog, right-aligned in
// the order given. DialogAction uses the gogpu/ui Action value and its
// Variant* constants.
func DialogActions(actions ...dialog.Action) DialogOption {
	return func(c *dialogConfig) { c.actions = actions }
}

// DialogOnClose sets a callback invoked when the dialog closes for any reason
// (an action click, a backdrop click, Escape, or [DialogWidget.Close]).
func DialogOnClose(fn func()) DialogOption { return func(c *dialogConfig) { c.onClose = fn } }

// DialogDismissible controls whether a click on the backdrop closes the dialog
// (default true).
func DialogDismissible(v bool) DialogOption { return func(c *dialogConfig) { c.dismissible = v } }

// DialogEscapeToClose controls whether Escape closes the dialog (default true).
func DialogEscapeToClose(v bool) DialogOption { return func(c *dialogConfig) { c.escToClose = v } }

// DialogMaxWidth sets the maximum dialog width in logical pixels (default 480).
func DialogMaxWidth(v float32) DialogOption { return func(c *dialogConfig) { c.maxWidth = v } }

// DialogMaxHeight sets the maximum dialog height in logical pixels. Default 0
// (no limit; the dialog is constrained to the window margin).
func DialogMaxHeight(v float32) DialogOption { return func(c *dialogConfig) { c.maxHeight = v } }

// DialogPainterOpt overrides the default Tasteful painter.
func DialogPainterOpt(p dialog.Painter) DialogOption {
	return func(c *dialogConfig) { c.painter = p }
}

// IsOpen reports whether the dialog is currently shown as an overlay.
func (w *DialogWidget) IsOpen() bool { return w.visible }

// Show pushes the dialog as a modal overlay via the context's OverlayManager.
// If the dialog is already open, this is a no-op.
func (w *DialogWidget) Show(ctx widget.Context) {
	if w.visible {
		return
	}
	om := ctx.OverlayManager()
	if om == nil {
		return
	}
	widget.PlaySound(widget.SoundAlert)

	w.visible = true
	w.SetVisible(true)

	w.surface = newDialogSurface(w, ctx)
	om.PushOverlay(w.surface, func() { w.doClose(ctx) })
	w.SetNeedsRedraw(true)
}

// Close removes the dialog from the overlay stack and fires OnClose.
// If the dialog is not open, this is a no-op.
func (w *DialogWidget) Close(ctx widget.Context) { w.doClose(ctx) }

// doClose is the internal close implementation.
func (w *DialogWidget) doClose(ctx widget.Context) {
	if !w.visible {
		return
	}
	w.visible = false
	w.SetVisible(false)

	if w.surface != nil {
		prev := w.surface.previous
		if f := ctx.FocusedWidget(); f != nil && f != prev && w.surface.focusIndex < 0 {
			ctx.ReleaseFocus(f)
		}
		if prev != nil && ctx.FocusedWidget() == nil {
			ctx.RequestFocus(prev)
		}
		if om := ctx.OverlayManager(); om != nil {
			om.RemoveOverlay(w.surface)
		}
		w.surface = nil
	}
	if w.cfg.onClose != nil {
		w.cfg.onClose()
	}
	w.SetNeedsRedraw(true)
}

// Layout returns the dialog's preferred size. When shown as an overlay the
// surface is laid out by the overlay stack, so this only reports a nominal
// size (mirroring the core dialog's standalone layout).
func (w *DialogWidget) Layout(_ widget.Context, constraints geometry.Constraints) geometry.Size {
	if !w.visible {
		return geometry.Size{}
	}
	// A dialog in the overlay stack is sized by the overlay container, so here
	// we merely report the content-sized box without eating the layout pass.
	return constraints.Constrain(geometry.Sz(w.cfg.maxWidth, dialogMinHeight))
}

// Draw renders the dialog surface. When shown as an overlay the surface widget
// is drawn by the overlay stack, so this is a no-op.
func (w *DialogWidget) Draw(_ widget.Context, _ widget.Canvas) {}

// Event returns false; events are handled by the overlay surface.
func (w *DialogWidget) Event(_ widget.Context, _ event.Event) bool { return false }

// Children returns nil; the dialog's content is rendered via the overlay
// surface, not as a direct child.
func (w *DialogWidget) Children() []widget.Widget { return nil }

// resizePainter returns the painter used to draw, defaulting to the Tasteful
// painter when none was supplied via [DialogPainterOpt].
func (w *DialogWidget) resolvePainter() dialog.Painter {
	if w.cfg.painter != nil {
		return w.cfg.painter
	}
	return w.painter
}

// computeBounds measures the dialog around its content and centers it in the
// window.
func (w *DialogWidget) computeBounds(ctx widget.Context, windowSize geometry.Size) geometry.Rect {
	lm := dialogLayoutMetrics(w.resolvePainter())
	pad := lm.DialogPadding()

	maxW := w.cfg.maxWidth
	if maxW <= 0 {
		maxW = lm.DialogMaxWidth()
	}
	availW := windowSize.Width * dialogWindowMargin
	availH := windowSize.Height * dialogWindowMargin

	if maxW > availW {
		maxW = availW
	}
	if maxW < dialogMinWidth && availW >= dialogMinWidth {
		maxW = dialogMinWidth
	}

	// Measure the content at the dialog's content width (dialog width minus the
	// two horizontal paddings). Unbounded height so a Paragraph reports every
	// line.
	contentH := float32(0)
	if w.cfg.content != nil {
		contentWidth := maxW - 2*pad
		if contentWidth <= 0 {
			contentWidth = 100
		}
		measured := w.cfg.content.Layout(ctx, geometry.Loose(geometry.Sz(contentWidth, geometry.Infinity)))
		contentH = measured.Height
	}

	titleArea := pad + lm.DialogTitleHeight() // padding + title
	actionArea := pad + dialogActionHeight    // padding + buttons
	contentArea := contentH + 2*pad           // content + vertical padding

	dialogH := titleArea + actionArea + contentArea
	maxH := w.cfg.maxHeight
	if maxH <= 0 || maxH > availH {
		maxH = availH
	}
	if dialogH > maxH {
		dialogH = maxH
	}
	if dialogH < dialogMinHeight {
		dialogH = dialogMinHeight
	}

	x := (windowSize.Width - maxW) / 2
	y := (windowSize.Height - dialogH) / 2
	return geometry.NewRect(x, y, maxW, dialogH)
}

// dialogContentBounds returns the rectangle the content is drawn into: the
// dialog surface inset by the padding, between the title and action areas.
func (w *DialogWidget) dialogContentBounds(dialogBounds geometry.Rect) geometry.Rect {
	pad := dialogLayoutMetrics(w.resolvePainter()).DialogPadding()
	titleArea := pad + dialogLayoutMetrics(w.resolvePainter()).DialogTitleHeight()
	return geometry.Rect{
		Min: geometry.Pt(dialogBounds.Min.X+pad, dialogBounds.Min.Y+titleArea),
		Max: geometry.Pt(dialogBounds.Max.X-pad, dialogBounds.Max.Y-(pad+dialogActionHeight)),
	}
}

// dialogSurface is the overlay widget drawn on top of the normal widget tree.
// It fills the window, draws the backdrop and dialog surface, and handles the
// dialog's keyboard and mouse interaction (focus, actions, Escape, backdrop).
type dialogSurface struct {
	widget.WidgetBase
	dialog      *DialogWidget
	ctx         widget.Context
	focusIndex  int // index of the focused action button (-1 = none)
	previous    widget.Widget
	actionRects []geometry.Rect
	pressed     int
}

// newDialogSurface creates an overlay surface for the dialog.
func newDialogSurface(d *DialogWidget, ctx widget.Context) *dialogSurface {
	s := &dialogSurface{dialog: d, ctx: ctx, focusIndex: -1, pressed: -1, previous: ctx.FocusedWidget()}
	if d.contentArea != nil {
		s.AddChild(d.contentArea)
	}
	s.SetVisible(true)
	s.SetEnabled(true)

	// Initial focus goes to the default action; otherwise the last action.
	for i, a := range d.cfg.actions {
		if a.Default {
			s.focusIndex = i
		}
	}
	if s.focusIndex < 0 && len(d.cfg.actions) > 0 {
		s.focusIndex = len(d.cfg.actions) - 1
	}
	return s
}

// Layout fills the entire window.
func (s *dialogSurface) Layout(ctx widget.Context, constraints geometry.Constraints) geometry.Size {
	windowSize := ctx.WindowSize()
	size := constraints.Constrain(windowSize)
	s.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return size
}

// Draw renders the backdrop, dialog surface, and content.
func (s *dialogSurface) Draw(ctx widget.Context, canvas widget.Canvas) {
	if canvas == nil {
		return
	}
	d := s.dialog

	canvas.DrawRect(s.Bounds(), modalScrim(d.theme))

	windowSize := ctx.WindowSize()
	dialogBounds := d.computeBounds(ctx, windowSize)
	actionRects := computeActionRects(canvas, dialogBounds, d.cfg.actions)
	s.actionRects = actionRects

	d.resolvePainter().PaintDialog(canvas, dialog.PaintState{
		Title:       d.cfg.title,
		HasContent:  d.cfg.content != nil,
		Actions:     d.cfg.actions,
		Bounds:      dialogBounds,
		ActionRects: actionRects,
	})
	if s.focusIndex >= 0 && s.focusIndex < len(actionRects) {
		canvas.StrokeRoundRect(actionRects[s.focusIndex], colorsOf(d.theme).Accent, 5, tasteful.FocusRingWidth)
	}

	if d.cfg.content != nil {
		contentBounds := d.dialogContentBounds(dialogBounds)
		if area := d.contentArea; area != nil {
			size := widget.LayoutChild(area, ctx, geometry.Tight(contentBounds.Size()))
			if setter, ok := area.(interface{ SetBounds(geometry.Rect) }); ok {
				setter.SetBounds(geometry.FromPointSize(contentBounds.Min, size))
			}
			widget.DrawChild(area, ctx, canvas)
		}
	}
}

// Event handles input events. The dialog is modal and consumes all events to
// block interaction with the background.
func (s *dialogSurface) Event(ctx widget.Context, e event.Event) bool {
	switch ev := e.(type) {
	case *event.KeyEvent:
		return s.handleKeyEvent(ctx, ev)
	case *event.MouseEvent:
		return s.handleMouseEvent(ctx, ev)
	case *event.WheelEvent:
		return s.handleWheelEvent(ctx, ev)
	default:
		if s.focusIndex < 0 && s.dialog.contentArea != nil {
			s.dialog.contentArea.Event(ctx, e)
		}
		return true // modal: consume all
	}
}

// handleWheelEvent forwards scrolls over the content area to the content's
// ScrollArea so tall content can be scrolled within the dialog. The content
// translates the position into its own local space.
func (s *dialogSurface) handleWheelEvent(ctx widget.Context, e *event.WheelEvent) bool {
	d := s.dialog
	if d.cfg.content != nil && d.contentArea != nil {
		contentBounds := d.dialogContentBounds(d.computeBounds(ctx, ctx.WindowSize()))
		if contentBounds.Contains(e.Position) {
			_ = d.contentArea.Event(ctx, e)
		}
	}
	// Modal: consume the wheel even when it is not over the content.
	return true
}

func (s *dialogSurface) handleKeyEvent(ctx widget.Context, e *event.KeyEvent) bool {
	d := s.dialog
	if s.focusIndex < 0 && d.contentArea != nil && e.Key != event.KeyEscape && e.Key != event.KeyTab {
		d.contentArea.Event(ctx, e)
		return true
	}

	if e.KeyType != event.KeyPress && e.KeyType != event.KeyRepeat {
		return true // consume but ignore releases
	}

	switch e.Key {
	case event.KeyEscape:
		if d.cfg.escToClose {
			d.doClose(ctx)
		}
		return true
	case event.KeyTab:
		s.cycleFocus(ctx, e.IsShift())
		return true
	case event.KeyEnter, event.KeySpace:
		if s.focusIndex >= 0 && s.focusIndex < len(d.cfg.actions) {
			action := d.cfg.actions[s.focusIndex]
			if action.OnClick != nil {
				action.OnClick()
			}
			d.doClose(ctx)
		}
		return true
	default:
		return true // modal: consume all keys
	}
}

func (s *dialogSurface) handleMouseEvent(ctx widget.Context, e *event.MouseEvent) bool {
	d := s.dialog

	if e.MouseType == event.MouseRelease && e.Button == event.ButtonLeft && s.pressed >= 0 {
		i := s.pressed
		s.pressed = -1
		if i < len(s.actionRects) && s.actionRects[i].Contains(e.Position) {
			if fn := d.cfg.actions[i].OnClick; fn != nil {
				fn()
			}
			d.doClose(ctx)
		}
		return true
	}

	dialogBounds := d.computeBounds(ctx, ctx.WindowSize())
	if e.MouseType == event.MousePress && e.Button == event.ButtonLeft {
		s.pressed = -1
	}
	if d.contentArea != nil && d.dialogContentBounds(dialogBounds).Contains(e.Position) {
		if e.MouseType == event.MousePress && e.Button == event.ButtonLeft {
			s.focusIndex = -1
			s.SetNeedsRedraw(true)
		}
		d.contentArea.Event(ctx, e)
		return true
	}
	if e.MouseType != event.MousePress || e.Button != event.ButtonLeft {
		return true
	}

	if !dialogBounds.Contains(e.Position) {
		// Click on the backdrop.
		if d.cfg.dismissible {
			d.doClose(ctx)
		}
		return true
	}

	for i, r := range s.actionRects {
		if r.Contains(e.Position) {
			s.pressed = i
			break
		}
	}
	return true
}

func (s *dialogSurface) cycleFocus(ctx widget.Context, reverse bool) {
	var fields []widget.Widget
	var collect func(widget.Widget)
	collect = func(w widget.Widget) {
		if f, ok := w.(widget.Focusable); ok && f.IsFocusable() {
			fields = append(fields, w)
			return
		}
		for _, child := range w.Children() {
			collect(child)
		}
	}
	if s.dialog.cfg.content != nil {
		collect(s.dialog.cfg.content)
	}
	n := len(fields) + len(s.dialog.cfg.actions)
	if n == 0 {
		return
	}
	index := len(fields) + s.focusIndex
	if s.focusIndex < 0 {
		index = -1
		for i, field := range fields {
			if ctx.IsFocused(field) {
				index = i
				break
			}
		}
	}
	if reverse {
		if index < 0 {
			index = 0
		}
		index = (index + n - 1) % n
	} else {
		index = (index + 1) % n
	}
	if index < len(fields) {
		s.focusIndex = -1
		ctx.RequestFocus(fields[index])
	} else {
		s.focusIndex = index - len(fields)
		if f := ctx.FocusedWidget(); f != nil && f != s.previous {
			ctx.ReleaseFocus(f)
		}
	}
	s.SetNeedsRedraw(true)
	ctx.InvalidateRect(s.Bounds())
}

// Dismiss is called by the overlay stack when the overlay should close.
func (s *dialogSurface) Dismiss() { s.dialog.doClose(s.ctx) }

// Modal returns true; dialogs always block interaction with the background.
func (s *dialogSurface) Modal() bool { return true }

// computeActionRects lays out the action buttons right-to-left. When a canvas
// is available it uses MeasureText for accurate widths; otherwise it falls back
// to a character-count estimate (used for hit-testing).
func computeActionRects(canvas widget.Canvas, dialogBounds geometry.Rect, actions []dialog.Action) []geometry.Rect {
	if len(actions) == 0 {
		return nil
	}
	rects := make([]geometry.Rect, len(actions))
	x := dialogBounds.Max.X - dialogPadding
	y := dialogBounds.Max.Y - dialogPadding - dialogActionHeight

	for i := len(actions) - 1; i >= 0; i-- {
		textW := float32(len([]rune(actions[i].Label))) * dialogActionCharWidth
		if canvas != nil {
			textW = canvas.MeasureText(actions[i].Label, dialogActionFontSize, false)
		}
		btnWidth := textW + dialogActionPaddingX*2
		x -= btnWidth
		rects[i] = geometry.NewRect(x, y, btnWidth, dialogActionHeight)
		x -= dialogActionSpacing
	}
	return rects
}

// dialogLayoutMetrics returns the painter's spatial metrics, falling back to
// the defaults when the painter does not implement them.
func dialogLayoutMetrics(p dialog.Painter) dialog.LayoutMetrics {
	if lm, ok := p.(dialog.LayoutMetrics); ok {
		return lm
	}
	return tasteful.DialogPainter{}
}

// Tasteful dialog layout constants.
const (
	dialogWindowMargin            = 0.9 // dialog may occupy up to 90% of the window
	dialogDefaultMaxWidth float32 = 480 // matches tasteful.DialogPainter.DialogMaxWidth
	dialogMinWidth        float32 = 280
	dialogMinHeight       float32 = 120
	dialogPadding         float32 = 24 // tasteful.SpaceL
	dialogTitleHeight     float32 = 28
	dialogActionHeight    float32 = 36
	dialogActionFontSize  float32 = 14 // tasteful.SizeTitle
	dialogActionCharWidth float32 = 8
	dialogActionPaddingX  float32 = 12 // tasteful.SpaceSM
	dialogActionSpacing   float32 = 8  // tasteful.SpaceS
)

// Compile-time interface checks.
var (
	_ widget.Widget = (*DialogWidget)(nil)
	_ widget.Widget = (*dialogSurface)(nil)
)
