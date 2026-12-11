package tasteful

import (
	"github.com/gogpu/ui/theme"
	"github.com/gogpu/ui/widget"
)

// Theme provides the Tasteful design tokens as a gogpu/ui theme.
//
// Tasteful is a compact, desktop-app design language whose palette this package
// adopts. Its look is defined by a fixed token palette (violet accent,
// soft purple surfaces, subtle dividers) rather than a seed-derived scheme,
// so this theme maps those tokens directly onto the generic [theme.Theme]
// structure.
//
// Create a theme with [New] (light) or [NewDark] (dark):
//
//	t := tasteful.New()
//	primary := t.Colors.Accent
//
// Convert to the generic theme system for use with [app.WithTheme]:
//
//	uiApp := app.New(app.WithTheme(tasteful.New().AsTheme()))
type Theme struct {
	// Colors holds the Tasteful color scheme.
	Colors ColorScheme

	// TextScale scales every font size the painters and components use, so
	// layout and paint agree. It defaults to 1 (unscaled); a nil *Theme or a
	// TextScale <= 0 is treated the same as 1.
	TextScale float32

	// MonoFamily is the monospace typeface for code and terminal text. When
	// empty, [Theme.Mono] returns "monospace".
	MonoFamily string

	// Motion holds the animation timings and easing curves, and whether
	// animation is disabled. It defaults to [DefaultMotion]; see [Theme.Reduced].
	Motion Motion

	// radii holds the corner-radius scale. nil means [Radii], the defaults.
	radii *theme.RadiusScale

	// dark indicates whether this theme uses a dark color scheme.
	dark bool
}

// New creates an Tasteful light theme.
func New() *Theme {
	return &Theme{Colors: Light(), TextScale: 1, Motion: DefaultMotion()}
}

// NewDark creates an Tasteful dark theme.
func NewDark() *Theme {
	return &Theme{Colors: Dark(), TextScale: 1, Motion: DefaultMotion(), dark: true}
}

// FromScheme creates a theme from an arbitrary color scheme.
//
// Use it to apply a palette that did not originate in this package, such as
// one derived from the desktop theme (see package omarchy). The dark flag
// controls mode-dependent behaviour such as the generic theme shadows.
func FromScheme(cs ColorScheme, dark bool) *Theme {
	return &Theme{Colors: cs, TextScale: 1, Motion: DefaultMotion(), dark: dark}
}

// Radii returns the theme's corner-radius scale. A nil *Theme, or a theme
// without an explicit scale, returns [Radii] — the Tasteful defaults.
func (t *Theme) Radii() theme.RadiusScale {
	if t == nil || t.radii == nil {
		return Radii()
	}
	return *t.radii
}

// WithRadii returns a copy of the theme with an explicit radius scale, so a
// theme can follow the desktop's rounding without changing any other token.
func (t *Theme) WithRadii(r theme.RadiusScale) *Theme {
	cp := *t
	cp.radii = &r
	return &cp
}

// FontSize scales a design-token font size by the theme's [TextScale], so the
// type scale follows the desktop's text size. A nil *Theme or a TextScale <= 0
// returns the size unchanged (scale 1).
func (t *Theme) FontSize(size float32) float32 {
	scale := float32(1)
	if t != nil && t.TextScale > 0 {
		scale = t.TextScale
	}
	return size * scale
}

// Reduced reports whether animation is disabled for this theme. A nil *Theme is
// treated the same as a default theme (animation enabled).
func (t *Theme) Reduced() bool {
	if t == nil {
		return false
	}
	return t.Motion.Reduced
}

// Mono returns the monospace typeface the theme uses, defaulting to
// "monospace" when unset or when the theme is nil.
func (t *Theme) Mono() string {
	if t == nil || t.MonoFamily == "" {
		return "monospace"
	}
	return t.MonoFamily
}

// IsDark returns true if this theme uses a dark color scheme.
func (t *Theme) IsDark() bool {
	return t.dark
}

// AsTheme converts the Tasteful theme to a generic [theme.Theme] for use
// with the shared theme system (e.g. [app.WithTheme] or [app.App.SetTheme]).
//
// It maps Tasteful color roles onto the semantic [theme.ColorPalette]:
//
//	Accent        -> Primary
//	AccentStrong  -> PrimaryDark
//	RowSelected   -> Secondary
//	Background    -> Background
//	Surface       -> Surface
//	SurfaceVariant-> SurfaceVariant
//	Danger        -> Error
//	SyncBusy      -> Warning
//	SyncOK        -> Success
//	Text          -> OnSurface / OnBackground
func (t *Theme) AsTheme() *theme.Theme {
	c := t.Colors
	mode := theme.ModeLight
	name := "Tasteful"
	shadows := theme.DefaultShadowsLight()
	if t.dark {
		mode = theme.ModeDark
		name = "Tasteful Dark"
		shadows = theme.DefaultShadowsDark()
	}

	ty := Typography()
	ty = ty.Scale(t.textScale())

	return &theme.Theme{
		Name: name,
		Mode: mode,
		Colors: theme.ColorPalette{
			Primary:        c.Accent,
			PrimaryLight:   c.Accent,
			PrimaryDark:    c.AccentStrong,
			Secondary:      c.RowSelected,
			SecondaryLight: c.RowSelected,
			SecondaryDark:  c.RowSelectedText,
			Background:     c.Background,
			Surface:        c.Surface,
			SurfaceVariant: c.SurfaceVariant,
			Error:          c.Danger,
			Warning:        c.SyncBusy,
			Success:        c.SyncOK,
			Info:           c.Accent,
			OnPrimary:      c.AccentText,
			OnSecondary:    c.RowSelectedText,
			OnBackground:   c.Text,
			OnSurface:      c.Text,
			OnError:        c.AccentText,
			Divider:        c.Divider,
			Outline:        c.InputBorder,
			Shadow:         widget.RGBA(0, 0, 0, 0.20),
		},
		Typography: ty,
		Spacing:    theme.DefaultSpacing(),
		Shadows:    shadows,
		Radii:      t.Radii(),
		Extensions: make(map[string]any),
	}
}

// textScale returns the theme's TextScale, defaulting to 1 for a nil theme or
// a zero/negative TextScale.
func (t *Theme) textScale() float32 {
	if t == nil || t.TextScale <= 0 {
		return 1
	}
	return t.TextScale
}

// OnSurface returns the default text color for surface backgrounds.
//
// In Tasteful this is the primary text color, which provides the highest
// contrast on surfaces.
func (t *Theme) OnSurface() widget.Color {
	return t.Colors.Text
}
