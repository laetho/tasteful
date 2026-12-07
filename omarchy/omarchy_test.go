package omarchy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gogpu/ui/widget"
)

func writeTheme(t *testing.T, root, name, body string) string {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "colors.toml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoadSemantic(t *testing.T) {
	root := t.TempDir()
	dir := writeTheme(t, root, "theme", `
# omarchy palette
mode = "dark"
background = "#101014"
foreground = "#e6e6ef"
accent = "#7aa2f7"
selection = "#292e42"
red = "#f7768e"
green = "#9ece6a"
yellow = "#e0af68"
`)

	p, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Dark {
		t.Error("mode = dark should mark the palette dark")
	}
	if p.Name != "theme" {
		t.Errorf("Name = %q, want theme", p.Name)
	}

	cs := p.Scheme()
	if cs.Background != widget.Hex(0x101014) {
		t.Errorf("Background = %v", cs.Background)
	}
	if cs.Accent != widget.Hex(0x7AA2F7) {
		t.Errorf("Accent = %v", cs.Accent)
	}
	if cs.RowSelected != widget.Hex(0x292E42) {
		t.Errorf("RowSelected = %v", cs.RowSelected)
	}
	if cs.Danger != widget.Hex(0xF7768E) {
		t.Errorf("Danger = %v", cs.Danger)
	}
	if cs.SyncOK != widget.Hex(0x9ECE6A) || cs.SyncBusy != widget.Hex(0xE0AF68) {
		t.Errorf("sync colors = %v / %v", cs.SyncOK, cs.SyncBusy)
	}
	if luminance(cs.Chrome) <= luminance(cs.Background) {
		t.Error("dark chrome should be lighter than the background")
	}
	if cs.AccentText != contrastText(cs.Accent) {
		t.Error("AccentText should be contrast-picked")
	}
	if th := p.Theme(); !th.IsDark() {
		t.Error("Theme() should be dark")
	}
}

func TestLoadAnsiOnly(t *testing.T) {
	root := t.TempDir()
	dir := writeTheme(t, root, "aether", `
color0 = "#080b0d"
color1 = "#ff6b6b"
color2 = "#72e3c8"
color3 = "#ffd76d"
color4 = "#72e3c8"
color7 = "#f4fee8"
color8 = "#2a3136"
`)

	p, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	cs := p.Scheme()

	if cs.Background != widget.Hex(0x080B0D) {
		t.Errorf("background should come from color0, got %v", cs.Background)
	}
	if cs.Text != widget.Hex(0xF4FEE8) {
		t.Errorf("text should come from color7, got %v", cs.Text)
	}
	if cs.Accent != widget.Hex(0x72E3C8) {
		t.Errorf("accent should alias color4, got %v", cs.Accent)
	}
	if !p.Dark {
		t.Error("near-black background should be detected as dark")
	}
}

func TestSurfacePrefersExplicitKey(t *testing.T) {
	root := t.TempDir()
	dir := writeTheme(t, root, "surface", `
background = "#080b0d"
foreground = "#f4fee8"
surface = "#20262a"
color8 = "#6e808c"
`)

	p, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Scheme().Surface; got != widget.Hex(0x20262A) {
		t.Errorf("Surface = %v, want the explicit surface key", got)
	}
}

func TestSurfaceIgnoresBrightAnsiAlias(t *testing.T) {
	root := t.TempDir()
	dir := writeTheme(t, root, "ansi", `
color0 = "#080b0d"
color7 = "#f4fee8"
color8 = "#6e808c"
`)

	p, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	cs := p.Scheme()
	if cs.Surface == widget.Hex(0x6E808C) {
		t.Fatal("Surface should not take the bright color8 alias of lighter_background")
	}
	if step := luminance(cs.Surface) - luminance(cs.Background); step < 0 || step > maxSurfaceStep {
		t.Errorf("Surface luminance step = %v, want a subtle step in (0, %v]", step, maxSurfaceStep)
	}
}

func TestSurfaceAcceptsSubtleLighterBackground(t *testing.T) {
	root := t.TempDir()
	dir := writeTheme(t, root, "subtle", `
background = "#080b0d"
foreground = "#f4fee8"
lighter_background = "#20262a"
`)

	p, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Scheme().Surface; got != widget.Hex(0x20262A) {
		t.Errorf("Surface = %v, want the subtle lighter_background", got)
	}
}

func TestParseLenient(t *testing.T) {
	root := t.TempDir()
	dir := writeTheme(t, root, "lenient", `
background=rgb(18, 18, 24)
foreground = rgba(230 230 239 / 0.9)
accent = #abc
gradient = linear-gradient(90deg, #fff, #000)
mode = light
`)

	p, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if p.Dark {
		t.Error("mode = light should win over luminance")
	}
	if got := p.Colors["background"]; got != widget.RGB(18.0/255, 18.0/255, 24.0/255) {
		t.Errorf("background = %v", got)
	}
	if got := p.Colors["foreground"]; got.A < 0.85 || got.A > 0.95 {
		t.Errorf("foreground alpha = %v, want ~0.9", got.A)
	}
	if got := p.Colors["accent"]; got != widget.Hex(0xAABBCC) {
		t.Errorf("short hex = %v, want #aabbcc expanded", got)
	}
	if _, ok := p.Colors["gradient"]; ok {
		t.Error("gradients should not parse as a single color")
	}
	if p.Raw["gradient"] == "" {
		t.Error("gradients should still be kept in Raw")
	}
}

func TestDiscoverOrder(t *testing.T) {
	root := t.TempDir()
	state := filepath.Join(root, "state")
	cfg := filepath.Join(root, "config")
	home := filepath.Join(root, "home")

	want := writeTheme(t, filepath.Join(state, "omarchy", "current"), "theme", `background = "#000000"`)
	if got, err := discover(env(map[string]string{
		"HOME": home, "XDG_STATE_HOME": state, "XDG_CONFIG_HOME": cfg,
	})); err != nil || got != want {
		t.Fatalf("discover = %q, %v; want %q", got, err, want)
	}

	override := writeTheme(t, filepath.Join(root, "custom"), "mine", `background = "#000000"`)
	if got, err := discover(env(map[string]string{
		"HOME": home, "XDG_STATE_HOME": state, "XDG_CONFIG_HOME": cfg, "TASTEFUL_THEME": override,
	})); err != nil || got != override {
		t.Fatalf("TASTEFUL_THEME override = %q, %v; want %q", got, err, override)
	}

	// Only a single theme under themes/ is accepted.
	themes := filepath.Join(cfg, "omarchy", "themes")
	single := writeTheme(t, themes, "only", `background = "#000000"`)
	got, err := discover(env(map[string]string{"HOME": home, "XDG_CONFIG_HOME": cfg}))
	if err != nil || got != single {
		t.Fatalf("single theme = %q, %v; want %q", got, err, single)
	}
	writeTheme(t, themes, "second", `background = "#000000"`)
	if _, err := discover(env(map[string]string{"HOME": home, "XDG_CONFIG_HOME": cfg})); err == nil {
		t.Error("two themes should not be guessed")
	}
}

func TestDiscoverNothing(t *testing.T) {
	if _, err := discover(env(map[string]string{"HOME": t.TempDir()})); err == nil {
		t.Error("expected ErrNotFound")
	}
}

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}
