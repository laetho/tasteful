package tasteful

import "github.com/gogpu/ui/theme"

// FontFamily is the typeface used by the Tasteful design language.
//
// Tasteful renders with the Assistant typeface at a 13px base size. The
// font must be registered with the gogpu/ui font registry under this name
// for it to resolve; otherwise the toolkit falls back to the system font.
const FontFamily = "Assistant"

// Typography returns the Tasteful type scale.
//
// It uses the Assistant typeface with a compact 13px body base, matching
// the design language. All sizes are logical pixels (sp).
func Typography() theme.Typography {
	base := theme.DefaultTypography()
	return base.WithFontFamily(FontFamily)
}

// BodySize is the base body font size used by the Tasteful design language.
const BodySize float32 = 13

// Type scale, following the design language.
const (
	// SizeEyebrow is the uppercase section label size.
	SizeEyebrow float32 = 10
	// SizeHint is the helper/hint text size.
	SizeHint float32 = 11
	// SizeSecondary is the secondary text size.
	SizeSecondary float32 = 12
	// SizeBody is the base body text size (the same as [BodySize]).
	SizeBody float32 = BodySize
	// SizeTitle is the size of card and section titles.
	SizeTitle float32 = 14
	// SizePanelTitle is the title size of side panels (buttons' large step).
	SizePanelTitle float32 = 16
	// SizeDialogTitle is the title size of modal dialogues.
	SizeDialogTitle float32 = 18
	// SizeHeading is the size of page-level headings.
	SizeHeading float32 = 20
	// SizePageTitle is the size of page-header titles. It is one step above
	// [SizeHeading] so a page title visually balances the trailing header
	// actions; pair it with a compact (small) action button.
	SizePageTitle float32 = 24
)

// EyebrowTracking is the letter spacing applied to eyebrow labels, in pixels.
const EyebrowTracking float32 = 0.4

// DisabledOpacity is the opacity applied to disabled controls, matching the
// 0.35-0.5 range used for compact UI.
const DisabledOpacity float32 = 0.4
