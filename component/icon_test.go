package component_test

import (
	"strings"
	"testing"

	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful/component"
	"github.com/laetho/tasteful/theme"
)

// fakeSet is a minimal NamedIconSet used to test merging.
type fakeSet struct {
	icons map[string]icon.IconData
	names []string
}

func (f fakeSet) Get(name string) (icon.IconData, bool) {
	data, ok := f.icons[name]
	return data, ok
}

func (f fakeSet) Names() []string { return f.names }

func mustIconWidget(t *testing.T, w widget.Widget) *icon.IconWidget {
	t.Helper()
	iw, ok := w.(*icon.IconWidget)
	if !ok {
		t.Fatalf("widget is %T, want *icon.IconWidget", w)
	}
	return iw
}

func TestIconUsesBuiltinRegistry(t *testing.T) {
	iw := mustIconWidget(t, component.Icon(tasteful.New(), "check"))

	if got := iw.Data().Name; got != "check" {
		t.Fatalf("icon name = %q, want %q", got, "check")
	}
	if got := iw.IconSize(); got != 24 {
		t.Fatalf("icon size = %v, want default 24", got)
	}
}

func TestIconUnknownNameRendersNothing(t *testing.T) {
	iw := mustIconWidget(t, component.Icon(tasteful.New(), "no-such-icon"))

	if iw.Data().Name != "" || iw.Data().SVGData != "" || len(iw.Data().SVGXML) != 0 {
		t.Fatalf("unknown name produced icon data: %+v", iw.Data())
	}
	if got := iw.IconSize(); got != 24 {
		t.Fatalf("icon size = %v, want 24 even when unknown", got)
	}
}

func TestIconNilThemeUsesLightTextColor(t *testing.T) {
	data, ok := icon.DefaultRegistry().Get("check")
	if !ok {
		t.Fatal(`built-in icon "check" not found`)
	}

	iw := mustIconWidget(t, component.IconFromData(nil, data))

	if got, want := iw.IconColor(), tasteful.Light().Text; got != want {
		t.Fatalf("color = %v, want light theme text color %v", got, want)
	}
}

func TestIconOptionColorOverridesTheme(t *testing.T) {
	theme := tasteful.New()
	override := widget.Hex(0xFF0000)

	iw := mustIconWidget(t, component.Icon(theme, "check", icon.Color(override)))

	if got := iw.IconColor(); got != override {
		t.Fatalf("color = %v, want override %v", got, override)
	}
}

func TestIconFromNilSetFallsBackToBuiltins(t *testing.T) {
	iw := mustIconWidget(t, component.IconFrom(tasteful.New(), nil, "search"))

	if got := iw.Data().Name; got != "search" {
		t.Fatalf("icon name = %q, want %q", got, "search")
	}
}

func TestIconSVG(t *testing.T) {
	data, ok := icon.DefaultRegistry().Get("check")
	if !ok {
		t.Fatal(`built-in icon "check" not found`)
	}

	svg := component.IconSVG(data)
	if !strings.HasPrefix(svg, "<svg") {
		t.Fatalf("IconSVG does not start with <svg: %q", svg)
	}
	if !strings.Contains(svg, "<path d=\"") {
		t.Fatalf("IconSVG has no path: %q", svg)
	}
	if !strings.Contains(svg, `fill="currentColor"`) {
		t.Fatalf("IconSVG is not color-inheriting: %q", svg)
	}

	if got := component.IconSVG(icon.IconData{}); got != "" {
		t.Fatalf("IconSVG on empty data = %q, want empty", got)
	}
}

func TestIconSVGReturnsXMLVerbatim(t *testing.T) {
	xml := []byte(`<svg viewBox="0 0 16 16"><rect width="16" height="16"/></svg>`)
	if got := component.IconSVG(icon.IconData{Name: "box", SVGXML: xml}); got != string(xml) {
		t.Fatalf("IconSVG = %q, want verbatim XML", got)
	}
}

func TestMergeIconSetsLaterSetsWin(t *testing.T) {
	builtin, ok := icon.DefaultRegistry().Get("check")
	if !ok {
		t.Fatal(`built-in icon "check" not found`)
	}

	var custom icon.IconData
	custom, err := icon.TryFromSVG("check", 24, "M0 0L24 24")
	if err != nil {
		t.Fatalf("TryFromSVG: %v", err)
	}
	other, err := icon.TryFromSVG("custom-star", 24, "M12 0L24 24")
	if err != nil {
		t.Fatalf("TryFromSVG: %v", err)
	}

	merged := component.MergeIconSets(
		icon.DefaultRegistry(),
		fakeSet{
			icons: map[string]icon.IconData{"check": custom, "custom-star": other},
			names: []string{"check", "custom-star"},
		},
	)

	if got, want := merged.Len(), icon.DefaultRegistry().Len()+1; got != want {
		t.Fatalf("merged len = %d, want %d", got, want)
	}

	got, ok := merged.Get("check")
	if !ok {
		t.Fatal("merged registry lost the built-in check icon")
	}
	if got.SVGData == builtin.SVGData {
		t.Fatal("later set did not override the built-in check icon")
	}

	if _, ok := merged.Get("custom-star"); !ok {
		t.Fatal("merged registry lost custom-star")
	}
}

func TestMergeIconSetsSkipsUnnamedSets(t *testing.T) {
	unnamed := struct{ set component.IconSet }{set: icon.DefaultRegistry()}
	_ = unnamed

	merged := component.MergeIconSets(icon.DefaultRegistry(), unnamed.set)
	if got, want := merged.Len(), icon.DefaultRegistry().Len(); got != want {
		t.Fatalf("merged len = %d, want %d", got, want)
	}
}
