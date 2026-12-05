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

	// dark indicates whether this theme uses a dark color scheme.
	dark bool
}

// New creates an Tasteful light theme.
func New() *Theme {
	return &Theme{Colors: Light()}
}

// NewDark creates an Tasteful dark theme.
func NewDark() *Theme {
	return &Theme{Colors: Dark(), dark: true}
}

// FromScheme creates a theme from an arbitrary color scheme.
//
// Use it to apply a palette that did not originate in this package, such as
// one derived from the desktop theme (see package omarchy). The dark flag
// controls mode-dependent behaviour such as the generic theme shadows.
func FromScheme(cs ColorScheme, dark bool) *Theme {
	return &Theme{Colors: cs, dark: dark}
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
		Typography: Typography(),
		Spacing:    theme.DefaultSpacing(),
		Shadows:    shadows,
		Radii:      Radii(),
		Extensions: make(map[string]any),
	}
}

// OnSurface returns the default text color for surface backgrounds.
//
// In Tasteful this is the primary text color, which provides the highest
// contrast on surfaces.
func (t *Theme) OnSurface() widget.Color {
	return t.Colors.Text
}
