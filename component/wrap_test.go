package component

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// longText is a sentence long enough that it must wrap at 200px.
const longText = "This is a long body message that should wrap onto several lines at a narrow width rather than clipping."

func TestAlertTextWrapsInsteadOfOverflowing(t *testing.T) {
	theme := tasteful.New()
	a := Alert(theme, AlertText(longText))

	narrow := a.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(200, 1000)))
	wide := a.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(900, 1000)))

	if narrow.Width > 200 {
		t.Errorf("alert width = %v, want <= 200 (did not clamp)", narrow.Width)
	}
	if narrow.Height <= wide.Height {
		t.Errorf("alert narrow height = %v, want > wide height %v (text should wrap)", narrow.Height, wide.Height)
	}
}

func TestCardTextWrapsInsteadOfOverflowing(t *testing.T) {
	theme := tasteful.New()
	c := Card(theme, CardBody(
		primitives.Text(longText).FontSize(tasteful.SizeSecondary).Color(theme.Colors.TextSecondary),
	))

	narrow := c.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(200, 1000)))
	wide := c.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(900, 1000)))

	if narrow.Width > 200 {
		t.Errorf("card width = %v, want <= 200 (did not clamp)", narrow.Width)
	}
	if narrow.Height <= wide.Height {
		t.Errorf("card narrow height = %v, want > wide height %v (text should wrap)", narrow.Height, wide.Height)
	}
}
