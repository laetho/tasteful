package tasteful

// ShadowSpec describes a drop shadow's offset and blur, in logical pixels.
// It is the Go mirror of the elevation tokens in cues/tokens.cue. Shadow
// colours are theme colours and belong to the colour schemes, not here.
type ShadowSpec struct {
	OffsetX float32
	OffsetY float32
	Blur    float32
}

// Elevation tokens describe the drop shadows used by floating surfaces so they
// share one depth language.
//
// The app-wide shadow stack is configured in the theme
// (theme.DefaultShadowsLight / theme.DefaultShadowsDark); these steps capture
// the per-surface overrides that painters draw directly. [ElevationOverlay]
// is the shadow for floating overlays — popovers and menus both draw their
// surface offset down one and right two, and declare a 4px blur on the shadow
// colour (the renderer draws it as a hard offset rect, so blur is nominal).
var (
	ElevationOverlay = ShadowSpec{OffsetX: 1, OffsetY: 2, Blur: 4}
)
