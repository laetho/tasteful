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
// Neutrals follow the Oxide design-system neutral scale; the accent is the
// Dramasearch light accent (#1F5F4A); the semantic status colours come from
// the Oxide green / yellow / red scales. Values were verified against the
// Oxide OKLCH tokens converted to sRGB.
func Light() ColorScheme {
	return ColorScheme{
		Background:     widget.Hex(0xFBFBF9),
		Surface:        widget.Hex(0xEEEEEE), // neutral-1100
		SurfaceVariant: widget.Hex(0xF7F7F7), // neutral-1200
		SurfaceHover:   widget.Hex(0xEEEEEE), // neutral-1100
		CardHover:      widget.Hex(0xE6E6E6), // neutral-1000

		Text:            widget.Hex(0x1B1B19),
		TextSecondary:   widget.Hex(0x6A6A63),
		Accent:          widget.Hex(0x1F5F4A),
		AccentStrong:    widget.Hex(0x174A3A),
		AccentText:      widget.Hex(0xFFFFFF),
		RowSelected:     widget.Hex(0xEAF2EE),
		RowSelectedText: widget.Hex(0x123B2E),

		Danger:       widget.Hex(0x97373B),                   // oxide red-500
		DangerBg:     widget.Hex(0xFFE8EA),                   // oxide red-1300
		DangerBorder: widget.RGBA(0.737, 0.286, 0.325, 0.60), // oxide red-600 @ 0.6

		InputBg:         widget.RGBA(0, 0, 0, 0.03),
		InputBorder:     widget.RGBA(0, 0, 0, 0.5),
		ControlBg:       widget.Hex(0xF7F7F7), // neutral-1200
		ModalBg:         widget.Hex(0xFDFDFD), // neutral-1300
		Chrome:          widget.Hex(0xFBFBF9),
		Backdrop:        widget.RGBA(0, 0, 0, 0.35),
		ThumbnailBorder: widget.RGBA(0, 0, 0, 0.15),
		Divider:         widget.Hex(0xE4E3DC),
		SwitchOff:       widget.RGBA(0, 0, 0, 0.32),
		SwitchThumb:     widget.Hex(0xFFFFFF),
		FramePurple:     widget.Hex(0x8F5CAD), // oxide purple-600
		FramePurpleSoft: widget.RGBA(0.561, 0.361, 0.678, 0.12),

		SyncOK:    widget.Hex(0x007455), // oxide green-500
		SyncBusy:  widget.Hex(0x9A6C00), // oxide yellow-600
		SyncError: widget.Hex(0x97373B), // oxide red-500
	}
}

// accentColor returns the default accent used by painter colour schemes when no
// Theme is supplied. Every painter fallback reads the accent through this single
// function so the no-theme defaults cannot drift from the base palette.
func accentColor() widget.Color { return Light().Accent }

// Dark returns the Tasteful dark color scheme.
//
// Neutrals follow the Oxide neutral scale; the accent is the Dramasearch dark
// accent (#8FD3B8) with its strong state on Oxide green-1100; the semantic
// status colours come from the Oxide green / yellow / red 800 steps so they
// read as glowing UI status on the near-black surfaces.
func Dark() ColorScheme {
	return ColorScheme{
		Background:     widget.Hex(0x0B0E12), // neutral-0
		Surface:        widget.Hex(0x1F2124), // neutral-200
		SurfaceVariant: widget.Hex(0x1F2124), // neutral-200
		SurfaceHover:   widget.Hex(0x303235), // neutral-300
		CardHover:      widget.Hex(0x303235), // neutral-300

		Text:            widget.Hex(0xDEDEDE), // neutral-900
		TextSecondary:   widget.Hex(0xA3A4A5), // neutral-700
		Accent:          widget.Hex(0x8FD3B8),
		AccentStrong:    widget.Hex(0xA3EFCB), // oxide green-1100
		AccentText:      widget.Hex(0x0B0E12),
		RowSelected:     widget.Hex(0x1C2621),
		RowSelectedText: widget.Hex(0xDEF5E9), // oxide green-1300

		Danger:       widget.Hex(0xFF6785),                 // oxide red-800
		DangerBg:     widget.RGBA(1.0, 0.404, 0.522, 0.12), // oxide red-800 @ 0.12
		DangerBorder: widget.RGBA(1.0, 0.404, 0.522, 0.40), // oxide red-800 @ 0.4

		InputBg:         widget.Hex(0x181A1D), // neutral-100
		InputBorder:     widget.Hex(0x818284), // neutral-600
		ControlBg:       widget.Hex(0x1F2124), // neutral-200
		ModalBg:         widget.Hex(0x131519), // neutral-50
		Chrome:          widget.Hex(0x131519), // neutral-50
		Backdrop:        widget.RGBA(0, 0, 0, 0.5),
		ThumbnailBorder: widget.RGBA(1, 1, 1, 0.2),
		Divider:         widget.Hex(0x303235), // neutral-300
		SwitchOff:       widget.Hex(0x131519), // neutral-50
		SwitchThumb:     widget.Hex(0xE3E3E8),
		FramePurple:     widget.Hex(0xC58AFF), // oxide purple-800
		FramePurpleSoft: widget.RGBA(0.773, 0.541, 1.0, 0.16),

		SyncOK:    widget.Hex(0x00D892), // oxide green-800
		SyncBusy:  widget.Hex(0xFEBB55), // oxide yellow-800
		SyncError: widget.Hex(0xFF6785), // oxide red-800
	}
}
