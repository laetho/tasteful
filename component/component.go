// Package component provides Tasteful-styled convenience constructors for
// gogpu/ui widgets.
//
// Each constructor wires up the matching [tasteful] painter by default,
// so widgets render with the Tasteful design language out of the box.
// Pass a *[tasteful.Theme] (or nil for the default light palette) as the
// first argument; any painter option you pass in opts overrides the default.
//
//	btn := component.Button(tasteful.New(), button.TextOpt("Submit"))
//	chk := component.Checkbox(nil, checkbox.LabelOpt("Enabled"))
package component

import (
	"github.com/gogpu/ui/core/badge"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/progress"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// Button creates a button styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful ButtonPainter is installed as the default; a PainterOpt in
// opts overrides it.
func Button(theme *tasteful.Theme, opts ...button.Option) *button.Widget {
	painter := tasteful.ButtonPainter{Theme: theme}
	opts = append([]button.Option{button.PainterOpt(painter)}, opts...)
	return button.New(opts...)
}

// ButtonIcon creates a button with a leading vector icon and a left-aligned
// label. It is the building block for selectable rows (nav/list items) that
// read icon-then-label left-aligned, as in Open WebUI-style UIs.
//
// iconData is copied into the button's painter; a zero value draws no glyph.
// size sets the icon's edge length (0 uses the default 16px icon box). A
// PainterOpt in opts overrides the installed painter.
func ButtonIcon(theme *tasteful.Theme, iconData icon.IconData, size float32, opts ...button.Option) *button.Widget {
	painter := tasteful.ButtonPainter{Theme: theme}.WithLeadingIcon(iconData, size)
	opts = append([]button.Option{button.PainterOpt(painter)}, opts...)
	return button.New(opts...)
}

// IconButton creates an icon-only button: the icon is centred, and the button
// is measured to the icon plus the size's horizontal padding on each side, so
// its hover highlight and focus ring frame the icon. Use it instead of
// ButtonIcon with no label, which measures only its padding. A label set
// through opts is not drawn; give the button an A11yHint instead.
func IconButton(theme *tasteful.Theme, iconData icon.IconData, size float32, opts ...button.Option) *button.Widget {
	painter := tasteful.ButtonPainter{Theme: theme}.WithLeadingIcon(iconData, size).WithIconOnly()
	opts = append([]button.Option{button.PainterOpt(painter)}, opts...)
	return button.New(opts...)
}

// ButtonAligned creates a button whose label is drawn with an explicit
// alignment within its bounds (no leading icon). It is useful for rows that
// need left-aligned (or right-aligned) labels without an icon.
func ButtonAligned(theme *tasteful.Theme, align widget.TextAlign, opts ...button.Option) *button.Widget {
	painter := tasteful.ButtonPainter{Theme: theme}.WithContentAlign(align)
	opts = append([]button.Option{button.PainterOpt(painter)}, opts...)
	return button.New(opts...)
}

// ButtonDanger creates a destructive button styled with the Tasteful danger
// palette (the theme's Danger colour for the label and its hover tint, and the
// danger fill for Filled/Tonal). It reads distinctly from a normal button, so
// it is the documented way to draw a Delete/destructive action. It takes the
// same options as [Button]; a PainterOpt in opts overrides the danger painter.
func ButtonDanger(theme *tasteful.Theme, opts ...button.Option) *button.Widget {
	painter := tasteful.ButtonPainter{Theme: theme}.WithDanger()
	opts = append([]button.Option{button.PainterOpt(painter)}, opts...)
	return button.New(opts...)
}

// Checkbox creates a checkbox styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful CheckboxPainter is installed as the default; a PainterOpt in
// opts overrides it.
func Checkbox(theme *tasteful.Theme, opts ...checkbox.Option) *checkbox.Widget {
	painter := tasteful.CheckboxPainter{Theme: theme}
	opts = append([]checkbox.Option{checkbox.PainterOpt(painter)}, opts...)
	return checkbox.New(opts...)
}

// Badge creates a badge styled with the Tasteful design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful BadgePainter is installed as the default; a PainterOpt in
// opts overrides it.
func Badge(theme *tasteful.Theme, opts ...badge.Option) *badge.Widget {
	painter := tasteful.BadgePainter{Theme: theme}
	opts = append([]badge.Option{badge.PainterOpt(painter)}, opts...)
	return badge.New(opts...)
}

// Progress creates a circular progress indicator styled with the Tasteful
// design language.
//
// theme may be nil to use the default (light) Tasteful palette. The
// Tasteful ProgressPainter is installed as the default; a PainterOpt in
// opts overrides it.
func Progress(theme *tasteful.Theme, opts ...progress.Option) *progress.Widget {
	painter := tasteful.ProgressPainter{Theme: theme}
	opts = append([]progress.Option{progress.PainterOpt(painter)}, opts...)
	return progress.New(opts...)
}
