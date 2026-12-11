package component

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// breadcrumbsParts returns the flow's laid-out parts for a Breadcrumbs widget.
func breadcrumbsParts(b *primitives.BoxWidget) []widget.Widget {
	return b.Children()[0].(*flowWidget).cfg.items
}

func TestBreadcrumbsWrapAtNarrowWidth(t *testing.T) {
	theme := tasteful.New()
	b := Breadcrumbs(theme,
		BreadcrumbItem{Label: "Home", OnClick: func() {}},
		BreadcrumbItem{Label: "Library", OnClick: func() {}},
		BreadcrumbItem{Label: "Components", Current: true},
	)

	parts := breadcrumbsParts(b)
	first, last := boundsOf(parts[0]), boundsOf(parts[len(parts)-1])

	// Narrow (120px): the trail wraps, so the last item sits on a later line
	// than the first and its bounds stay inside the width instead of clipping.
	b.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(120, 500)))
	first, last = boundsOf(parts[0]), boundsOf(parts[len(parts)-1])
	if last.Min.Y <= first.Min.Y {
		t.Fatalf("breadcrumbs did not wrap at 120px: first=%v last=%v", first, last)
	}
	if last.Max.X > 120 {
		t.Fatalf("wrapped last item overflows 120px: %v", last)
	}

	// Wide (600px): everything stays on a single line.
	b.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(600, 500)))
	first, last = boundsOf(parts[0]), boundsOf(parts[len(parts)-1])
	if last.Min.Y != first.Min.Y {
		t.Fatalf("breadcrumbs should stay on one line at 600px: first=%v last=%v", first, last)
	}
}
