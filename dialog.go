package tasteful

import (
	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// DialogPainter renders dialogs using the Tasteful design tokens.
//
// The dialog uses a surface background with a subtle border, a title in the
// text color, and accent-tinted action buttons. If Theme is nil,
// DialogPainter falls back to the default Tasteful palette.
type DialogPainter struct {
	Theme *Theme
}

// resolveColors returns the DialogColorScheme derived from the painter's Theme.
func (p DialogPainter) resolveColors() dialog.DialogColorScheme {
	if p.Theme == nil {
		return defaultDialogColors
	}
	c := p.Theme.Colors
	return dialog.DialogColorScheme{
		Backdrop: c.Backdrop,
		Surface:  c.ModalBg,
		Title:    c.Text,
		Content:  c.TextSecondary,
		Border:   c.Divider,
		Shadow:   c.Backdrop,
		ActionFg: c.Accent,
		ActionBg: c.Accent,
	}
}

// PaintDialog renders the dialog.
func (p DialogPainter) PaintDialog(canvas widget.Canvas, ps dialog.PaintState) {
	if ps.Bounds.IsEmpty() {
		return
	}

	hasScheme := ps.ColorScheme != (dialog.DialogColorScheme{})
	colors := ps.ColorScheme
	if !hasScheme {
		colors = p.resolveColors()
	}

	canvas.DrawRoundRect(ps.Bounds, colors.Surface, radiiOf(p.Theme).L)
	canvas.StrokeRoundRect(ps.Bounds, colors.Border, radiiOf(p.Theme).L, dialogBorderWidth)

	if ps.Title != "" {
		titleBounds := geometry.Rect{
			Min: geometry.Pt(ps.Bounds.Min.X+dialogPadding, ps.Bounds.Min.Y+dialogPadding),
			Max: geometry.Pt(ps.Bounds.Max.X-dialogPadding, ps.Bounds.Min.Y+dialogPadding+dialogTitleHeight),
		}
		canvas.DrawText(ps.Title, titleBounds, p.Theme.FontSize(dialogTitleFontSize), colors.Title, true, widget.TextAlignLeft)
	}

	p.paintActions(canvas, ps, colors)

	if ps.Focused {
		ringBounds := ps.Bounds.Expand(FocusRingOffset)
		canvas.StrokeRoundRect(ringBounds, colors.ActionFg.WithAlpha(OpacityFocusRing), radiiOf(p.Theme).L+FocusRingOffset, FocusRingWidth)
	}
}

// DialogActionDanger is a Tasteful extension of dialog.Action.Variant: an action
// drawn in the danger colour to mark a destructive choice (Delete, Discard).
// The gogpu/ui core dialog has no destructive variant, so the Tasteful painter
// recognises this value and colours only that action's label.
const DialogActionDanger uint8 = 200

// defaultDialogDangerColor is the danger label colour used when no theme is set.
var defaultDialogDangerColor = widget.Hex(0xDC2626)

// actionColor returns the label colour for a dialog action variant.
func (p DialogPainter) actionColor(variant uint8, fallback widget.Color) widget.Color {
	if variant != DialogActionDanger {
		return fallback
	}
	if p.Theme == nil {
		return defaultDialogDangerColor
	}
	return p.Theme.Colors.Danger
}

func (p DialogPainter) paintActions(canvas widget.Canvas, ps dialog.PaintState, colors dialog.DialogColorScheme) {
	if len(ps.Actions) == 0 {
		return
	}
	actionFg := colors.ActionFg

	if len(ps.ActionRects) == len(ps.Actions) {
		for i, action := range ps.Actions {
			canvas.DrawText(action.Label, ps.ActionRects[i], p.Theme.FontSize(dialogActionFontSize), p.actionColor(action.Variant, actionFg), false, widget.TextAlignCenter)
		}
		return
	}

	x := ps.Bounds.Max.X - dialogPadding
	y := ps.Bounds.Max.Y - dialogPadding - dialogActionHeight
	for i := len(ps.Actions) - 1; i >= 0; i-- {
		label := ps.Actions[i].Label
		btnWidth := float32(len(label))*dialogActionCharWidth + dialogActionPaddingX*2
		x -= btnWidth
		btnBounds := geometry.NewRect(x, y, btnWidth, dialogActionHeight)
		canvas.DrawText(label, btnBounds, p.Theme.FontSize(dialogActionFontSize), p.actionColor(ps.Actions[i].Variant, actionFg), false, widget.TextAlignCenter)
		x -= dialogActionSpacing
	}
}

// Tasteful dialog constants.
const (
	dialogBorderWidth     float32 = 1
	dialogPadding         float32 = SpaceL
	dialogTitleHeight     float32 = 28
	dialogTitleFontSize   float32 = SizeDialogTitle
	dialogActionHeight    float32 = 36
	dialogActionFontSize  float32 = SizeTitle
	dialogActionCharWidth float32 = 8
	dialogActionPaddingX  float32 = SpaceSM
	dialogActionSpacing   float32 = SpaceS
)

// defaultDialogColors holds the default Tasteful color scheme for dialogs.
var defaultDialogColors = dialog.DialogColorScheme{
	Backdrop: widget.RGBA(0, 0, 0, 0.5),
	Surface:  widget.Hex(0xFFFFFF),
	Title:    widget.Hex(0x1B1B1F),
	Content:  widget.Hex(0x5C5C5C),
	Border:   widget.RGBA(0, 0, 0, 0.12),
	Shadow:   widget.RGBA(0, 0, 0, 0.2),
	ActionFg: widget.Hex(0x6965DB),
	ActionBg: widget.Hex(0x6965DB),
}

// DialogPadding returns the internal dialog padding.
func (DialogPainter) DialogPadding() float32 { return dialogPadding }

// DialogTitleHeight returns the title text height.
func (DialogPainter) DialogTitleHeight() float32 { return dialogTitleHeight }

// DialogMaxWidth returns the default maximum width.
func (DialogPainter) DialogMaxWidth() float32 { return 480 }

// Compile-time checks.
var (
	_ dialog.Painter       = DialogPainter{}
	_ dialog.LayoutMetrics = DialogPainter{}
)
