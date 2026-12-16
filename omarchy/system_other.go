//go:build !linux

package omarchy

import (
	"context"
	"os"

	"github.com/laetho/tasteful"
)

// ThemeFromSystem returns the Tasteful default theme on platforms without the
// Omarchy desktop (web/wasm, macOS). On linux it additionally reads the live
// desktop signals; this build has no desktop, so only the palette (when
// configured via [WithoutPalette], else the Tasteful light theme) is applied.
// Options other than palette selection are accepted for API compatibility and
// ignored.
//
//	theme, err := omarchy.ThemeFromSystem()
func ThemeFromSystem(opts ...SystemOption) (*tasteful.Theme, error) {
	o := defaultSystemOptions()
	for _, opt := range opts {
		opt(&o)
	}
	return themeFromPalette(o, os.Getenv), nil
}

// Watch reports the Tasteful default theme to onChange once, then blocks until
// ctx is cancelled. On linux it also follows desktop changes; this build has no
// desktop to follow, so it reports a single theme for the lifetime of ctx.
//
// The caller owns the theme and must hop onChange to the UI thread if needed.
func Watch(ctx context.Context, onChange func(*tasteful.Theme), opts ...SystemOption) {
	o := defaultSystemOptions()
	for _, opt := range opts {
		opt(&o)
	}
	onChange(themeFromPalette(o, os.Getenv))
	<-ctx.Done()
}
