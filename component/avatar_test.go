package component

import (
	"image"
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// isBlankImage reports whether the image is entirely transparent.
func isBlankImage(img *image.RGBA) bool {
	if img == nil {
		return true
	}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				return false
			}
		}
	}
	return true
}

func TestAvatarInitials(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"single word", "Ada", "A"},
		{"two words", "Ada Lovelace", "AL"},
		{"three words keeps first two", "Alan Mathison Turing", "AM"},
		{"empty", "", ""},
		{"whitespace", "   ", ""},
		{"lowercase preserved by helper", "grace hopper", "gh"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := initialsOf(tc.in); got != tc.want {
				t.Errorf("initialsOf(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestAvatarLayoutSize(t *testing.T) {
	ctx := widget.NewContext()
	a := Avatar(tasteful.New(), AvatarInitials("Ada Lovelace"))
	size := a.Layout(ctx, geometry.Loose(geometry.Sz(100, 100)))
	if size.Width != avatarDefaultSize || size.Height != avatarDefaultSize {
		t.Errorf("default size = %vx%v, want %vx%v", size.Width, size.Height, avatarDefaultSize, avatarDefaultSize)
	}

	big := Avatar(tasteful.New(), AvatarInitials("Ada"), AvatarSize(48))
	size = big.Layout(ctx, geometry.Loose(geometry.Sz(100, 100)))
	if size.Width != 48 || size.Height != 48 {
		t.Errorf("custom size = %vx%v, want 48x48", size.Width, size.Height)
	}

	// A zero or negative size falls back to the default.
	zero := Avatar(tasteful.New(), AvatarInitials("Ada"), AvatarSize(0))
	size = zero.Layout(ctx, geometry.Loose(geometry.Sz(100, 100)))
	if size.Width != avatarDefaultSize {
		t.Errorf("zero size = %v, want %v", size.Width, avatarDefaultSize)
	}
}

func TestAvatarAccessibility(t *testing.T) {
	acc, ok := Avatar(tasteful.New(), AvatarInitials("Ada Lovelace")).(a11y.Accessible)
	if !ok {
		t.Fatal("Avatar does not implement a11y.Accessible")
	}
	if acc.AccessibilityRole() != a11y.RoleImage {
		t.Errorf("role = %v, want RoleImage", acc.AccessibilityRole())
	}
	if got := acc.AccessibilityLabel(); got != "AL" {
		t.Errorf("label = %q, want %q (defaults to initials)", got, "AL")
	}
	if acts := acc.AccessibilityActions(); len(acts) != 0 {
		t.Errorf("actions = %v, want none", acts)
	}

	// An explicit label wins over the initials.
	labelled, _ := Avatar(tasteful.New(), AvatarInitials("Ada"), AvatarLabel("Ada Lovelace")).(a11y.Accessible)
	if got := labelled.AccessibilityLabel(); got != "Ada Lovelace" {
		t.Errorf("label = %q, want %q", got, "Ada Lovelace")
	}
}

func TestAvatarNilThemeIsSafe(t *testing.T) {
	ctx := widget.NewContext()
	a := Avatar(nil, AvatarInitials("Ada"))
	size := a.Layout(ctx, geometry.Loose(geometry.Sz(100, 100)))
	if size.Width <= 0 || size.Height <= 0 {
		t.Fatalf("nil-theme avatar size = %v, want positive", size)
	}
}

func TestAvatarRendersNotBlank(t *testing.T) {
	themes := []struct {
		name string
		th   *tasteful.Theme
	}{
		{"light", tasteful.New()},
		{"dark", tasteful.NewDark()},
	}
	for _, tc := range themes {
		t.Run(tc.name, func(t *testing.T) {
			a := Avatar(tc.th, AvatarInitials("Ada Lovelace"), AvatarSize(48))
			r := offscreen.NewRenderer(80, 80, offscreen.WithTheme(tc.th.AsTheme()))
			r.Render(primitives.Box(a))
			if isBlankImage(r.Image()) {
				t.Error("avatar render is blank")
			}
		})
	}
}
