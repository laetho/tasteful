package omarchy

import (
	"github.com/laetho/tasteful"
)

// envLookup reads a single environment variable. Production uses [os.Getenv];
// tests inject a map so the watcher's desktop-signal resolution is hermetic and
// does not depend on the host's real environment.
type envLookup func(string) string

// SystemOption configures [ThemeFromSystem] and [Watch], letting an app opt out
// of a desktop signal it does not want (e.g. so it owns text sizing itself).
type SystemOption func(*systemOptions)

// systemOptions selects which desktop signals are read. Every signal is on by
// default; the Without* options turn one off.
type systemOptions struct {
	palette       bool
	radius        bool
	textScale     bool
	mono          bool
	reducedMotion bool
}

func defaultSystemOptions() systemOptions {
	return systemOptions{
		palette:       true,
		radius:        true,
		textScale:     true,
		mono:          true,
		reducedMotion: true,
	}
}

// WithoutPalette ignores the Omarchy colour palette and keeps the caller's
// default Tasteful palette (the light scheme).
func WithoutPalette() SystemOption { return func(o *systemOptions) { o.palette = false } }

// WithoutRadius ignores Hyprland's decoration:rounding, keeping the reference
// [tasteful.Radii] scale.
func WithoutRadius() SystemOption { return func(o *systemOptions) { o.radius = false } }

// WithoutTextScale ignores the shell's [font] base-size, keeping a TextScale
// of 1 (the reference type scale).
func WithoutTextScale() SystemOption { return func(o *systemOptions) { o.textScale = false } }

// WithoutReducedMotion ignores Hyprland's animations:enabled, so the theme
// keeps animation enabled even when the desktop has it off.
func WithoutReducedMotion() SystemOption { return func(o *systemOptions) { o.reducedMotion = false } }

// WithoutMono ignores the fontconfig monospace family, leaving
// [tasteful.Theme.Mono] at its "monospace" default.
func WithoutMono() SystemOption { return func(o *systemOptions) { o.mono = false } }

// systemSignal is the set of desktop signals one read of the system produces.
// Each field carries its own found flag because the signals come from separate
// sources (Hyprland, shell.toml, fontconfig) that may be absent independently.
type systemSignal struct {
	// rounding is Hyprland's decoration:rounding in logical pixels.
	rounding   float32
	roundingOK bool

	// baseSize is the shell's [font] base-size in pixels (12 by default).
	baseSize       float32
	textScaleFound bool

	// mono is the fontconfig monospace family name.
	mono      string
	monoFound bool

	// animationsEnabled is Hyprland's animations:enabled.
	animationsEnabled  bool
	reducedMotionFound bool
}

// themeFromPalette applies the active Omarchy palette (when present and
// enabled) onto a base theme, falling back to the Tasteful light theme. env
// resolves the theme directory so a test can point it at a sandbox.
func themeFromPalette(o systemOptions, env envLookup) *tasteful.Theme {
	theme := tasteful.New()
	if !o.palette {
		return theme
	}
	dir, err := discover(env)
	if err != nil {
		return theme
	}
	pal, err := Load(dir)
	if err != nil {
		return theme
	}
	return pal.Theme()
}
