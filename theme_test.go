package tasteful

import (
	"testing"

	"github.com/gogpu/ui/core/badge"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/progress"
	"github.com/gogpu/ui/theme"
	"github.com/gogpu/ui/widget"
)

func TestLightScheme(t *testing.T) {
	c := Light()
	if c.Background != widget.Hex(0xFBFBF9) {
		t.Errorf("Background = %v, want #FBFBF9", c.Background)
	}
	if c.Accent != widget.Hex(0x1F5F4A) {
		t.Errorf("Accent = %v, want #1F5F4A", c.Accent)
	}
	if c.AccentStrong != widget.Hex(0x174A3A) {
		t.Errorf("AccentStrong = %v, want #174A3A", c.AccentStrong)
	}
	if c.Danger != widget.Hex(0x97373B) {
		t.Errorf("Danger = %v, want #97373B", c.Danger)
	}
	if c.Text != widget.Hex(0x1B1B19) {
		t.Errorf("Text = %v, want #1B1B19", c.Text)
	}
	if c.SyncOK != widget.Hex(0x007455) {
		t.Errorf("SyncOK = %v, want #007455", c.SyncOK)
	}
}

func TestDarkScheme(t *testing.T) {
	c := Dark()
	if c.Background != widget.Hex(0x0B0E12) {
		t.Errorf("Background = %v, want #0B0E12", c.Background)
	}
	if c.Accent != widget.Hex(0x8FD3B8) {
		t.Errorf("Accent = %v, want #8FD3B8", c.Accent)
	}
	if c.Text != widget.Hex(0xDEDEDE) {
		t.Errorf("Text = %v, want #DEDEDE", c.Text)
	}
	if c.Danger != widget.Hex(0xFF6785) {
		t.Errorf("Danger = %v, want #FF6785", c.Danger)
	}
}

func TestThemeModes(t *testing.T) {
	lt := New()
	if lt.IsDark() {
		t.Error("New() should be light")
	}
	dt := NewDark()
	if !dt.IsDark() {
		t.Error("NewDark() should be dark")
	}
}

func TestAsThemeMapping(t *testing.T) {
	lt := New()
	gt := lt.AsTheme()

	if gt.Name != "Tasteful" {
		t.Errorf("Name = %q, want Tasteful", gt.Name)
	}
	if gt.Mode != theme.ModeLight {
		t.Errorf("Mode = %v, want light", gt.Mode)
	}
	if gt.Colors.Primary != lt.Colors.Accent {
		t.Errorf("Primary = %v, want accent %v", gt.Colors.Primary, lt.Colors.Accent)
	}
	if gt.Colors.Background != lt.Colors.Background {
		t.Errorf("Background = %v, want %v", gt.Colors.Background, lt.Colors.Background)
	}
	if gt.Colors.Surface != lt.Colors.Surface {
		t.Errorf("Surface = %v, want %v", gt.Colors.Surface, lt.Colors.Surface)
	}
	if gt.Colors.OnSurface != lt.Colors.Text {
		t.Errorf("OnSurface = %v, want text %v", gt.Colors.OnSurface, lt.Colors.Text)
	}
	if gt.Colors.Error != lt.Colors.Danger {
		t.Errorf("Error = %v, want danger %v", gt.Colors.Error, lt.Colors.Danger)
	}
	if gt.Colors.Success != lt.Colors.SyncOK {
		t.Errorf("Success = %v, want syncOK %v", gt.Colors.Success, lt.Colors.SyncOK)
	}
	if gt.Colors.Warning != lt.Colors.SyncBusy {
		t.Errorf("Warning = %v, want syncBusy %v", gt.Colors.Warning, lt.Colors.SyncBusy)
	}

	dt := NewDark()
	dgt := dt.AsTheme()
	if dgt.Mode != theme.ModeDark {
		t.Errorf("dark Mode = %v, want dark", dgt.Mode)
	}
	if dgt.Name != "Tasteful Dark" {
		t.Errorf("dark Name = %q, want Tasteful Dark", dgt.Name)
	}
}

func TestOnSurface(t *testing.T) {
	lt := New()
	if lt.OnSurface() != lt.Colors.Text {
		t.Errorf("OnSurface = %v, want text %v", lt.OnSurface(), lt.Colors.Text)
	}
}

func TestTypography(t *testing.T) {
	ty := Typography()
	if ty.FontFamily != FontFamily {
		t.Errorf("FontFamily = %q, want %q", ty.FontFamily, FontFamily)
	}
	if ty.BodyMedium.Font != FontFamily {
		t.Errorf("BodyMedium.Font = %q, want %q", ty.BodyMedium.Font, FontFamily)
	}
}

func TestRadii(t *testing.T) {
	r := Radii()
	if r.S != 6 {
		t.Errorf("S = %v, want 6", r.S)
	}
	if r.M != 8 {
		t.Errorf("M = %v, want 8", r.M)
	}
	if r.L != 12 {
		t.Errorf("L = %v, want 12", r.L)
	}
}

func TestButtonPainterImplements(t *testing.T) {
	var _ button.Painter = ButtonPainter{}
	var _ button.LayoutMetrics = ButtonPainter{}
}

func TestButtonPainterMetrics(t *testing.T) {
	p := ButtonPainter{}
	if p.ButtonHeight(button.Small) != 32 {
		t.Errorf("Small height = %v, want 32", p.ButtonHeight(button.Small))
	}
	if p.ButtonHeight(button.Large) != 48 {
		t.Errorf("Large height = %v, want 48", p.ButtonHeight(button.Large))
	}
	if p.ButtonRadius() != 6 {
		t.Errorf("radius = %v, want 6", p.ButtonRadius())
	}
}

func TestButtonPainterColors(t *testing.T) {
	// Light theme resolves accent-filled button.
	p := ButtonPainter{Theme: New()}
	cs := p.resolveColors()
	if cs.FilledBg != widget.Hex(0x1F5F4A) {
		t.Errorf("FilledBg = %v, want accent", cs.FilledBg)
	}
	if cs.FilledFg != widget.Hex(0xFFFFFF) {
		t.Errorf("FilledFg = %v, want accent-text", cs.FilledFg)
	}
	if cs.TonalBg != widget.Hex(0xEAF2EE) {
		t.Errorf("TonalBg = %v, want row-selected", cs.TonalBg)
	}
}

func TestCheckboxPainterImplements(t *testing.T) {
	var _ checkbox.Painter = CheckboxPainter{}
	var _ checkbox.LayoutMetrics = CheckboxPainter{}
}

func TestBadgePainterImplements(t *testing.T) {
	var _ badge.Painter = BadgePainter{}
}

func TestProgressPainterImplements(t *testing.T) {
	var _ progress.Painter = ProgressPainter{}
}

func TestFromScheme(t *testing.T) {
	custom := Dark()
	custom.Accent = widget.Hex(0x72E3C8)
	custom.Background = widget.Hex(0x080B0D)

	th := FromScheme(custom, true)
	if th.Colors != custom {
		t.Errorf("FromScheme did not keep the supplied scheme")
	}
	if !th.IsDark() {
		t.Errorf("IsDark() = false, want true")
	}

	generic := th.AsTheme()
	if generic.Mode != theme.ModeDark {
		t.Errorf("AsTheme().Mode = %v, want dark", generic.Mode)
	}
	if generic.Colors.Primary != custom.Accent {
		t.Errorf("AsTheme().Colors.Primary = %v, want %v", generic.Colors.Primary, custom.Accent)
	}
	if generic.Colors.Background != custom.Background {
		t.Errorf("AsTheme().Colors.Background = %v, want %v", generic.Colors.Background, custom.Background)
	}

	light := FromScheme(Light(), false)
	if light.IsDark() {
		t.Errorf("FromScheme(..., false).IsDark() = true, want false")
	}
	if light.AsTheme().Mode != theme.ModeLight {
		t.Errorf("AsTheme().Mode = %v, want light", light.AsTheme().Mode)
	}
}
