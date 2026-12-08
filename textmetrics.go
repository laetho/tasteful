package tasteful

import (
	"sync"

	"github.com/gogpu/gg"
	"github.com/gogpu/ui/render"
	"github.com/gogpu/ui/widget"
)

// measureCanvas is the reusable offscreen canvas used to measure text with the
// same font metrics the draw path uses, so wrapping and column sizing agree
// with what is actually rendered.
type measureCanvas struct {
	sync.Mutex
	canvas widget.Canvas
}

// sharedMeasure is the process-wide measurement canvas.
var sharedMeasure measureCanvas

// withMetrics runs fn with a measurement canvas.
func withMetrics(fn func(widget.Canvas)) {
	sharedMeasure.Lock()
	defer sharedMeasure.Unlock()
	if sharedMeasure.canvas == nil {
		sharedMeasure.canvas = render.NewCanvas(gg.NewContext(1, 1), 1, 1)
	}
	fn(sharedMeasure.canvas)
}

// fitTextRunes returns the largest prefix of runes whose measured width fits
// within width, using exponential search then binary search. It returns at
// least 1 rune so progress always advances.
func fitTextRunes(runes []rune, width float32, measure func(string) float32) int {
	if len(runes) == 0 {
		return 0
	}
	lo, hi := 0, min(len(runes), 16)
	for measure(string(runes[:hi])) <= width {
		lo = hi
		if hi == len(runes) {
			return hi
		}
		hi = min(len(runes), hi*2)
	}
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if measure(string(runes[:mid])) <= width {
			lo = mid
		} else {
			hi = mid
		}
	}
	return max(1, lo)
}
