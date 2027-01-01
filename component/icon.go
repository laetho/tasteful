package component

import (
	"html"
	"strconv"

	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
	"github.com/laetho/tasteful/internal/iconhint"
)

// Icon size constants mirror a compact four-step scale (sm/md/lg/xl), expressed in
// logical pixels at the default 16px root size.
const (
	IconSizeSM float32 = 14 // ~0.875rem — visual default
	IconSizeMD float32 = 16 // ~1rem
	IconSizeLG float32 = 18 // ~1.125rem
	IconSizeXL float32 = 21 // ~1.3125rem
)

// IconSet is a source of named vector icons.
//
// Any value with a Get method satisfies it, including *[icon.Registry]
// (gogpu/ui's built-in set), the bundled Phosphor set, and application-defined
// sets. Implement [NamedIconSet] as well to allow merging via
// [MergeIconSets].
type IconSet interface {
	// Get returns the icon registered under name.
	Get(name string) (icon.IconData, bool)
}

// NamedIconSet is an [IconSet] that can enumerate its icons.
type NamedIconSet interface {
	IconSet

	// Names returns every icon name in the set.
	Names() []string
}

// Icon renders a named icon from the gogpu/ui built-in set (Close, Check,
// ChevronDown, Search, Settings, Menu, ArrowBack, Add, Delete, Play, ...).
//
// The icon defaults to the theme's text color; pass icon.Color to override
// it and icon.Size to change the size (default 24).
//
//	component.Icon(theme, "check", icon.Size(component.IconSizeLG))
//
// Unknown names render nothing but still occupy the requested size.
func Icon(theme *tasteful.Theme, name string, opts ...icon.IconOption) widget.Widget {
	return IconFrom(theme, icon.DefaultRegistry(), name, opts...)
}

// IconFrom renders a named icon from set.
//
//	set := component.MergeIconSets(icon.DefaultRegistry(), phosphor.Set)
//	component.IconFrom(theme, phosphor.Set, "check", icon.Size(20))
//
// A nil set falls back to the gogpu/ui built-in set.
func IconFrom(theme *tasteful.Theme, set IconSet, name string, opts ...icon.IconOption) widget.Widget {
	if set == nil {
		set = icon.DefaultRegistry()
	}
	data, _ := set.Get(name)
	return IconFromData(theme, data, opts...)
}

// IconFromData renders a specific [icon.IconData] value, bypassing any set
// lookup. It is useful when the icon data is produced at runtime.
func IconFromData(theme *tasteful.Theme, data icon.IconData, opts ...icon.IconOption) widget.Widget {
	all := make([]icon.IconOption, 0, len(opts)+1)
	all = append(all, icon.Color(iconTextColor(theme)))
	all = append(all, opts...)
	w := icon.NewIcon(data, all...)
	if iconhint.Eligible(data) {
		return &hintedIcon{w}
	}
	return w
}

// Keep the native widget's layout, color signal, and accessibility behavior.
// Only the draw step knows the actual constrained bounds and display scale.
type hintedIcon struct{ *icon.IconWidget }

func (w *hintedIcon) Draw(_ widget.Context, canvas widget.Canvas) {
	if w.IsVisible() {
		tasteful.DrawIcon(canvas, w.Data(), w.Bounds(), w.IconColor())
	}
}

// IconSVG returns the icon as standalone SVG markup, or "" when the data
// carries no path information. SVGXML icons are returned verbatim; SVGData
// icons are wrapped in an <svg> element using the icon's own viewBox.
func IconSVG(data icon.IconData) string {
	if len(data.SVGXML) > 0 {
		return string(data.SVGXML)
	}
	if data.SVGData == "" {
		return ""
	}
	vb := data.ViewBox
	if vb <= 0 {
		vb = 24
	}
	n := strconv.FormatFloat(float64(vb), 'g', -1, 32)
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ` + n + ` ` + n +
		`" fill="currentColor"><path d="` + html.EscapeString(data.SVGData) + `"/></svg>`
}

// MergeIconSets builds a new, extensible registry containing every icon from
// sets. Later sets win when names collide, so a custom set can override a
// built-in one. Sets that do not implement [NamedIconSet] are skipped.
func MergeIconSets(sets ...IconSet) *icon.Registry {
	reg := icon.NewRegistry()
	for _, set := range sets {
		named, ok := set.(NamedIconSet)
		if !ok {
			continue
		}
		for _, name := range named.Names() {
			if data, ok := set.Get(name); ok {
				reg.Register(data)
			}
		}
	}
	return reg
}

// iconTextColor returns the theme's text color, falling back to the light
// palette when theme is nil (matching the painter constructors).
func iconTextColor(theme *tasteful.Theme) widget.Color {
	if theme == nil {
		return tasteful.Light().Text
	}
	return theme.Colors.Text
}
