package tasteful

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/gogpu/ui/core/button"
)

// TestChipPillRadius documents the chip shape decision: chips are pills, so the
// painter returns the Full radius (clamped to the chip's half-height by the
// renderer). Buttons and inputs use the S step.
func TestChipPillRadius(t *testing.T) {
	if got := (ChipPainter{}).ChipRadius(); got != Radii().Full {
		t.Errorf("ChipRadius() = %v, want Radii().Full (%v)", got, Radii().Full)
	}
	if got := (ButtonPainter{}).ButtonRadius(); got != Radii().S {
		t.Errorf("ButtonRadius() = %v, want Radii().S (%v)", got, Radii().S)
	}
}

// TestControlHeights verifies the control-height token and that the button
// small size follows the standard control height without changing its value.
func TestControlHeights(t *testing.T) {
	if ControlHeight != 32 {
		t.Errorf("ControlHeight = %v, want 32", ControlHeight)
	}
	if got := (ButtonPainter{}).ButtonHeight(button.Small); got != ControlHeight {
		t.Errorf("ButtonHeight(small) = %v, want ControlHeight (%v)", got, ControlHeight)
	}
}

// scanNoLiteralConstants fails if any Go source file directly under dir declares
// a literal constant matching re. Used by the radius and font-size guards.
func scanNoLiteralConstants(t *testing.T, dir string, re *regexp.Regexp, msg string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".go" {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if re.MatchString(line) {
				t.Errorf("%s:%d: %s: %s", path, i+1, msg, strings.TrimSpace(line))
			}
		}
	}
}

// TestNoRadiusLiteralConstants fails if any root-package or component source
// file declares a corner-radius literal constant instead of using a [Radii]
// step. Geometric circle/dot radii are expressed as ...R (not ...Radius), so
// they do not match; corner radii must come from the token scale.
func TestNoRadiusLiteralConstants(t *testing.T) {
	re := regexp.MustCompile(`Radius[[:space:]]+float32[[:space:]]*=[[:space:]]*[0-9]`)
	scanNoLiteralConstants(t, ".", re, "corner-radius literal; use a Radii() step")
	scanNoLiteralConstants(t, "component", re, "corner-radius literal; use a Radii() step")
}

// TestNoFontSizeLiteralConstants fails if any root-package source file declares
// a font-size literal constant instead of using a Size* token. Token names are
// SizeXxx, so they do not match; only xxxFontSize literals are flagged.
func TestNoFontSizeLiteralConstants(t *testing.T) {
	re := regexp.MustCompile(`FontSize[[:space:]]+float32[[:space:]]*=[[:space:]]*[0-9]`)
	scanNoLiteralConstants(t, ".", re, "font-size literal; use a Size* token")
}
