//go:build !js

package main

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

// TestResponsiveRowColumns verifies the wrapping equal-width row chooses its
// column count from the available width: three children sit side by side when
// the column is wide and stack when it is narrow, instead of clipping.
func TestResponsiveRowColumns(t *testing.T) {
	children := []widget.Widget{
		primitives.Text("A"),
		primitives.Text("B"),
		primitives.Text("C"),
	}

	cases := []struct {
		name     string
		width    float32
		wantCols int
		wantRows int
	}{
		{"wide", 1200, 3, 1},
		{"medium", 600, 2, 2},
		{"narrow", 400, 1, 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			row := newResponsiveRow(200, 16, children...)
			ctx := widget.NewContext()
			row.Layout(ctx, geometry.Loose(geometry.Sz(tc.width, 9000)))

			// Group children by their row (y coordinate).
			rows := map[float32][]geometry.Rect{}
			for _, ch := range children {
				b, ok := ch.(interface{ Bounds() geometry.Rect })
				if !ok {
					t.Fatalf("child %T has no bounds", ch)
				}
				bb := b.Bounds()
				rows[bb.Min.Y] = append(rows[bb.Min.Y], bb)
			}
			if got := len(rows); got != tc.wantRows {
				t.Fatalf("rows = %d, want %d (cols=%d)", got, tc.wantRows, tc.wantCols)
			}

			for y, rowBounds := range rows {
				// No child may escape the available width.
				for _, bb := range rowBounds {
					if bb.Max.X > tc.width+0.5 {
						t.Fatalf("row at y=%v child escapes width: max.X=%v > %v", y, bb.Max.X, tc.width)
					}
				}
				// The first rows are full; only the last may be partial.
				full := len(children)/tc.wantCols*tc.wantCols == len(children)
				if full && len(rowBounds) != tc.wantCols {
					t.Fatalf("row at y=%v has %d children, want %d", y, len(rowBounds), tc.wantCols)
				}
			}
		})
	}
}
