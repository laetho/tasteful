package component

import (
	"image"
	"math"
	"reflect"
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// findTextContent walks a widget tree and returns the first *TextWidget whose
// content equals the given string, or nil.
func findTextContent(w widget.Widget, content string) *primitives.TextWidget {
	if tw, ok := w.(*primitives.TextWidget); ok && tw.Content() == content {
		return tw
	}
	if c, ok := w.(interface{ Children() []widget.Widget }); ok {
		for _, ch := range c.Children() {
			if found := findTextContent(ch, content); found != nil {
				return found
			}
		}
	}
	return nil
}

func TestFieldDefaultLabelIsBoldPrimary(t *testing.T) {
	theme := tasteful.New()
	box := Field(theme, FieldLabel("Workspace"), FieldControl(fixedBox(10, 10)))
	label := findTextContent(box, "Workspace")
	if label == nil {
		t.Fatal("default label not found")
	}
	st := label.Style()
	if !st.Bold {
		t.Fatal("default label must be bold")
	}
	if st.Color != theme.Colors.Text {
		t.Fatalf("default label colour = %v, want Text", st.Color)
	}
	if st.FontSize != theme.FontSize(tasteful.SizeSecondary) {
		t.Fatalf("default label font = %v, want SizeSecondary", st.FontSize)
	}
}

func TestFieldGapOption(t *testing.T) {
	theme := tasteful.New()
	box := Field(theme, FieldLabel("Workspace"), FieldControl(fixedBox(10, 10)), FieldGap(tasteful.SpaceXS))
	// The field gap default is SpaceXSM (6); FieldGap(SpaceXS) must override it
	// so gap-sensitive callers (e.g. a labelled forms row) keep a tighter step.
	if got := box.Style().Gap; got != tasteful.SpaceXS {
		t.Fatalf("FieldGap(SpaceXS) not applied: gap = %v, want %v", got, tasteful.SpaceXS)
	}
}

func TestFieldDefaultGapIsSpaceXSM(t *testing.T) {
	theme := tasteful.New()
	box := Field(theme, FieldLabel("Workspace"), FieldControl(fixedBox(10, 10)))
	if got := box.Style().Gap; got != tasteful.SpaceXSM {
		t.Fatalf("default field gap = %v, want %v", got, tasteful.SpaceXSM)
	}
}

func TestFieldQuietLabelIsRegularSecondary(t *testing.T) {
	theme := tasteful.New()
	box := Field(theme, FieldLabel("Workspace"), FieldLabelQuiet(), FieldControl(fixedBox(10, 10)))
	label := findTextContent(box, "Workspace")
	if label == nil {
		t.Fatal("quiet label not found")
	}
	st := label.Style()
	if st.Bold {
		t.Fatal("quiet label must not be bold")
	}
	if st.Color != theme.Colors.TextSecondary {
		t.Fatalf("quiet label colour = %v, want TextSecondary", st.Color)
	}
	if st.FontSize != theme.FontSize(tasteful.SizeSecondary) {
		t.Fatalf("quiet label font = %v, want SizeSecondary", st.FontSize)
	}
}

// longHint is a hint long enough to wrap to two lines at a narrow field width.
const longHint = "System prompt prepended to a run that executes as this agent."

// findHintHeight walks a widget tree and returns the drawn height of the first
// wrapped hint (a tasteful.RichText), or -1. The hint is the only wrapped prose
// in a Field, so its reported height is the height the field reserves for it.
func findHintHeight(w widget.Widget) float32 {
	// richText is unexported; match on the concrete type name.
	if t := reflect.TypeOf(w).String(); t == "*tasteful.richText" {
		if b, ok := w.(interface{ Bounds() geometry.Rect }); ok {
			return b.Bounds().Height()
		}
	}
	if c, ok := w.(interface{ Children() []widget.Widget }); ok {
		for _, ch := range c.Children() {
			if h := findHintHeight(ch); h >= 0 {
				return h
			}
		}
	}
	return -1
}

// textBandCount returns the number of horizontal bands (runs of rows) that
// contain non-transparent pixels. It is used to verify the hint's wrapped lines
// are all drawn.
func textBandCount(img *image.RGBA) int {
	b := img.Bounds()
	bands := 0
	in := false
	for y := b.Min.Y; y < b.Max.Y; y++ {
		has := false
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				has = true
				break
			}
		}
		if has && !in {
			in = true
			bands++
		} else if !has && in {
			in = false
		}
	}
	return bands
}

// TestFieldMarkerGapScalesWithTextScale guards the required marker's spacing:
// the gap must follow the theme's TextScale so the asterisk keeps a clear,
// proportional gap from the label instead of crowding/overlapping it at the
// default desktop text size. A fixed tiny gap (the old SpaceXXS) was found to
// overlap the label's last glyph once the text size was raised.
func TestFieldMarkerGapScalesWithTextScale(t *testing.T) {
	th := tasteful.New()
	if got := fieldMarkerGap(th); got != tasteful.SpaceXSM {
		t.Fatalf("scale-1 marker gap = %v, want %v", got, tasteful.SpaceXSM)
	}
	th.TextScale = 1.25
	if got, want := fieldMarkerGap(th), tasteful.SpaceXSM*1.25; math.Abs(float64(got-want)) > 1e-3 {
		t.Fatalf("scaled marker gap = %v, want %v", got, want)
	}
}

// findLabelRow returns the horizontal label row (label text + required marker)
// inside a Field, or nil.
func findLabelRow(w widget.Widget) *primitives.BoxWidget {
	b, ok := w.(*primitives.BoxWidget)
	if ok && b.ResolvedDirection() == primitives.DirectionHorizontal {
		if findTextContent(b, "*") != nil {
			return b
		}
	}
	if c, ok := w.(interface{ Children() []widget.Widget }); ok {
		for _, ch := range c.Children() {
			if found := findLabelRow(ch); found != nil {
				return found
			}
		}
	}
	return nil
}

// TestFieldRequiredMarkerUsesScaledGap verifies the Field builds the required
// marker with the scaled gap rather than a fixed tiny spacer.
func TestFieldRequiredMarkerUsesScaledGap(t *testing.T) {
	th := tasteful.New()
	box := Field(th, FieldLabel("Workspace"), FieldRequired(true), FieldControl(fixedBox(10, 10)))
	row := findLabelRow(box)
	if row == nil {
		t.Fatal("required label row not found")
	}
	if got := row.Style().Gap; got != fieldMarkerGap(th) {
		t.Fatalf("required label row gap = %v, want %v", got, fieldMarkerGap(th))
	}
}

// TestFieldHintReservesWrappedHeight verifies a long hint in a narrow Field
// wraps to two lines and the Field reserves both lines' height (so the second
// line is drawn, not clipped), while a wide Field keeps it on one line.
func TestFieldHintReservesWrappedHeight(t *testing.T) {
	theme := tasteful.New()
	long := Field(theme,
		FieldLabel("Instructions"), FieldLabelQuiet(),
		FieldHint(longHint), FieldGap(tasteful.SpaceXS),
	)
	short := Field(theme,
		FieldLabel("Instructions"), FieldLabelQuiet(),
		FieldHint("Short hint."), FieldGap(tasteful.SpaceXS),
	)
	ctx := widget.NewContext()

	// Narrow: the long hint must wrap to two lines, so its reported height is
	// two hint lines (~2 * SizeHint * 1.45) — strictly more than the short one.
	narrow := primitives.Box(long).CrossAlign(primitives.CrossAxisStretch)
	narrowSize := narrow.Layout(ctx, geometry.Loose(geometry.Sz(280, geometry.Infinity)))
	shortNarrow := primitives.Box(short).CrossAlign(primitives.CrossAxisStretch)
	shortSize := shortNarrow.Layout(ctx, geometry.Loose(geometry.Sz(280, geometry.Infinity)))

	if longWidth, hintH := narrowSize.Width, findHintHeight(narrow); hintH <= 0 {
		t.Fatalf("long hint height = %v (want > 0)", hintH)
	} else {
		lineH := theme.FontSize(tasteful.SizeHint) * 1.45
		if hintH < 2*lineH-1 {
			t.Fatalf("long hint height = %.1f, want two lines (>= %.1f)", hintH, 2*lineH)
		}
		_ = longWidth
	}
	if shortH := findHintHeight(shortNarrow); shortH <= 0 {
		t.Fatalf("short hint height = %v", shortH)
	} else if findHintHeight(narrow) <= shortH {
		t.Fatalf("long hint (%v) should be taller than the short hint (%v)", findHintHeight(narrow), shortH)
	}
	_ = shortSize

	// Wide: the long hint fits on one line, so the field is shorter than at the
	// narrow width — proving the extra height comes from wrapping, not padding.
	wide := primitives.Box(long).CrossAlign(primitives.CrossAxisStretch)
	wideSize := wide.Layout(ctx, geometry.Loose(geometry.Sz(800, geometry.Infinity)))
	if wideSize.Height >= narrowSize.Height {
		t.Fatalf("wide height = %v, want < narrow height %v (hint should not wrap wide)", wideSize.Height, narrowSize.Height)
	}

	// Draw: the narrow render must show both wrapped hint lines (the label line
	// plus two hint lines — at least three text bands).
	longBox := primitives.Box(long).CrossAlign(primitives.CrossAxisStretch)
	r := offscreen.NewRenderer(280, 200, offscreen.WithTheme(theme.AsTheme()))
	r.Render(longBox)
	if bands := textBandCount(r.Image()); bands < 3 {
		t.Fatalf("narrow field drew %d text bands, want >= 3 (label + two wrapped hint lines)", bands)
	}
}
