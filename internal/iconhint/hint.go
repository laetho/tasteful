// Package iconhint fits thin strokes of bundled filled icons to the raster grid.
package iconhint

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/gogpu/ui/icon"
)

// Phosphor Regular uses 16-unit strokes on a 256-unit square. At 16px a
// stroke centred on an integer falls across two pixels at half intensity.
// Only hint small rasters where these strokes are about one pixel wide.
const (
	viewBox   = 256
	stroke    = 16
	minPixels = 12
	maxPixels = 24
)

type outline struct {
	ops      []icon.PathOp
	centers  [2][]float64
	mu       sync.Mutex
	variants [maxPixels - minPixels + 1]string
}

// Register only the bundled paths, rather than linking the complete artwork
// into apps that don't import the icon set. Never cache arbitrary caller SVGs.
var outlines sync.Map // original SVG path -> *outline

// Register indexes the paired edges once, when Phosphor parses a path.
func Register(data icon.IconData) {
	o := &outline{ops: data.Ops}
	for axis := range o.centers {
		o.centers[axis] = stems(data.Ops, axis)
	}
	if len(o.centers[0])+len(o.centers[1]) == 0 {
		return
	}
	outlines.LoadOrStore(data.SVGData, o)
}

// Eligible reports whether a widget needs to resolve hinting at draw time.
func Eligible(data icon.IconData) bool {
	if data.ViewBox != viewBox || data.SVGData == "" || len(data.SVGXML) > 0 {
		return false
	}
	_, ok := outlines.Load(data.SVGData)
	return ok
}

// Fit keeps the original fallback ops. The SVG cache in the scene renderer
// keys on the string's backing pointer, so reuse a stable string per raster.
func Fit(data icon.IconData, pixels int) icon.IconData {
	if pixels < minPixels || pixels > maxPixels || data.ViewBox != viewBox || len(data.SVGXML) > 0 {
		return data
	}
	if v, ok := outlines.Load(data.SVGData); ok {
		o := v.(*outline)
		o.mu.Lock()
		path := &o.variants[pixels-minPixels]
		if *path == "" {
			*path = o.path(pixels)
		}
		data.SVGData = *path
		o.mu.Unlock()
	}
	return data
}

// A pair of long, parallel, opposing edges one stroke apart identifies a
// straight stem. Don't fit isolated edges, diagonals or curved outlines.
func stems(ops []icon.PathOp, axis int) []float64 {
	type edge struct{ pos, from, to float32 }
	var edges []edge
	var centers []float64
	var start, prev [2]float32
	for _, op := range ops {
		p := op.Params
		end := [2]float32{p[0], p[1]}
		switch op.Cmd {
		case icon.CmdMoveTo:
			start = end
		case icon.CmdCubicTo:
			end = [2]float32{p[4], p[5]}
		case icon.CmdQuadraticTo:
			end = [2]float32{p[2], p[3]}
		case icon.CmdClose:
			end = start
		}
		if (op.Cmd == icon.CmdLineTo || op.Cmd == icon.CmdClose) && prev[axis] == end[axis] {
			e := edge{end[axis], prev[1-axis], end[1-axis]}
			for _, other := range edges {
				if (e.to > e.from) == (other.to > other.from) || math.Abs(float64(e.pos-other.pos)) != stroke {
					continue
				}
				lo := max(min(e.from, e.to), min(other.from, other.to))
				hi := min(max(e.from, e.to), max(other.from, other.to))
				if hi-lo >= 2*stroke {
					centers = append(centers, float64(e.pos+other.pos)/2)
				}
			}
			edges = append(edges, e)
		}
		prev = end
	}
	// Leave crowded axes alone: neighbouring stems must have room for
	// their control points to move without crossing or merging details.
	slices.Sort(centers)
	centers = slices.Compact(centers)
	for i, c := range centers {
		if c < 1.5*stroke || c > viewBox-1.5*stroke || (i > 0 && c-centers[i-1] < 3*stroke) {
			return nil
		}
	}
	return centers
}

// Move the two edges of a stem and its round cap together. Taper the
// displacement to zero over one more stroke width, so adjacent coordinates
// stay ordered and the rest of the outline stays in place.
func fitCoord(x, scale float64, centers []float64) float64 {
	for _, center := range centers {
		distance := math.Abs(x - center)
		if distance < 1.5*stroke {
			shift := (math.Floor(center*scale)+0.5)/scale - center
			return x + shift*min(1, 1.5-distance/stroke)
		}
	}
	return x
}

func (o *outline) path(pixels int) string {
	// Phosphor's parsed ops have absolute coordinates, including arcs
	// lowered to Beziers. Re-encode for the canvas's filled SVG path API.
	commands := [...]struct {
		verb   byte
		coords int
	}{
		icon.CmdMoveTo: {'M', 2}, icon.CmdLineTo: {'L', 2}, icon.CmdCubicTo: {'C', 6},
		icon.CmdQuadraticTo: {'Q', 4}, icon.CmdClose: {'Z', 0},
	}
	scale := float64(pixels) / viewBox
	var b strings.Builder
	var buf [32]byte
	for _, op := range o.ops {
		cmd := commands[op.Cmd]
		b.WriteByte(cmd.verb)
		for i, v := range op.Params[:cmd.coords] {
			if i != 0 {
				b.WriteByte(' ')
			}
			x := fitCoord(float64(v), scale, o.centers[i%2])
			b.Write(strconv.AppendFloat(buf[:0], x, 'f', -1, 32))
		}
	}
	return b.String()
}
