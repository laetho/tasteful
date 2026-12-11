package tasteful

import "github.com/gogpu/ui/widget"

// ColorScheme holds the Tasteful design tokens as semantic color roles.
//
// Tasteful is a compact, desktop-app design language whose palette this package
// adopts. Its palette is a fixed set of named tokens (accent, surface,
// row-selected, danger, sync status, etc.) rather than a seed-derived
// scheme, so these roles map 1:1 to the CSS custom properties defined in
// the design language.
//
// Use [Light] and [Dark] to obtain the pre-configured schemes, or build a
// custom scheme by copying one and overriding fields.
type ColorScheme struct {
	// Background is the application canvas / window background.
	Background widget.Color
	// Surface is the default card / panel surface color.
	Surface widget.Color
	// SurfaceVariant is a subtle surface for controls and secondary panels.
	SurfaceVariant widget.Color
	// SurfaceHover is the hover state for rows and list items.
	SurfaceHover widget.Color
	// CardHover is the hover state for cards.
	CardHover widget.Color

	// Text is the primary text / icon color on surfaces.
	Text widget.Color
	// TextSecondary is the muted secondary text color.
	TextSecondary widget.Color

	// Accent is the primary brand color (violet).
	Accent widget.Color
	// AccentStrong is a darker/lighter accent used for emphasis and active states.
	AccentStrong widget.Color
	// AccentText is the foreground color rendered on top of Accent.
	AccentText widget.Color

	// RowSelected is the background of a selected row / tree item.
	RowSelected widget.Color
	// RowSelectedText is the foreground color of a selected row.
	RowSelectedText widget.Color

	// Danger is the error / destructive color.
	Danger widget.Color
	// DangerBg is a tinted background for danger surfaces.
	DangerBg widget.Color
	// DangerBorder is the border color for danger surfaces.
	DangerBorder widget.Color

	// InputBg is the background of text inputs.
	InputBg widget.Color
	// InputBorder is the border color of text inputs.
	InputBorder widget.Color
	// ControlBg is the background of interactive controls (segmented, etc.).
	ControlBg widget.Color

	// ModalBg is the background of modal dialogs.
	ModalBg widget.Color

	// Chrome is the background of application chrome — sidebars, rails and
	// window frames. It sits at the same depth as a modal surface rather than
	// a card, so panels read as part of the shell instead of content.
	Chrome widget.Color
	// Backdrop is the scrim color behind modals.
	Backdrop widget.Color

	// ThumbnailBorder is the border color of board thumbnails.
	ThumbnailBorder widget.Color
	// Divider is the color of thin separators.
	Divider widget.Color
	// SwitchOff is the track color of an off switch.
	SwitchOff widget.Color

	// SwitchThumb is the knob color of an off switch.
	SwitchThumb widget.Color

	// FramePurple is the accent used for slide framing handles.
	FramePurple widget.Color
	// FramePurpleSoft is a translucent version of FramePurple.
	FramePurpleSoft widget.Color

	// SyncOK is the color of a healthy sync status.
	SyncOK widget.Color
	// SyncBusy is the color of a busy / in-progress sync status.
	SyncBusy widget.Color
	// SyncError is the color of a failed sync status.
	SyncError widget.Color
}

// Light returns the Tasteful light color scheme.
//
// Values follow the light scheme of the design language.
func Light() ColorScheme {
	return ColorScheme{
		Background:     widget.Hex(0xFFFFFF),
		Surface:        widget.Hex(0xE6E6EF), // card-bg
		SurfaceVariant: widget.Hex(0xF4F4F8), // control-bg
		SurfaceHover:   widget.Hex(0xECECF4), // row-hover
		CardHover:      widget.Hex(0xD9D9E5), // card-hover

		Text:            widget.Hex(0x1B1B1F),
		TextSecondary:   widget.Hex(0x5C5C5C),
		Accent:          widget.Hex(0x6965DB),
		AccentStrong:    widget.Hex(0x5B57D1),
		AccentText:      widget.Hex(0xFFFFFF),
		RowSelected:     widget.Hex(0xD7D5FF),
		RowSelectedText: widget.Hex(0x030064),

		Danger:       widget.Hex(0xC92A2A),
		DangerBg:     widget.Hex(0xFFF0F0),
		DangerBorder: widget.RGBA(0.851, 0.545, 0.518, 0.9),

		InputBg:         widget.RGBA(0, 0, 0, 0.04),
		InputBorder:     widget.RGBA(0, 0, 0, 0.5),
		ControlBg:       widget.Hex(0xF4F4F8),
		ModalBg:         widget.Hex(0xFFFFFF),
		Chrome:          widget.Hex(0xFFFFFF),
		Backdrop:        widget.RGBA(0, 0, 0, 0.35),
		ThumbnailBorder: widget.RGBA(0, 0, 0, 0.15),
		Divider:         widget.RGBA(0, 0, 0, 0.13),
		SwitchOff:       widget.RGBA(0, 0, 0, 0.32),
		SwitchThumb:     widget.Hex(0xFFFFFF),
		FramePurple:     widget.Hex(0x7048E8),
		FramePurpleSoft: widget.RGBA(0.439, 0.282, 0.910, 0.12),

		SyncOK:    widget.Hex(0x2B8A3E),
		SyncBusy:  widget.Hex(0xB45309),
		SyncError: widget.Hex(0xC92A2A),
	}
}

// Dark returns the Tasteful dark color scheme.
//
// Values follow the dark scheme
// block in frontend/src/index.css. HSL values are converted to hex.
func Dark() ColorScheme {
	return ColorScheme{
		Background:     widget.Hex(0x121212),
		Surface:        widget.Hex(0x34333D), // hsl(245,9%,22%) card-bg
		SurfaceVariant: widget.Hex(0x34333D), // hsl(245,9%,22%) control-bg
		SurfaceHover:   widget.Hex(0x34333D), // hsl(245,9%,22%) row-hover
		CardHover:      widget.Hex(0x3F3E4C), // hsl(245,10%,27%) card-hover

		Text:            widget.Hex(0xE3E3E8),
		TextSecondary:   widget.Hex(0xB8B8B8),
		Accent:          widget.Hex(0xA8A5FF),
		AccentStrong:    widget.Hex(0xBEB9FF),
		AccentText:      widget.Hex(0x121212),
		RowSelected:     widget.Hex(0x48467A),
		RowSelectedText: widget.Hex(0xE0DFFF),

		Danger:       widget.Hex(0xFFA8A5),
		DangerBg:     widget.RGBA(1.0, 0.659, 0.647, 0.12),
		DangerBorder: widget.RGBA(1.0, 0.659, 0.647, 0.4),

		InputBg:         widget.Hex(0x1A1A1E), // hsl(240,8%,11%)
		InputBorder:     widget.RGBA(1, 1, 1, 0.5),
		ControlBg:       widget.Hex(0x34333D), // hsl(245,9%,22%)
		ModalBg:         widget.Hex(0x232329),
		Chrome:          widget.Hex(0x232329),
		Backdrop:        widget.RGBA(0, 0, 0, 0.5),
		ThumbnailBorder: widget.RGBA(1, 1, 1, 0.2),
		Divider:         widget.Hex(0x55545F), // tuned for ≥1.5:1 on Surface/Chrome
		SwitchOff:       widget.Hex(0x131316), // hsl(240,7%,8%)
		SwitchThumb:     widget.Hex(0xE3E3E8),
		FramePurple:     widget.Hex(0x9775FA),
		FramePurpleSoft: widget.RGBA(0.592, 0.459, 0.980, 0.16),

		SyncOK:    widget.Hex(0x2F9E44),
		SyncBusy:  widget.Hex(0xF59F00),
		SyncError: widget.Hex(0xE03131),
	}
}
