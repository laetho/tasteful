package component

import (
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// BreadcrumbItem is one step in a [Breadcrumbs] trail.
type BreadcrumbItem struct {
	// Label is the displayed text.
	Label string

	// OnClick makes the item a link. Nil renders plain text.
	OnClick func()

	// Current marks the active page; it is drawn in the primary text color
	// and is never a link.
	Current bool
}

// Breadcrumbs renders a horizontal trail of links separated by chevrons, with
// the last (current) item emphasized.
//
//	component.Breadcrumbs(theme,
//		component.BreadcrumbItem{Label: "Projects", OnClick: goProjects},
//		component.BreadcrumbItem{Label: "tasteful", OnClick: goProject},
//		component.BreadcrumbItem{Label: "Settings", Current: true},
//	)
func Breadcrumbs(theme *tasteful.Theme, items ...BreadcrumbItem) *primitives.BoxWidget {
	cs := colorsOf(theme)

	parts := make([]widget.Widget, 0, len(items)*2)
	for i, item := range items {
		if i > 0 {
			parts = append(parts, Icon(theme, "chevron_right",
				icon.Size(12),
				icon.Color(cs.TextSecondary),
			))
		}
		switch {
		case item.Current:
			parts = append(parts, primitives.Text(item.Label).FontSize(theme.FontSize(tasteful.SizeBody)).Bold().Color(cs.Text))
		case item.OnClick == nil:
			parts = append(parts, primitives.Text(item.Label).FontSize(theme.FontSize(tasteful.SizeBody)).Color(cs.TextSecondary))
		default:
			parts = append(parts, Link(theme, item.Label, item.OnClick, LinkFontSize(tasteful.SizeBody)))
		}
	}

	// Flow lays the trail out left to right and wraps whole items (a label
	// plus its separator) onto a new line when they would be clipped, instead
	// of the HBox approach that cut the last label off mid-word at narrow
	// widths. The single box wrapper keeps the public API unchanged while the
	// flow provides the wrap and per-line vertical centring.
	return primitives.Box(Flow(FlowItems(parts...), FlowGap(6)))
}
