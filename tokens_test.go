package tasteful

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// painterFiles are the root-package painter files owned by this token pass.
// The literal-scan tests below scope to these files so they stay stable while
// other workers edit theme.go, motion.go, slider.go and the component files.
var painterFiles = []string{
	"badge.go", "button.go", "checkbox.go", "chip.go", "collapsible.go",
	"datatable.go", "dialog.go", "docking.go", "dropdown.go", "gridview.go",
	"linechart.go", "listview.go", "menu.go", "popover.go", "progress.go",
	"progressbar.go", "radio.go", "scrollview.go", "splitview.go", "stripe.go",
	"tabview.go", "textfield.go", "titlebar.go", "toolbar.go", "treeview.go",
}

// scanFilesNoLiteralConstants fails if any of the given files declares a
// literal constant matching re. Used to keep spacing, focus-ring and
// interaction-state values coming from the token modules rather than new
// literals in the painters.
func scanFilesNoLiteralConstants(t *testing.T, files []string, re *regexp.Regexp, msg string) {
	t.Helper()
	for _, name := range files {
		path := filepath.Join(".", name)
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			t.Fatalf("read %s: %v", path, err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if re.MatchString(line) {
				t.Errorf("%s:%d: %s: %s", name, i+1, msg, strings.TrimSpace(line))
			}
		}
	}
}

// TestNoSpacingLiteralConstants fails if a root painter declares a
// padding/gap/inset/spacing literal constant instead of using the Space* scale.
// Non-scale values that must stay fixed (e.g. a 3px grip dot gap) are declared
// in terms of a Space* step nearest to them, per the design rules.
func TestNoSpacingLiteralConstants(t *testing.T) {
	re := regexp.MustCompile(`(Pad|Gap|Inset|Spacing)[[:space:]]+float32[[:space:]]*=[[:space:]]*[0-9]`)
	scanFilesNoLiteralConstants(t, painterFiles, re, "spacing literal; use a Space* token")
}

// TestNoFocusRingLiteralConstants fails if a root painter declares its own
// focus-ring geometry constant instead of the shared FocusRingWidth/Offset.
// Every interactive control draws the ring at the same width and offset.
func TestNoFocusRingLiteralConstants(t *testing.T) {
	re := regexp.MustCompile(`FocusRing[A-Za-z]*[[:space:]]+float32[[:space:]]*=[[:space:]]*[0-9]`)
	scanFilesNoLiteralConstants(t, painterFiles, re, "focus-ring geometry literal; use FocusRingWidth/FocusRingOffset")
}

// TestNoStateOpacityLiterals fails if a root painter calls WithAlpha with a
// numeric literal. Interaction-state alphas come from the Opacity* tokens in
// state.go when two or more components share them; a one-off alpha is declared
// as a private named const in the file that uses it (so it is not a literal).
func TestNoStateOpacityLiterals(t *testing.T) {
	re := regexp.MustCompile(`WithAlpha\([[:space:]]*[0-9]`)
	scanFilesNoLiteralConstants(t, painterFiles, re, "state alpha literal; use an Opacity* token or a named const")
}

// TestNoShadowOffsetLiteralConstants fails if a root painter declares its own
// shadow-offset constant instead of using the shared ElevationOverlay token.
func TestNoShadowOffsetLiteralConstants(t *testing.T) {
	re := regexp.MustCompile(`Shadow[A-Za-z]*Off[A-Za-z]*[[:space:]]+float32[[:space:]]*=[[:space:]]*[0-9]`)
	scanFilesNoLiteralConstants(t, painterFiles, re, "shadow-offset literal; use ElevationOverlay")
}
