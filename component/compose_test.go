package component_test

import (
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/component"
)

func ctx() widget.Context { return widget.NewContext() }

func TestDividerLayout(t *testing.T) {
	theme := tasteful.New()
	c := ctx()

	horizontal := component.Divider(theme)
	if got := horizontal.Layout(c, geometry.Loose(geometry.Sz(200, 20))); got.Width != 200 || got.Height != 1 {
		t.Fatalf("horizontal divider = %v, want 200x1", got)
	}

	short := component.Divider(theme, component.DividerLength(80), component.DividerThickness(2))
	if got := short.Layout(c, geometry.Loose(geometry.Sz(200, 20))); got.Width != 80 || got.Height != 2 {
		t.Fatalf("fixed divider = %v, want 80x2", got)
	}

	vertical := component.Divider(theme, component.DividerOrientationOpt(component.DividerVertical))
	if got := vertical.Layout(c, geometry.Loose(geometry.Sz(200, 20))); got.Width != 1 || got.Height != 20 {
		t.Fatalf("vertical divider = %v, want 1x20", got)
	}

	unbounded := component.Divider(theme)
	got := unbounded.Layout(c, geometry.Constraints{
		MaxWidth:  geometry.Infinity,
		MaxHeight: geometry.Infinity,
	})
	if got.Width != 120 || got.Height != 1 {
		t.Fatalf("unbounded divider = %v, want 120x1 fallback", got)
	}
}

func TestCardStyleAndChildren(t *testing.T) {
	theme := tasteful.New()

	card := component.Card(theme,
		component.CardTitle("Title"),
		component.CardBody(primitives.Text("Body")),
		component.CardActions(primitives.Text("OK")),
	)

	style := card.Style()
	if style.Radius != tasteful.Radii().M {
		t.Errorf("radius = %v, want %v", style.Radius, tasteful.Radii().M)
	}
	if style.Background != theme.Colors.Surface {
		t.Errorf("background = %v, want surface", style.Background)
	}
	if len(card.Children()) != 3 {
		t.Errorf("children = %d, want 3 (title, body, actions)", len(card.Children()))
	}

	padded := component.Card(theme, component.CardPadding(4))
	if got := padded.Style().Padding.Top; got != 4 {
		t.Errorf("padding top = %v, want 4", got)
	}

	flat := component.Card(theme, component.CardBorder(false), component.CardShadow(0))
	if flat.Style().Border.Width != 0 {
		t.Errorf("flat card border width = %v, want 0", flat.Style().Border.Width)
	}
}

func TestAlertVariantsRender(t *testing.T) {
	theme := tasteful.New()

	for _, variant := range []component.AlertVariant{
		component.AlertInfo,
		component.AlertSuccess,
		component.AlertWarning,
		component.AlertDanger,
	} {
		alert := component.Alert(theme,
			component.AlertVariantOpt(variant),
			component.AlertTitle("Title"),
			component.AlertText("Body"),
			component.AlertDismissible(func() {}),
		)
		if alert == nil || len(alert.Children()) == 0 {
			t.Fatalf("variant %d produced an empty alert", variant)
		}
	}
}

func TestTagRemovable(t *testing.T) {
	theme := tasteful.New()

	plain := component.Tag(theme, "Label")
	if got := len(plain.Children()[0].Children()); got != 1 {
		t.Fatalf("plain tag inner children = %d, want 1", got)
	}

	removable := component.Tag(theme, "Label", component.TagRemovable(func() {}))
	if got := len(removable.Children()[0].Children()); got != 2 {
		t.Fatalf("removable tag inner children = %d, want 2", got)
	}

	if got := removable.Style().Radius; got != tasteful.Radii().Full {
		t.Errorf("tag radius = %v, want pill radius", got)
	}
}

func TestSkeletonLayout(t *testing.T) {
	theme := tasteful.New()
	c := ctx()

	circle := component.Skeleton(theme, component.SkeletonCircle(), component.SkeletonSize(40))
	if got := circle.Layout(c, geometry.Loose(geometry.Sz(200, 200))); got.Width != 40 || got.Height != 40 {
		t.Fatalf("circle skeleton = %v, want 40x40", got)
	}

	lines := component.Skeleton(theme, component.SkeletonLines(3), component.SkeletonHeight(10), component.SkeletonGap(8))
	if got := lines.Layout(c, geometry.Loose(geometry.Sz(200, 200))); got.Height != 46 || got.Width != 200 {
		t.Fatalf("3-line skeleton = %v, want 200x46", got)
	}
}

func TestLinkAccessibility(t *testing.T) {
	theme := tasteful.New()

	link := component.Link(theme, "Open", func() {})
	acc, ok := link.(a11y.Accessible)
	if !ok {
		t.Fatal("link does not implement a11y.Accessible")
	}
	if got := acc.AccessibilityRole(); got != a11y.RoleLink {
		t.Errorf("role = %v, want link", got)
	}
	if got := acc.AccessibilityLabel(); got != "Open" {
		t.Errorf("label = %q, want Open", got)
	}

	if got := link.Layout(ctx(), geometry.Loose(geometry.Sz(500, 100))); got.Width <= 0 || got.Height <= 0 {
		t.Fatalf("link size = %v, want non-zero", got)
	}
}

func TestBreadcrumbsShape(t *testing.T) {
	theme := tasteful.New()

	bar := component.Breadcrumbs(theme,
		component.BreadcrumbItem{Label: "Home", OnClick: func() {}},
		component.BreadcrumbItem{Label: "Library", OnClick: func() {}},
		component.BreadcrumbItem{Label: "Current", Current: true},
	)

	// The parts are carried by a single Flow child. Three items plus a
	// chevron separator before each item after the first.
	if got := len(bar.Children()); got != 1 {
		t.Fatalf("breadcrumb container children = %d, want 1 (the flow)", got)
	}
	if got := len(bar.Children()[0].Children()); got != 5 {
		t.Fatalf("breadcrumb parts = %d, want 5", got)
	}
}

func TestCompositionNilTheme(t *testing.T) {
	// A nil theme must not panic; constructors fall back to the light palette.
	_ = component.Divider(nil)
	_ = component.Card(nil, component.CardTitle("T"))
	_ = component.Alert(nil, component.AlertTitle("T"))
	_ = component.Tag(nil, "tag")
	_ = component.Skeleton(nil)
	_ = component.Link(nil, "link", nil)
	_ = component.Breadcrumbs(nil, component.BreadcrumbItem{Label: "Home", Current: true})
}
