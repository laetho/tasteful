package tasteful

// Interaction-state opacity tokens.
//
// These are the alpha values applied on top of a base color with
// widget.Color.WithAlpha to render the interaction states: hover, pressed,
// selected, disabled and focus. Keeping them as named tokens means every
// component shares one set of state layers and the values stay consistent
// with the design language. Mirrors the opacity tokens in cues/tokens.cue.
const (
	OpacityHover      float32 = 0.08 // hover tint on controls and items
	OpacitySelected   float32 = 0.12 // selected background
	OpacityPressed    float32 = 0.16 // pressed background
	OpacityDisabledBg float32 = 0.12 // disabled control background
	OpacityDisabledFg float32 = 0.38 // disabled foreground / icon
	OpacityFocusRing  float32 = 0.70 // keyboard focus ring
	OpacityRowHover   float32 = 0.04 // faint hover on rows / list items
	OpacitySubtle     float32 = 0.06 // muted surface (disabled input bg, track)
	OpacityDivider    float32 = 0.12 // hairline divider / shadow tint
)
