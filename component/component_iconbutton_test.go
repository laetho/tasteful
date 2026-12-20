package component

import (
	"testing"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// TestIconButtonMeasuresItsIcon: an icon-only button is as wide as its icon
// plus the size's padding on each side, so the hover highlight frames the
// icon; a labelless ButtonIcon keeps measuring only its padding.
func TestIconButtonMeasuresItsIcon(t *testing.T) {
	data, ok := icon.DefaultRegistry().Get("close")
	if !ok {
		t.Skip("no close icon in the default registry")
	}
	theme := tasteful.New()
	ctx := widget.NewContext()
	loose := geometry.Loose(geometry.Sz(400, 100))
	got := IconButton(theme, data, 20, button.SizeOpt(button.Small)).Layout(ctx, loose)
	padX, _ := tasteful.ButtonPainter{}.ButtonPadding(button.Small)
	if want := 20 + 2*padX; got.Width != want {
		t.Fatalf("IconButton width = %v, want %v", got.Width, want)
	}
	if plain := ButtonIcon(theme, data, 20, button.SizeOpt(button.Small)).Layout(ctx, loose); plain.Width != 2*padX {
		t.Fatalf("ButtonIcon width changed: %v, want %v", plain.Width, 2*padX)
	}
}
