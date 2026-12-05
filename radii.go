package tasteful

import "github.com/gogpu/ui/theme"

// Radii returns the Tasteful corner radius scale.
//
// Values follow the design language: buttons and inputs use ~6-7px, cards
// ~8-10px, modals 12px, and pills are fully rounded. The scale is tuned
// slightly tighter than Material 3 to keep the compact desktop-app look.
func Radii() theme.RadiusScale {
	return theme.RadiusScale{
		None: 0,
		XS:   4,  // chips, small controls
		S:    6,  // buttons, inputs
		M:    8,  // cards, list rows
		L:    12, // modals, dialogs
		XL:   16, // sheets
		XXL:  24, // floating surfaces
		Full: 9999,
	}
}
