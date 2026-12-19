// Package omarchy reads the desktop color palette published by an Omarchy
// installation and converts it into a Tasteful [tasteful.ColorScheme].
//
// Omarchy (an Arch/Hyprland setup) writes the active theme to
// $XDG_STATE_HOME/omarchy/current/theme/colors.toml, and older releases to
// $XDG_CONFIG_HOME/omarchy/current/theme/colors.toml. The file is a flat
// "key = value" document rather than strict TOML, and different themes use
// different key sets (ANSI names, semantic names, or both). This package
// therefore parses it leniently and keeps every alias it finds.
//
//	dir, err := omarchy.Discover()
//	if err == nil {
//		pal, _ := omarchy.Load(dir)
//		theme := pal.Theme()
//	}
package omarchy

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// ErrNotFound reports that no Omarchy theme directory could be located.
var ErrNotFound = errors.New("omarchy: no theme found")

// Palette is a parsed Omarchy color palette.
type Palette struct {
	// Name is the theme name, when one can be determined.
	Name string
	// Dir is the directory the palette was loaded from.
	Dir string
	// Dark reports whether the palette describes a dark theme.
	Dark bool
	// Colors holds every color that could be parsed, keyed by lower-case
	// name. Aliases are kept so callers can look up either the ANSI names
	// (color0..color15) or the semantic ones (accent, background, ...).
	Colors map[string]widget.Color
	// Raw holds the unparsed values, useful for keys that are gradients or
	// otherwise not a single color.
	Raw map[string]string
}

// Discover locates the currently active Omarchy theme directory.
//
// It looks, in order, at $TASTEFUL_THEME, the Omarchy 4.x state directory, the
// 3.x config directory, and finally a single theme under
// $XDG_CONFIG_HOME/omarchy/themes (which is how custom theme layers are
// usually installed).
func Discover() (string, error) {
	return discover(os.Getenv)
}

func discover(getenv func(string) string) (string, error) {
	home := getenv("HOME")
	cfg := getenv("XDG_CONFIG_HOME")
	if cfg == "" && home != "" {
		cfg = filepath.Join(home, ".config")
	}

	var candidates []string
	if p := getenv("TASTEFUL_THEME"); p != "" {
		candidates = append(candidates, p)
	}
	if state := getenv("XDG_STATE_HOME"); state != "" {
		candidates = append(candidates, filepath.Join(state, "omarchy", "current", "theme"))
	} else if home != "" {
		candidates = append(candidates, filepath.Join(home, ".local", "state", "omarchy", "current", "theme"))
	}
	if cfg != "" {
		candidates = append(candidates,
			filepath.Join(cfg, "omarchy", "current", "theme"),
			filepath.Join(cfg, "omarchy", "current"),
		)
	}

	for _, dir := range candidates {
		if hasColors(dir) {
			return dir, nil
		}
	}

	if cfg != "" {
		if dir, ok := singleTheme(filepath.Join(cfg, "omarchy", "themes")); ok {
			return dir, nil
		}
	}
	return "", ErrNotFound
}

// hasColors reports whether dir (or dir/colors.toml) exists.
func hasColors(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "colors.toml")); err == nil {
		return true
	}
	if fi, err := os.Stat(dir); err == nil && !fi.IsDir() {
		return true
	}
	return false
}

// singleTheme returns the only theme directory inside root, if there is
// exactly one. A single symlink (the usual custom-theme layout) resolves to
// the linked directory.
func singleTheme(root string) (string, bool) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", false
	}
	var found []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		path := filepath.Join(root, name)
		if e.IsDir() || isSymlink(path) {
			found = append(found, path)
		}
	}
	if len(found) != 1 || !hasColors(found[0]) {
		return "", false
	}
	return found[0], true
}

func isSymlink(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.Mode()&os.ModeSymlink != 0
}

// Load reads the palette stored in dir. dir may be the theme directory or the
// colors.toml file itself.
func Load(dir string) (*Palette, error) {
	file := dir
	if fi, err := os.Stat(dir); err == nil && !fi.IsDir() {
		dir = filepath.Dir(dir)
	} else {
		file = filepath.Join(dir, "colors.toml")
	}

	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("omarchy: read %s: %w", file, err)
	}

	p := &Palette{
		Name:   themeName(dir),
		Dir:    dir,
		Colors: make(map[string]widget.Color),
		Raw:    make(map[string]string),
	}
	p.parse(string(data))
	p.resolveAliases()
	p.Dark = p.dark()

	return p, nil
}

// themeName reads the sibling theme.name file written by Omarchy, falling
// back to the directory name.
func themeName(dir string) string {
	if data, err := os.ReadFile(filepath.Join(filepath.Dir(dir), "theme.name")); err == nil {
		if name := strings.TrimSpace(string(data)); name != "" {
			return name
		}
	}
	if data, err := os.ReadFile(filepath.Join(dir, "theme.name")); err == nil {
		if name := strings.TrimSpace(string(data)); name != "" {
			return name
		}
	}
	if base := filepath.Base(dir); base != "" && base != "." && base != "/" {
		return base
	}
	return "Omarchy"
}

// parse walks the file line by line. It is deliberately lenient: unknown
// lines are kept raw, quotes are optional, and values that are not a single
// color (gradients) are only stored in Raw.
func (p *Palette) parse(data string) {
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[") {
			continue
		}
		key, value, ok := splitAssignment(line)
		if !ok {
			continue
		}
		if color, ok := parseColor(value); ok {
			p.Colors[key] = color
		}
		p.Raw[key] = value
	}
}

// splitAssignment splits "key = value" at the first '=' outside quotes.
func splitAssignment(line string) (key, value string, ok bool) {
	quote := rune(0)
	for i, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '"' || r == '\'':
			quote = r
		case r == '=':
			key = strings.ToLower(strings.TrimSpace(line[:i]))
			value = strings.TrimSpace(line[i+1:])
			return key, trimValue(value), key != "" && value != ""
		}
	}
	return "", "", false
}

// trimValue removes quotes and trailing comments.
func trimValue(v string) string {
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') {
		if end := strings.IndexByte(v[1:], v[0]); end >= 0 {
			return v[1 : end+1]
		}
		return strings.Trim(v, `"'`)
	}
	if i := strings.Index(v, " #"); i >= 0 {
		v = strings.TrimSpace(v[:i])
	}
	return v
}

// parseColor accepts #rgb, #rgba, #rrggbb, #rrggbbaa, rgb(...) and rgba(...).
func parseColor(v string) (widget.Color, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return widget.Color{}, false
	}
	if v[0] == '#' {
		return parseHex(v)
	}
	lower := strings.ToLower(v)
	if strings.HasPrefix(lower, "rgb(") || strings.HasPrefix(lower, "rgba(") {
		return parseRGBA(v)
	}
	return widget.Color{}, false
}

func parseHex(v string) (widget.Color, bool) {
	hex := v[1:]
	switch len(hex) {
	case 3, 4:
		var expanded strings.Builder
		for _, r := range hex {
			expanded.WriteRune(r)
			expanded.WriteRune(r)
		}
		hex = expanded.String()
	case 6, 8:
	default:
		return widget.Color{}, false
	}
	value, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return widget.Color{}, false
	}
	if len(hex) == 6 {
		return widget.RGB(
			float32(value>>16&0xff)/255,
			float32(value>>8&0xff)/255,
			float32(value&0xff)/255,
		), true
	}
	return widget.RGBA(
		float32(value>>24&0xff)/255,
		float32(value>>16&0xff)/255,
		float32(value>>8&0xff)/255,
		float32(value&0xff)/255,
	), true
}

func parseRGBA(v string) (widget.Color, bool) {
	open := strings.IndexByte(v, '(')
	close := strings.LastIndexByte(v, ')')
	if open < 0 || close < open {
		return widget.Color{}, false
	}
	body := strings.ReplaceAll(v[open+1:close], "/", " ")
	body = strings.ReplaceAll(body, ",", " ")
	parts := strings.Fields(body)
	if len(parts) < 3 {
		return widget.Color{}, false
	}
	channels := make([]float32, 3)
	for i := range channels {
		n, err := strconv.ParseFloat(strings.TrimSuffix(parts[i], "%"), 64)
		if err != nil {
			return widget.Color{}, false
		}
		if strings.HasSuffix(parts[i], "%") {
			n /= 100
		} else {
			n /= 255
		}
		channels[i] = clamp01(float32(n))
	}
	alpha := float32(1)
	if len(parts) >= 4 {
		n, err := strconv.ParseFloat(strings.TrimSuffix(parts[3], "%"), 64)
		if err != nil {
			return widget.Color{}, false
		}
		if strings.HasSuffix(parts[3], "%") {
			n /= 100
		}
		alpha = clamp01(float32(n))
	}
	return widget.RGBA(channels[0], channels[1], channels[2], alpha), true
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// resolveAliases fills in semantic keys from the ANSI palette when a theme
// only provides color0..color15 (or the other way around).
func (p *Palette) resolveAliases() {
	alias := func(target string, sources ...string) {
		if _, ok := p.Colors[target]; ok {
			return
		}
		for _, src := range sources {
			if c, ok := p.Colors[src]; ok {
				p.Colors[target] = c
				return
			}
		}
	}
	alias("background", "bg", "color0")
	alias("foreground", "fg", "color7", "color15")
	alias("selection", "selection_background", "color4")
	alias("selection_foreground", "color7")
	alias("muted", "color8", "color0")
	alias("accent", "color4", "blue", "purple")
	alias("red", "color1")
	alias("green", "color2")
	alias("yellow", "color3")
	alias("blue", "color4")
	alias("magenta", "color5")
	alias("cyan", "color6")
	alias("bright_blue", "color12")
	alias("bright_foreground", "color15", "foreground")
	alias("darker_background", "color0")
	alias("lighter_background", "color8")

	if _, ok := p.Colors["background"]; !ok {
		return
	}
	bg := p.Colors["background"]
	if _, ok := p.Colors["surface"]; !ok {
		p.Colors["surface"] = mix(bg, p.foreground(), 0.10)
	}
}

func (p *Palette) color(keys ...string) (widget.Color, bool) {
	for _, key := range keys {
		if c, ok := p.Colors[key]; ok {
			return c, true
		}
	}
	return widget.Color{}, false
}

// hasRaw reports whether the theme file declared key explicitly, as opposed to
// the key being synthesized by resolveAliases.
func (p *Palette) hasRaw(key string) bool {
	_, ok := p.Raw[key]
	return ok
}

func (p *Palette) foreground() widget.Color {
	if c, ok := p.color("foreground", "bright_foreground"); ok {
		return c
	}
	return widget.Hex(0xE3E3E8)
}

func (p *Palette) required(keys ...string) (widget.Color, bool) {
	return p.color(keys...)
}

// dark reports whether the palette is dark: the explicit "mode" key wins,
// otherwise the background luminance decides.
func (p *Palette) dark() bool {
	if mode, ok := p.Raw["mode"]; ok {
		switch strings.ToLower(strings.Trim(mode, `"'`)) {
		case "dark":
			return true
		case "light":
			return false
		}
	}
	bg, ok := p.color("background", "bg", "color0")
	if !ok {
		return true
	}
	return luminance(bg) < 0.4
}

// Scheme converts the palette into a Tasteful color scheme.
//
// Only the roles Omarchy publishes faithfully are taken verbatim
// (background, foreground, accent, selection, ANSI red/green/yellow);
// everything else is derived by mixing or by picking a contrasting label
// color, so arbitrary palettes still produce a coherent UI.
func (p *Palette) Scheme() tasteful.ColorScheme {
	bg, _ := p.color("background", "bg", "color0")
	fg := p.foreground()
	dark := p.dark()

	accent, ok := p.color("accent", "blue", "color4", "purple")
	if !ok {
		accent = tasteful.Light().Accent
	}
	red, ok := p.color("red", "color1")
	if !ok {
		red = tasteful.Light().Danger
	}
	green, ok := p.color("green", "color2")
	if !ok {
		green = tasteful.Light().SyncOK
	}
	yellow, ok := p.color("yellow", "color3")
	if !ok {
		yellow = tasteful.Light().SyncBusy
	}
	selection, ok := p.color("selection", "selection_background", "row_selected")
	if !ok {
		selection = mix(bg, accent, 0.30)
	}
	selectionText, ok := p.color("selection_foreground")
	if !ok {
		selectionText = contrastText(selection)
	}
	muted, ok := p.color("muted", "color8")
	if !ok {
		muted = fg.WithAlpha(0.55)
	}

	// Pick the card/surface color. An explicitly declared semantic "surface"
	// always wins. "lighter_background" is accepted only when it is a subtle
	// step from the background: many themes alias it to color8 (the ANSI
	// "bright black" used for comments), which is far too light to be a
	// surface and would make cards and tab strips glare against the chrome.
	surface := mix(bg, fg, 0.10)
	switch {
	case p.hasRaw("surface"):
		if c, ok := p.Colors["surface"]; ok {
			surface = c
		}
	case p.hasRaw("lighter_background"):
		if c, ok := p.Colors["lighter_background"]; ok &&
			abs32(luminance(c)-luminance(bg)) <= maxSurfaceStep {
			surface = c
		}
	}

	chrome := bg
	modal := bg
	if dark {
		chrome = mix(bg, fg, 0.08)
		modal = chrome
	}

	thumb := mix(bg, fg, 0.85)
	if !dark {
		thumb = widget.Hex(0xFFFFFF)
	}

	return tasteful.ColorScheme{
		Background:      bg,
		Surface:         surface,
		SurfaceVariant:  mix(surface, fg, 0.06),
		SurfaceHover:    mix(surface, fg, 0.10),
		CardHover:       mix(surface, fg, 0.14),
		Text:            fg,
		TextSecondary:   mix(fg, bg, 0.35),
		Accent:          accent,
		AccentStrong:    accentStrong(accent, dark),
		AccentText:      contrastText(accent),
		RowSelected:     selection,
		RowSelectedText: selectionText,
		Danger:          red,
		DangerBg:        red.WithAlpha(0.12),
		DangerBorder:    red.WithAlpha(0.40),
		InputBg:         mix(bg, fg, 0.04),
		InputBorder:     mix(bg, fg, 0.18),
		ControlBg:       mix(surface, fg, 0.06),
		ModalBg:         modal,
		Backdrop:        widget.RGBA(0, 0, 0, backdropAlpha(dark)),
		ThumbnailBorder: fg.WithAlpha(0.20),
		Divider:         mix(bg, muted, 0.45),
		SwitchOff:       mix(bg, fg, 0.32),
		SwitchThumb:     thumb,
		Chrome:          chrome,
		FramePurple:     accent,
		FramePurpleSoft: accent.WithAlpha(0.14),
		SyncOK:          green,
		SyncBusy:        yellow,
		SyncError:       red,
	}
}

// Theme converts the palette into a Tasteful theme.
func (p *Palette) Theme() *tasteful.Theme {
	return tasteful.FromScheme(p.Scheme(), p.dark())
}

func backdropAlpha(dark bool) float32 {
	if dark {
		return 0.5
	}
	return 0.35
}

// accentStrong pushes the accent away from the background so it reads as an
// emphasised variant: lighter in dark themes, darker in light ones.
func accentStrong(accent widget.Color, dark bool) widget.Color {
	if dark {
		return mix(accent, widget.Hex(0xFFFFFF), 0.25)
	}
	return mix(accent, widget.Hex(0x000000), 0.15)
}

// mix blends a towards b by t (0..1), keeping a's alpha.
func mix(a, b widget.Color, t float32) widget.Color {
	t = clamp01(t)
	return widget.RGBA(
		a.R+(b.R-a.R)*t,
		a.G+(b.G-a.G)*t,
		a.B+(b.B-a.B)*t,
		a.A+(b.A-a.A)*t,
	)
}

// maxSurfaceStep bounds how far (in relative luminance) an explicit
// lighter_background may sit from the background and still be treated as a
// surface. Anything further away is an ANSI highlight color, not a surface.
const maxSurfaceStep = 0.10

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// contrastText returns black or white, whichever reads better on bg.
func contrastText(bg widget.Color) widget.Color {
	white := widget.Hex(0xFFFFFF)
	black := widget.Hex(0x111111)
	if contrastRatio(bg, white) >= contrastRatio(bg, black) {
		return white
	}
	return black
}

func contrastRatio(a, b widget.Color) float32 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func luminance(c widget.Color) float32 {
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

func linear(v float32) float32 {
	if v <= 0.03928 {
		return v / 12.92
	}
	return float32(math.Pow(float64((v+0.055)/1.055), 2.4))
}
