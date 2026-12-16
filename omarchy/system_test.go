//go:build linux

package omarchy

import (
	"testing"

	"github.com/laetho/tasteful"
)

func TestParseShellBaseSize(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want float32
		ok   bool
	}{
		{"standard", "[font]\nbase-size = 12\n", 12, true},
		{"underscore alias", "[font]\nbase_size = 14\n", 14, true},
		{"quoted value", "[font]\nbase-size = \"13\"\n", 13, true},
		{"comment inline", "[font]\nbase-size = 16 # big\n", 16, true},
		{"not in font section", "[other]\nbase-size = 20\n", 0, false},
		{"section heading ignored", "[font]\n", 0, false},
		{"empty file", "", 0, false},
		{"zero rejected", "[font]\nbase-size = 0\n", 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseShellBaseSize(tc.in)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("parseShellBaseSize(%q) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
			}
		})
	}
}

// TestApplySystemRadius checks the rounding->radii mapping (min(4, base) for
// the small step, base everywhere else, pills untouched).
func TestApplySystemRadius(t *testing.T) {
	sig := systemSignal{rounding: 8, roundingOK: true}
	theme := applySystem(tasteful.New(), defaultSystemOptions(), sig)
	r := theme.Radii()
	if r.S != 8 || r.M != 8 || r.L != 8 || r.XS != 4 {
		t.Fatalf("RadiiFromRounding(8) = %+v, want S/M/L=8 XS=4", r)
	}
	if r.Full != tasteful.Radii().Full {
		t.Errorf("Full = %v, want unchanged %v", r.Full, tasteful.Radii().Full)
	}

	// Rounding 0 produces sharp corners but keeps pills rounded.
	sharp := applySystem(tasteful.New(), defaultSystemOptions(), systemSignal{rounding: 0, roundingOK: true})
	if rr := sharp.Radii(); rr.XS != 0 || rr.S != 0 || rr.M != 0 || rr.Full != tasteful.Radii().Full {
		t.Fatalf("RadiiFromRounding(0) = %+v", rr)
	}

	// No rounding signal leaves the default scale alone.
	def := applySystem(tasteful.New(), defaultSystemOptions(), systemSignal{})
	if def.Radii() != tasteful.Radii() {
		t.Errorf("default radii changed without a signal: %+v", def.Radii())
	}
}

// TestApplySystemTextScale checks the base-size/12 text scale derivation,
// rounded to 3 decimals.
func TestApplySystemTextScale(t *testing.T) {
	theme := applySystem(tasteful.New(), defaultSystemOptions(), systemSignal{baseSize: 16, textScaleFound: true})
	if theme.TextScale != 1.333 {
		t.Fatalf("TextScale = %v, want 1.333", theme.TextScale)
	}
	// Float accumulation in bytes, so compare with a small tolerance.
	if got, want := theme.FontSize(12), float32(12)*1.333; float64(got-want) > 0.001 || float64(want-got) > 0.001 {
		t.Errorf("FontSize(12) = %v, want %v", got, want)
	}

	// The reference size 12 maps to scale 1.
	ref := applySystem(tasteful.New(), defaultSystemOptions(), systemSignal{baseSize: 12, textScaleFound: true})
	if ref.TextScale != 1 {
		t.Errorf("base 12 TextScale = %v, want 1", ref.TextScale)
	}
}

func TestApplySystemSignals(t *testing.T) {
	// Mono family is applied when found.
	mono := applySystem(tasteful.New(), defaultSystemOptions(), systemSignal{mono: "JetBrains Mono", monoFound: true})
	if mono.MonoFamily != "JetBrains Mono" {
		t.Errorf("MonoFamily = %q", mono.MonoFamily)
	}

	// animations:enabled=false sets reduced motion; true leaves it enabled.
	rm := applySystem(tasteful.New(), defaultSystemOptions(), systemSignal{animationsEnabled: false, reducedMotionFound: true})
	if !rm.Reduced() {
		t.Error("animations off should set reduced motion")
	}
	ok := applySystem(tasteful.New(), defaultSystemOptions(), systemSignal{animationsEnabled: true, reducedMotionFound: true})
	if ok.Reduced() {
		t.Error("animations on should leave motion enabled")
	}
}

// TestSystemOptionsDisableSignals verifies each Without* option turns off only
// its own signal (the signal is simply ignored, so the default is kept).
func TestSystemOptionsDisableSignals(t *testing.T) {
	sig := systemSignal{
		rounding:           8,
		roundingOK:         true,
		baseSize:           16,
		textScaleFound:     true,
		mono:               "JetBrains Mono",
		monoFound:          true,
		animationsEnabled:  false,
		reducedMotionFound: true,
	}

	noRadius := defaultSystemOptions()
	noRadius.radius = false
	theme := applySystem(tasteful.New(), noRadius, sig)
	if theme.Radii() != tasteful.Radii() {
		t.Errorf("WithoutRadius should keep default radii, got %+v", theme.Radii())
	}

	noText := defaultSystemOptions()
	noText.textScale = false
	theme = applySystem(tasteful.New(), noText, sig)
	if theme.TextScale != 1 {
		t.Errorf("WithoutTextScale should keep TextScale 1, got %v", theme.TextScale)
	}

	noMain := defaultSystemOptions()
	noMain.reducedMotion = false
	theme = applySystem(tasteful.New(), noMain, sig)
	if theme.Reduced() {
		t.Error("WithoutReducedMotion should keep motion enabled")
	}

	noMono := defaultSystemOptions()
	noMono.mono = false
	theme = applySystem(tasteful.New(), noMono, sig)
	if theme.MonoFamily != "" {
		t.Errorf("WithoutMono should leave MonoFamily empty, got %q", theme.MonoFamily)
	}
}

// TestThemeFromSystemDeterministic verifies that with the desktop signals
// explicitly disabled the returned theme is deterministic regardless of this
// machine's Omarchy/Hyprland setup: text scale 1, the default radii, and no
// forced reduced motion.
func TestThemeFromSystemDeterministic(t *testing.T) {
	theme, err := ThemeFromSystem(
		WithoutRadius(), WithoutTextScale(), WithoutMono(), WithoutReducedMotion(),
	)
	if err != nil {
		t.Fatalf("ThemeFromSystem() error = %v", err)
	}
	if theme == nil {
		t.Fatal("ThemeFromSystem() returned nil")
	}
	if theme.TextScale != 1 {
		t.Errorf("TextScale = %v, want 1", theme.TextScale)
	}
	if theme.Radii() != tasteful.Radii() {
		t.Errorf("Radii = %+v, want default", theme.Radii())
	}
	if theme.Reduced() {
		t.Error("WithoutReducedMotion should leave motion enabled")
	}
}
