package tasteful

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestNoMotionDurationLiterals fails if any component source file declares a
// literal time.Duration (multiplication like "140 * time.Millisecond") instead
// of referencing a Motion* token. The Motion* tokens themselves live in
// motion.go at the module root, which is the only place durations are minted.
func TestNoMotionDurationLiterals(t *testing.T) {
	re := regexp.MustCompile(`[0-9.]+[[:space:]]*\*[[:space:]]*time\.(Millisecond|Second)`)
	entries, err := os.ReadDir("component")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".go" {
			continue
		}
		path := filepath.Join("component", e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if re.MatchString(line) {
				t.Errorf("%s:%d: literal duration; use a Motion* token: %s",
					path, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// TestMotionTokens pins the motion token values that the components, cues and
// docs describe, so a value drift in either direction is caught.
func TestMotionTokens(t *testing.T) {
	if MotionFast != 120*time.Millisecond {
		t.Errorf("MotionFast = %v, want 120ms", MotionFast)
	}
	if MotionMedium != 150*time.Millisecond {
		t.Errorf("MotionMedium = %v, want 150ms", MotionMedium)
	}
	if MotionLoop != 900*time.Millisecond {
		t.Errorf("MotionLoop = %v, want 900ms", MotionLoop)
	}
}
