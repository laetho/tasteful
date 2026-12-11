package tasteful

import "github.com/gogpu/ui/theme"

// Radii returns the Tasteful corner radius scale.
//
// Values follow the design language: buttons and inputs use S (6), cards and
// list rows M (8), modals L (12), and pills are fully rounded. Chips, tags and
// badges are pills ([Radii().Full]) — a full radius clamps to the control's
// half-height. The scale is tuned slightly tighter than Material 3 to keep the
// compact desktop-app look.
func Radii() theme.RadiusScale {
	return theme.RadiusScale{
		None: 0,
		XS:   4,  // small controls, close buttons
		S:    6,  // buttons, inputs
		M:    8,  // cards, list rows
		L:    12, // modals, dialogs
		XL:   16, // sheets
		XXL:  24, // floating surfaces
		Full: 9999,
	}
}

// RadiiFromRounding builds a radius scale from a single base rounding value,
// following the Omarchy desktop rule: panels, dialogs, cards, buttons and
// inputs use the base, small elements (close buttons, small controls) cap at
// min(4, base), and pills and circles stay fully rounded ([Radii].Full). With
// rounding 0 every non-pill corner is sharp, matching Omarchy's default.
//
//	RadiiFromRounding(0)  // all sharp; pills stay rounded
//	RadiiFromRounding(8)  // cards/buttons 8, small controls 4, pills full
//
// The reference scale ([Radii]) keeps its wider S/M/L/XL/XXL steps; this
// constructor is for when the desktop supplies a single rounding value.
func RadiiFromRounding(base float32) theme.RadiusScale {
	if base < 0 {
		base = 0
	}
	small := min(4, base)
	return theme.RadiusScale{
		None: 0,
		XS:   small,
		S:    base,
		M:    base,
		L:    base,
		XL:   base,
		XXL:  base,
		Full: 9999,
	}
}

// radiiOf returns the radius scale of a theme, falling back to [Radii] (the
// defaults) when the theme is nil. Root painters use this so their corners
// follow the theme rather than the global scale.
func radiiOf(t *Theme) theme.RadiusScale {
	return t.Radii()
}
