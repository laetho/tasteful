package component

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// headerAction is a labelled, sized widget used to probe action layout.
func headerAction(w, h float32) widget.Widget {
	return primitives.Box().Width(w).Height(h)
}

func TestPageHeaderWide(t *testing.T) {
	act := headerAction(60, 24)
	h := PageHeader(tasteful.New(),
		PageHeaderTitle("Models"),
		PageHeaderSubtitle("Prompts and parameters for your agents."),
		PageHeaderActions(act),
	)
	size := h.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(800, 500)))
	if size.Width <= 0 || size.Height <= 0 {
		t.Fatalf("header size = %v, want positive", size)
	}
	// With plenty of width, the action is placed to the right of the title line,
	// so it is horizontally offset from the left edge.
	if b := boundsOf(act); b.Min.X < 600 {
		t.Fatalf("wide header action at x=%v, want right-aligned", b.Min.X)
	}
}

func TestPageHeaderWrapsActionsWhenNarrow(t *testing.T) {
	act := headerAction(60, 24)
	h := PageHeader(tasteful.New(),
		PageHeaderTitle("Models"),
		PageHeaderActions(act),
	)
	// Narrow: the action alone (60 + gap) does not fit beside the title.
	size := h.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(120, 500)))
	if size.Height <= 0 {
		t.Fatalf("header size = %v, want positive", size)
	}
	// The action wraps below the title, so it starts at the left edge.
	if b := boundsOf(act); b.Min.X != 0 {
		t.Fatalf("narrow header action at x=%v, want 0 (wrapped below)", b.Min.X)
	}
}

func TestPageHeaderTitleSubtitleStacked(t *testing.T) {
	h := PageHeader(tasteful.New(),
		PageHeaderTitle("Models"),
		PageHeaderSubtitle("A subtitle line."),
	)
	// Subtitle rendered on a second line => height exceeds a single title.
	size := h.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(600, 500)))
	if size.Height <= 2*tasteful.SizeHeading {
		t.Fatalf("header height = %v, want title + subtitle stacked", size.Height)
	}
}

func TestPageHeaderBelowSlot(t *testing.T) {
	below := headerAction(200, 30)
	h := PageHeader(tasteful.New(),
		PageHeaderTitle("Models"),
		PageHeaderBelow(below),
	)
	size := h.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(600, 500)))
	bb := boundsOf(below)
	if bb.Min.Y <= 0 {
		t.Fatalf("below slot at y=%v, want under the title", bb.Min.Y)
	}
	// The below slot height is added to the total.
	if size.Height < bb.Max.Y {
		t.Fatalf("header height %v shorter than below slot bottom %v", size.Height, bb.Max.Y)
	}
}

func TestPanelHeaderTitleAndClose(t *testing.T) {
	var closed bool
	ph := PanelHeader(tasteful.New(), "Inspector", PanelHeaderClose(func() { closed = true }))
	size := ph.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(300, 60)))
	if size.Width <= 0 || size.Height <= 0 {
		t.Fatalf("panel header size = %v, want positive", size)
	}
	if closed {
		t.Fatal("close should not fire on construction")
	}
}

func TestPanelHeaderActions(t *testing.T) {
	act := headerAction(40, 20)
	ph := PanelHeader(tasteful.New(), "Inspector", PanelHeaderActions(act))
	ph.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(300, 60)))
	// The action is placed after the title, pushed to the right by the spacer.
	if b := boundsOf(act); b.Min.X <= 0 {
		t.Fatalf("panel header action at x=%v, want pushed right", b.Min.X)
	}
}
