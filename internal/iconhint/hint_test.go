package iconhint_test

import (
	"math"
	"sync"
	"testing"

	"github.com/gogpu/gg"
	"github.com/laetho/tasteful/icons/phosphor"
	"github.com/laetho/tasteful/internal/iconhint"
)

func TestPhosphorPathVariants(t *testing.T) {
	for _, name := range phosphor.Names() {
		d, _ := phosphor.Set.Get(name)
		if !iconhint.Eligible(d) {
			continue
		}
		for _, size := range []int{12, 16, 18, 21, 24} {
			fitted := iconhint.Fit(d, size)
			p, err := gg.ParseSVGPath(fitted.SVGData)
			if err != nil || p.NumVerbs() != len(d.Ops) {
				t.Fatalf("%s at %dpx: invalid path: %v", name, size, err)
			}
			i := 0
			p.Iterate(func(_ gg.PathVerb, coords []float64) {
				for j, v := range coords {
					delta := math.Abs(v-float64(d.Ops[i].Params[j])) * float64(size) / phosphor.ViewBox
					if delta > 0.5001 {
						t.Fatalf("%s at %dpx: moved %f pixels", name, size, delta)
					}
				}
				i++
			})
		}
	}
}

func TestConcurrentDrawKeepsSourcePaths(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Go(func() {
			d, _ := phosphor.Set.Get("arrow-up")
			fitted := iconhint.Fit(d, 16+i%3*2)
			if fitted.SVGData == d.SVGData || iconhint.Fit(d, 32).SVGData != d.SVGData {
				t.Error("incorrect path variant")
			}
		})
	}
	wg.Wait()
	for _, name := range []string{"gear", "magnifying-glass", "code", "x"} {
		d, _ := phosphor.Set.Get(name)
		if iconhint.Fit(d, 16).SVGData != d.SVGData {
			t.Errorf("modified curved or diagonal icon %s", name)
		}
	}
}
