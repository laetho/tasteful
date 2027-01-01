package tasteful

import (
	"math"

	"github.com/gogpu/gg"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful/internal/iconhint"
)

// DrawIcon renders an icon in its original bounds. For small Phosphor icons
// it aligns thin stems to physical pixel centers before SVG rasterization.
func DrawIcon(canvas widget.Canvas, data icon.IconData, bounds geometry.Rect, color widget.Color) {
	if !bounds.IsEmpty() && data.SVGData != "" {
		// Match gogpu/ui's snapped logical bounds and the scene canvas's
		// ceil(logical * deviceScale) SVG raster size, not theme text scale.
		r := bounds.Translate(canvas.TransformOffset())
		width := math.Round(float64(r.Max.X)) - math.Round(float64(r.Min.X))
		height := math.Round(float64(r.Max.Y)) - math.Round(float64(r.Min.Y))
		scale := 1.0
		switch c := canvas.(type) {
		case interface{ DeviceScale() float32 }:
			scale = float64(c.DeviceScale())
		case interface{ Context() *gg.Context }:
			scale = c.Context().DeviceScale()
		}
		data = iconhint.Fit(data, int(math.Ceil(min(width, height)*scale)))
	}
	icon.Draw(canvas, data, bounds, color)
}
