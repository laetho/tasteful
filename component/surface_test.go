package component

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

func TestSurfaceVariants(t *testing.T) {
	cs := colorsOf(tasteful.New())

	plain := Surface(tasteful.New(), SurfaceChildren(fixedBox(20, 20)))
	if plain.Style().Background != cs.Surface {
		t.Fatalf("plain bg = %v, want surface", plain.Style().Background)
	}
	if plain.Style().Border.Width != 0 {
		t.Fatalf("plain border width = %v, want 0", plain.Style().Border.Width)
	}

	raised := Surface(tasteful.New(), SurfaceVariantOpt(SurfaceRaised), SurfaceChildren(fixedBox(20, 20)))
	if raised.Style().Background != cs.Surface {
		t.Fatalf("raised bg = %v, want surface", raised.Style().Background)
	}
	if raised.Style().Border.Width != 1 {
		t.Fatalf("raised border width = %v, want 1", raised.Style().Border.Width)
	}

	inset := Surface(tasteful.New(), SurfaceVariantOpt(SurfaceInset), SurfaceChildren(fixedBox(20, 20)))
	if inset.Style().Background != cs.SurfaceVariant {
		t.Fatalf("inset bg = %v, want surfaceVariant", inset.Style().Background)
	}
	if inset.Style().Border.Width != 0 {
		t.Fatalf("inset border width = %v, want 0", inset.Style().Border.Width)
	}
}

func TestSurfaceDefaultPadding(t *testing.T) {
	s := Surface(tasteful.New(), SurfaceChildren(fixedBox(10, 10)))
	size := s.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(300, 300)))
	// Default padding is SpaceM (16): 10 + 2*16 = 42 in both axes.
	if size.Width != 42 || size.Height != 42 {
		t.Fatalf("size = %v, want 42x42 (default SpaceM padding)", size)
	}
}

func TestSurfacePaddingAndGap(t *testing.T) {
	children := []widget.Widget{fixedBox(20, 10), fixedBox(20, 10)}
	s := Surface(tasteful.New(), SurfacePadding(tasteful.SpaceS), SurfaceGap(tasteful.SpaceXS), SurfaceChildren(children...))
	size := s.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(300, 300)))
	// Width 20 + 2*8 = 36. Height 10 + 4 + 10 + 2*8 = 40.
	if size.Width != 36 || size.Height != 40 {
		t.Fatalf("size = %v, want 36x40 (SpaceS pad, SpaceXS gap)", size)
	}
}

func TestSurfaceTitlePrepended(t *testing.T) {
	s := Surface(tasteful.New(), SurfaceTitle("Title"), SurfaceChildren(fixedBox(10, 10)))
	children := s.Children()
	if len(children) != 2 {
		t.Fatalf("children = %d, want 2 (title + body)", len(children))
	}
	size := s.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(300, 300)))
	if size.Height <= 10 {
		t.Fatalf("height = %v, want title + body stacked", size.Height)
	}
}
