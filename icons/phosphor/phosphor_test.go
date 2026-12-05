package phosphor_test

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/laetho/tasteful/component"
	"github.com/laetho/tasteful/icons/phosphor"
)

func TestLen(t *testing.T) {
	if got, want := phosphor.Len(), 1512; got != want {
		t.Fatalf("Len() = %d, want %d", got, want)
	}
}

func TestHas(t *testing.T) {
	// These names are referenced by the demo; a rename upstream should fail
	// here rather than silently render a blank icon.
	for _, name := range []string{"check", "heart", "star", "bell", "lightning", "rocket", "spinner"} {
		if !phosphor.Has(name) {
			t.Errorf("Has(%q) = false, want true", name)
		}
	}
	if phosphor.Has("definitely-not-a-phosphor-icon") {
		t.Error("Has() = true for an unknown icon")
	}
}

func TestGet(t *testing.T) {
	data, ok := phosphor.Set.Get("check")
	if !ok {
		t.Fatal(`Set.Get("check") = false, want true`)
	}
	if data.Name != "check" {
		t.Errorf("Name = %q, want %q", data.Name, "check")
	}
	if data.ViewBox != phosphor.ViewBox {
		t.Errorf("ViewBox = %v, want %v", data.ViewBox, phosphor.ViewBox)
	}
	if data.SVGData == "" {
		t.Error("SVGData is empty")
	}
	if len(data.SVGXML) != 0 {
		t.Error("SVGXML should be empty for path-data icons")
	}

	if _, ok := phosphor.Set.Get("definitely-not-a-phosphor-icon"); ok {
		t.Error("Get() = true for an unknown icon")
	}
}

func TestGetIsMemoized(t *testing.T) {
	first, _ := phosphor.Set.Get("heart")
	second, _ := phosphor.Set.Get("heart")

	if first.Name != second.Name || first.SVGData != second.SVGData {
		t.Fatal("repeated Get returned different data")
	}
}

func TestNames(t *testing.T) {
	names := phosphor.Names()
	if len(names) != phosphor.Len() {
		t.Fatalf("len(Names()) = %d, want %d", len(names), phosphor.Len())
	}
	if !sort.StringsAreSorted(names) {
		t.Error("Names() is not sorted")
	}

	// Names must be a copy, not the backing array.
	names[0] = "mutated"
	if got := phosphor.Names()[0]; got == "mutated" {
		t.Error("Names() exposes the backing array")
	}
}

func TestEveryIconParses(t *testing.T) {
	for _, name := range phosphor.Names() {
		data, ok := phosphor.Set.Get(name)
		if !ok {
			t.Fatalf("Get(%q) = false for a name returned by Names()", name)
		}
		if data.SVGData == "" {
			t.Fatalf("icon %q has empty path data", name)
		}
		if data.ViewBox != phosphor.ViewBox {
			t.Fatalf("icon %q has viewBox %v, want %v", name, data.ViewBox, phosphor.ViewBox)
		}
	}
}

// TestAssetsMatchTable guards the vendored SVG assets: the generated table and
// icons/phosphor/assets/regular must describe exactly the same icon names, so a
// partial asset drop or a stale table fails loudly.
func TestAssetsMatchTable(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("assets", "regular"))
	if err != nil {
		t.Fatalf("read vendored assets: %v", err)
	}

	files := make(map[string]bool, len(entries))
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".svg" {
			continue
		}
		files[strings.TrimSuffix(e.Name(), ".svg")] = true
	}
	if len(files) != phosphor.Len() {
		t.Fatalf("vendored assets = %d icons, table has %d", len(files), phosphor.Len())
	}
	for _, name := range phosphor.Names() {
		if !files[name] {
			t.Errorf("table lists %q but assets/regular has no %s.svg", name, name)
		}
		delete(files, name)
	}
	for name := range files {
		t.Errorf("assets/regular has %s.svg but the table does not list %q", name, name)
	}
}

// Compile-time assertions that the set plugs into the component icon wrapper.
var (
	_ component.IconSet      = phosphor.Set
	_ component.NamedIconSet = phosphor.Set
)
