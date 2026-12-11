package tasteful

import (
	"github.com/gogpu/ui/core/progressbar"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// ProgressBarPainter renders linear progress bars using the Tasteful design
// tokens. The filled portion uses the accent violet; the track uses a subtle
// input border. If Theme is nil, ProgressBarPainter falls back to the default
// Tasteful palette.
type ProgressBarPainter struct {
	Theme *Theme
}

// resolveColors returns the ProgressBarColorScheme derived from the painter's Theme.
func (p ProgressBarPainter) resolveColors() progressbar.ProgressBarColorScheme {
	if p.Theme == nil {
		return defaultProgressBarColors
	}
	c := p.Theme.Colors
	return progressbar.ProgressBarColorScheme{
		Bar:           c.Accent,
		Track:         c.InputBorder,
		Label:         c.AccentText,
		DisabledBar:   c.Text.WithAlpha(OpacityDisabledFg),
		DisabledTrack: c.Text.WithAlpha(OpacityDisabledBg),
	}
}

// PaintProgressBar renders the linear progress bar.
func (p ProgressBarPainter) PaintProgressBar(canvas widget.Canvas, state progressbar.PaintState) {
	if state.Bounds.IsEmpty() {
		return
	}

	hasScheme := state.ColorScheme != (progressbar.ProgressBarColorScheme{})
	colors := state.ColorScheme
	if !hasScheme {
		colors = p.resolveColors()
	}

	barY := state.Bounds.Min.Y + (state.Bounds.Height()-state.BarHeight)/2
	barRect := geometry.NewRect(state.Bounds.Min.X, barY, state.Bounds.Width(), state.BarHeight)

	// Track.
	trackColor := colors.Track
	if state.Disabled {
		trackColor = colors.DisabledTrack
	}
	if state.Radius > 0 {
		canvas.DrawRoundRect(barRect, trackColor, state.Radius)
	} else {
		canvas.DrawRect(barRect, trackColor)
	}

	// Fill.
	fillWidth := barRect.Width() * float32(state.Value)
	if fillWidth > 0 {
		barColor := colors.Bar
		if state.Disabled {
			barColor = colors.DisabledBar
		}
		fillRect := geometry.NewRect(barRect.Min.X, barRect.Min.Y, fillWidth, barRect.Height())
		if state.Radius > 0 {
			canvas.PushClipRoundRect(barRect, state.Radius)
			canvas.DrawRoundRect(fillRect, barColor, state.Radius)
			canvas.PopClip()
		} else {
			canvas.DrawRect(fillRect, barColor)
		}
	}

	// Label.
	if state.ShowLabel && state.Label != "" {
		labelColor := colors.Label
		canvas.DrawText(state.Label, barRect, progressBarFontSize, labelColor, false, widget.TextAlignCenter)
	}
}

// defaultProgressBarColors holds the default Tasteful color scheme for progress bars.
var defaultProgressBarColors = progressbar.ProgressBarColorScheme{
	Bar:           widget.Hex(0x6965DB),
	Track:         widget.RGBA(0, 0, 0, 0.18),
	Label:         widget.Hex(0xFFFFFF),
	DisabledBar:   widget.RGBA(0.106, 0.106, 0.122, 0.38),
	DisabledTrack: widget.RGBA(0.106, 0.106, 0.122, 0.12),
}

// progressBarFontSize is the label font size.
const progressBarFontSize float32 = SizeSecondary

// Compile-time check.
var _ progressbar.Painter = ProgressBarPainter{}
