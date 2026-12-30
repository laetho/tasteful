package component_test

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"

	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/component"
)

func TestCardHeadingLayout(t *testing.T) {
	theme := tasteful.New()
	c := ctx()

	heading := component.CardHeading(theme, "check", "Title", "A subtitle")
	got := heading.Layout(c, geometry.Loose(geometry.Sz(400, 200)))

	// The badge is 36px and the title/subtitle sit beside it, so the heading
	// must be at least the badge height tall and wide enough to hold the text.
	if got.Height < 36 {
		t.Fatalf("heading height = %v, want >= 36 (badge)", got.Height)
	}
	if got.Width < 100 {
		t.Fatalf("heading width = %v, want >= 100 (badge + text)", got.Width)
	}
}

func TestCardHeadingNilTheme(t *testing.T) {
	// A nil theme must fall back to the light palette without panicking.
	heading := component.CardHeading(nil, "check", "Title", "Subtitle")
	c := ctx()
	got := heading.Layout(c, geometry.Loose(geometry.Sz(400, 200)))
	if got.Height < 36 {
		t.Fatalf("nil-theme heading height = %v, want >= 36", got.Height)
	}
}

func TestCardHeadingChildren(t *testing.T) {
	theme := tasteful.New()
	heading := component.CardHeading(theme, "check", "Title", "Subtitle")

	// The heading is an HBox of the circular badge and the text column.
	children := heading.Children()
	if len(children) != 2 {
		t.Fatalf("children = %d, want 2 (badge + text)", len(children))
	}
	// The text column is a Box holding the title and the wrapping subtitle.
	textCol, ok := children[1].(*primitives.BoxWidget)
	if !ok {
		t.Fatalf("second child is %T, want *primitives.BoxWidget", children[1])
	}
	if len(textCol.Children()) != 2 {
		t.Fatalf("text column children = %d, want 2 (title + subtitle)", len(textCol.Children()))
	}
}
