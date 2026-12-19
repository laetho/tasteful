package component

import (
	"time"

	"image"
	"strings"
	"testing"

	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

func newTestTextArea(t *testing.T, opts ...TextAreaOption) *TextAreaWidget {
	t.Helper()
	return TextArea(tasteful.New(), opts...)
}

func areaKey(key event.Key, r rune, shift bool) *event.KeyEvent {
	var mods event.Modifiers
	if shift {
		mods = event.ModShift
	}
	return event.NewKeyEvent(event.KeyPress, key, r, mods)
}

func TestTextAreaEnterInsertsNewline(t *testing.T) {
	sig := state.NewSignal[string]("hi")
	ta := newTestTextArea(t, TextAreaValue(sig))
	ta.SetFocused(true)
	if !ta.Event(nil, areaKey(event.KeyEnter, 0, false)) {
		t.Fatal("Enter was not consumed")
	}
	if got := ta.valueString(); got != "hi\n" {
		t.Errorf("value = %q, want %q (Enter should insert a newline)", got, "hi\n")
	}
	if sig.Get() != "hi\n" {
		t.Errorf("signal = %q, want %q", sig.Get(), "hi\n")
	}
}

func TestTextAreaEnterSubmitsWhenOnSubmit(t *testing.T) {
	var submitted string
	sig := state.NewSignal[string]("whoa")
	ta := newTestTextArea(t, TextAreaValue(sig), TextAreaOnSubmit(func(v string) { submitted = v }))
	ta.SetFocused(true)
	if !ta.Event(nil, areaKey(event.KeyEnter, 0, false)) {
		t.Fatal("Enter was not consumed")
	}
	if submitted != "whoa" {
		t.Errorf("submitted = %q, want %q", submitted, "whoa")
	}
}

func TestTextAreaShiftEnterInsertsNewlineWhenSubmitting(t *testing.T) {
	sig := state.NewSignal[string]("x")
	ta := newTestTextArea(t, TextAreaValue(sig), TextAreaOnSubmit(func(string) {}))
	ta.SetFocused(true)
	if !ta.Event(nil, areaKey(event.KeyEnter, 0, true)) {
		t.Fatal("Shift+Enter was not consumed")
	}
	if got := ta.valueString(); got != "x\n" {
		t.Errorf("value = %q, want %q", got, "x\n")
	}
}

func TestTextAreaEditingAndMovement(t *testing.T) {
	sig := state.NewSignal[string]("")
	ta := newTestTextArea(t, TextAreaValue(sig))
	ta.SetFocused(true)
	// Type "ab\ncd".
	for _, r := range "ab\ncd" {
		ta.Event(nil, areaKey(event.Key(0), r, false))
	}
	if got := ta.valueString(); got != "ab\ncd" {
		t.Fatalf("value = %q, want %q", got, "ab\ncd")
	}
	if ta.caret != 5 {
		t.Fatalf("caret = %d, want 5", ta.caret)
	}
	ta.Event(nil, areaKey(event.KeyHome, 0, false))
	if ta.caret != 3 {
		t.Fatalf("home caret = %d, want 3", ta.caret)
	}
	ta.Event(nil, areaKey(event.KeyEnd, 0, false))
	if ta.caret != 5 {
		t.Fatalf("end caret = %d, want 5", ta.caret)
	}
	// Backspace at the end removes the trailing rune ("ab\ncd" -> "ab\nc").
	ta.Event(nil, areaKey(event.KeyBackspace, 0, false))
	if got := ta.valueString(); got != "ab\nc" || ta.caret != 4 {
		t.Fatalf("after backspace: value=%q caret=%d", got, ta.caret)
	}
}

func TestTextAreaMaxRunes(t *testing.T) {
	sig := state.NewSignal[string]("abc")
	ta := newTestTextArea(t, TextAreaValue(sig), TextAreaMaxRunes(4))
	ta.SetFocused(true)
	ta.Event(nil, areaKey(event.Key(0), 'd', false))
	if got := ta.valueString(); got != "abcd" {
		t.Fatalf("value = %q, want %q", got, "abcd")
	}
	ta.Event(nil, areaKey(event.Key(0), 'e', false))
	if got := ta.valueString(); got != "abcd" {
		t.Fatalf("value = %q, want %q (over cap)", got, "abcd")
	}
}

func TestTextAreaValueReflectsExternalSignal(t *testing.T) {
	sig := state.NewSignal[string]("")
	ta := newTestTextArea(t, TextAreaValue(sig))
	sig.Set("external")
	if got := ta.valueString(); got != "external" {
		t.Errorf("value = %q, want %q after external signal set", got, "external")
	}
	// SetValue resets the caret to the end.
	ta.SetValue("new")
	if got := ta.valueString(); got != "new" || ta.caret != 3 {
		t.Errorf("after SetValue: value=%q caret=%d", got, ta.caret)
	}
}

func TestTextAreaLayoutGrowsWithContent(t *testing.T) {
	sig := state.NewSignal[string]("")
	ta := newTestTextArea(t, TextAreaValue(sig))
	ctx := widget.NewContext()
	empty := ta.Layout(ctx, geometry.Loose(geometry.Sz(300, 1000)))
	if empty.Height <= 0 {
		t.Fatalf("empty textarea height = %v", empty.Height)
	}
	// Multi-line content beyond the minimum should grow the field.
	sig.Set("line one\nline two\nline three\nline four\nline five\nline six")
	multi := ta.Layout(ctx, geometry.Loose(geometry.Sz(300, 1000)))
	if multi.Height <= empty.Height {
		t.Errorf("multi-line height = %v, want > %v", multi.Height, empty.Height)
	}
}

func TestTextAreaMinLines(t *testing.T) {
	// An empty (or single-line) field must still be at least minLines tall so it
	// reads as a multi-line control, not a one-line strip.
	sig := state.NewSignal[string]("")
	ta := newTestTextArea(t, TextAreaValue(sig), TextAreaMinLines(6))
	ctx := widget.NewContext()
	size := ta.Layout(ctx, geometry.Loose(geometry.Sz(320, 1000)))
	minH := 6*ta.lineH() + 2*tasteful.SpaceS // paddingTop+Bottom
	if size.Height < minH {
		t.Fatalf("empty min-lines height = %v, want >= %v", size.Height, minH)
	}
	// Contrast: without a min the field is only one line tall.
	taMin := newTestTextArea(t, TextAreaValue(state.NewSignal[string]("single")))
	one := taMin.Layout(ctx, geometry.Loose(geometry.Sz(320, 1000)))
	if one.Height >= size.Height {
		t.Fatalf("single-line field (%v) should be shorter than the min-lines field (%v)", one.Height, size.Height)
	}
}

func TestTextAreaMaxLinesCapsHeight(t *testing.T) {
	sig := state.NewSignal[string]("")
	var b strings.Builder
	for i := 0; i < 20; i++ {
		b.WriteString("line of text\n")
	}
	ta := newTestTextArea(t, TextAreaValue(sig), TextAreaMaxLines(4))
	ctx := widget.NewContext()
	sig.Set(b.String())
	size := ta.Layout(ctx, geometry.Loose(geometry.Sz(320, 1000)))
	maxH := 4*ta.lineH() + 2*tasteful.SpaceS
	if size.Height > maxH {
		t.Fatalf("capped height = %v, want <= %v", size.Height, maxH)
	}
}

func TestTextAreaDisabledNotFocusable(t *testing.T) {
	ta := newTestTextArea(t)
	ta.SetEnabled(false)
	if ta.IsFocusable() {
		t.Fatal("disabled textarea must not be focusable")
	}
}

// renderTextAreaCard renders a textarea in a fixed-width box for pixel checks.
func renderTextAreaCard(theme *tasteful.Theme, ta *TextAreaWidget) *image.RGBA {
	r := offscreen.NewRenderer(280, 220,
		offscreen.WithTheme(theme.AsTheme()),
		offscreen.WithBackground(theme.Colors.Background),
	)
	r.Render(primitives.Box(ta).Width(280))
	return r.Image()
}

// firstInkRow returns the first y in the scan band whose pixels differ from the
// field's empty surface fill, i.e. the top of the first drawn text line.
func firstInkRow(img *image.RGBA, x0, x1, y0, y1 int) int {
	fr, fg, fb, _ := img.At(img.Bounds().Dx()-15, 5).RGBA()
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			dr := int(r>>8) - int(fr>>8)
			dg := int(g>>8) - int(fg>>8)
			db := int(b>>8) - int(fb>>8)
			if dr*dr+dg*dg+db*db > 900 {
				return y
			}
		}
	}
	return -1
}

// TestTextAreaPlaceholderAlignedWithFirstLine verifies the empty placeholder is
// drawn at the first content line's position: an empty TextArea with a
// placeholder must start its text at the same top as the same TextArea whose
// value is that placeholder text.
func TestTextAreaPlaceholderAlignedWithFirstLine(t *testing.T) {
	theme := tasteful.New()
	const text = "System prompt for this agent…"

	empty := TextArea(theme, TextAreaPlaceholder(text), TextAreaMinLines(8))
	filled := TextArea(theme, TextAreaValue(state.NewSignal[string](text)), TextAreaMinLines(8))

	// The placeholder uses the first line's top, which is the content top.
	content := geometry.NewRect(12, 8, 200, 200)
	if got, want := empty.lineTop(content, 0), content.Min.Y; got != want {
		t.Fatalf("first line top = %v, want content top %v", got, want)
	}

	placeholderTop := firstInkRow(renderTextAreaCard(theme, empty), 14, 260, 10, 90)
	contentTop := firstInkRow(renderTextAreaCard(theme, filled), 14, 260, 10, 90)
	if placeholderTop < 0 || contentTop < 0 {
		t.Fatalf("could not measure text top (placeholder=%d content=%d)", placeholderTop, contentTop)
	}
	if placeholderTop != contentTop {
		t.Fatalf("placeholder top = %d, first content line top = %d; want equal", placeholderTop, contentTop)
	}
}

// TestTextAreaKeyPreHandlerIntercepts shows a completion popup can take over
// Up/Down/Enter/Escape while open and fall back to normal editing otherwise.
func TestTextAreaKeyPreHandlerIntercepts(t *testing.T) {
	sig := state.NewSignal[string]("hi")
	ta := newTestTextArea(t, TextAreaValue(sig))
	ta.SetFocused(true)

	// With the hook installed and returning true, Enter is consumed and neither
	// inserts a newline nor submits.
	consumed := false
	ta.SetKeyPreHandler(func(_ widget.Context, ke *event.KeyEvent) bool {
		if ke.Key == event.KeyEnter {
			consumed = true
			return true
		}
		return false
	})
	if !ta.Event(nil, areaKey(event.KeyEnter, 0, false)) {
		t.Fatal("Enter should be consumed while a popup is open")
	}
	if !consumed {
		t.Fatal("pre-handler was not called for Enter")
	}
	if got := ta.valueString(); got != "hi" {
		t.Fatalf("Enter was handled by the field; value = %q, want %q", got, "hi")
	}

	// A key the popup ignores falls through to normal editing (up arrow, caret).
	ta.SetKeyPreHandler(func(widget.Context, *event.KeyEvent) bool { return false })
	if !ta.Event(nil, areaKey(event.KeyLeft, 0, false)) {
		t.Fatal("left arrow should be handled by the field")
	}
	if ta.caret != 1 {
		t.Fatalf("left arrow did not move the caret; caret = %d, want 1", ta.caret)
	}
}

func TestTextAreaCaretIndexGetSet(t *testing.T) {
	sig := state.NewSignal[string]("ab\ncd")
	ta := newTestTextArea(t, TextAreaValue(sig))
	ta.caret = 5
	if got := ta.CaretIndex(); got != 5 {
		t.Fatalf("CaretIndex = %d, want 5", got)
	}
	// Out-of-range indexes clamp to the value length.
	ta.SetCaretIndex(99)
	if got := ta.CaretIndex(); got != 5 {
		t.Fatalf("SetCaretIndex(99) -> %d, want 5", got)
	}
	ta.SetCaretIndex(-2)
	if got := ta.CaretIndex(); got != 0 {
		t.Fatalf("SetCaretIndex(-2) -> %d, want 0", got)
	}
}

func TestTextAreaReplaceRange(t *testing.T) {
	cases := []struct {
		name  string
		value string
		start int
		end   int
		ins   string
		want  string
		caret int
	}{
		{"mid", "hello world", 6, 11, "there", "hello there", 11},
		{"empty range inserts", "abc", 1, 1, "X", "aXbc", 2},
		{"replace single rune", "abcdef", 2, 3, "Z", "abZdef", 3},
		{"clamp start", "abc", -1, 2, "Z", "Zc", 1},
		{"clamp end", "abc", 0, 99, "Z", "Z", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sig := state.NewSignal[string](c.value)
			ta := newTestTextArea(t, TextAreaValue(sig))
			ta.ReplaceRange(c.start, c.end, c.ins)
			if got := ta.valueString(); got != c.want {
				t.Fatalf("value = %q, want %q", got, c.want)
			}
			if ta.caret != c.caret {
				t.Fatalf("caret = %d, want %d", ta.caret, c.caret)
			}
			if sig.Get() != c.want {
				t.Fatalf("signal = %q, want %q", sig.Get(), c.want)
			}
		})
	}
}

func TestTextAreaReplaceRangeRespectsMaxRunes(t *testing.T) {
	sig := state.NewSignal[string]("abc")
	ta := newTestTextArea(t, TextAreaValue(sig), TextAreaMaxRunes(4))
	// Replacing the whole value with a longer string caps the result at maxRunes.
	ta.ReplaceRange(0, 3, "12345")
	if got := ta.valueString(); got != "1234" {
		t.Fatalf("value = %q, want %q (capped)", got, "1234")
	}
}

func TestTextAreaCaretXYAnchorsToContent(t *testing.T) {
	sig := state.NewSignal[string]("hi")
	ta := newTestTextArea(t, TextAreaValue(sig))
	ta.SetBounds(geometry.NewRect(10, 20, 200, 60))
	// Empty lines fall back to the content origin (bounds inset by the field
	// padding).
	ta.caret = 0
	x, y := ta.CaretXY()
	content := ta.contentRect()
	if x != content.Min.X || y != content.Min.Y {
		t.Fatalf("CaretXY = (%v,%v), want content origin (%v,%v)", x, y, content.Min.X, content.Min.Y)
	}
}

func TestTextAreaSetSchemeUpdatesColors(t *testing.T) {
	ta := newTestTextArea(t)
	if ta.cs == (tasteful.ColorScheme{}) {
		t.Fatal("default color scheme should not be zero")
	}
	before := ta.cs.Surface
	ta.SetScheme(tasteful.Dark())
	if ta.cs.Surface == before {
		t.Fatal("SetScheme did not update the field's color scheme")
	}
}

func TestTextAreaSetStyleUpdatesFontAndColors(t *testing.T) {
	ta := newTestTextArea(t)
	// Default font follows the theme's body size.
	before := ta.font()
	// A themed size + the theme's colors update both.
	dark := tasteful.NewDark()
	dark.TextScale = 2
	ta.SetStyle(dark, 18)
	if ta.font() != 18 {
		t.Fatalf("SetStyle font = %v, want 18", ta.font())
	}
	if ta.cs.Surface != dark.Colors.Surface {
		t.Fatalf("SetStyle did not apply the theme colors")
	}
	if ta.font() == before {
		t.Fatal("SetStyle did not change the font size")
	}
	// Clearing the override returns to the theme body size.
	ta.SetStyle(dark, 0)
	if want := dark.FontSize(tasteful.SizeBody); ta.font() != want {
		t.Fatalf("font after clearing override = %v, want %v", ta.font(), want)
	}
}

func TestTextAreaSetMinLines(t *testing.T) {
	ta := newTestTextArea(t, TextAreaMinLines(1))
	ctx := widget.NewContext()
	lo := ta.Layout(ctx, geometry.Loose(geometry.Sz(320, 1000)))
	// Raising the minimum must re-measure and grow the field's empty height.
	ta.SetMinLines(5)
	hi := ta.Layout(ctx, geometry.Loose(geometry.Sz(320, 1000)))
	if !(hi.Height > lo.Height) {
		t.Fatalf("SetMinLines did not grow field height: lo=%v hi=%v", lo.Height, hi.Height)
	}
}

func TestTextAreaPadding(t *testing.T) {
	ta := newTestTextArea(t)
	ta.SetBounds(geometry.NewRect(10, 20, 200, 60))
	// Default padding is SpaceSM/SpaceS.
	c := ta.contentRect()
	if c.Min.X != 10+tasteful.SpaceSM || c.Min.Y != 20+tasteful.SpaceS {
		t.Fatalf("default content rect = %v, want inset by 12/8", c)
	}
	// A bare embedded field can zero the padding so the surrounding surface
	// insets the content instead.
	bare := newTestTextArea(t, TextAreaBare(), TextAreaPadding(0, 0))
	bare.SetBounds(geometry.NewRect(10, 20, 200, 60))
	c = bare.contentRect()
	if c.Min.X != 10 || c.Min.Y != 20 {
		t.Fatalf("zero-padding content rect = %v, want (10,20)", c)
	}
}

// topEdgeDarkness returns the darkest pixel brightness along the field's top edge
// band, used to detect a frame border.
func topEdgeDarkness(img *image.RGBA, x0, x1 int) int {
	min := 255
	for x := x0; x < x1; x++ {
		for y := 0; y < 4; y++ {
			r, g, b, _ := img.At(x, y).RGBA()
			v := int((r+g+b)/3) >> 8
			if v < min {
				min = v
			}
		}
	}
	return min
}

// TestTextAreaBareNoBorder verifies the bare variant drops the frame chrome: a
// filled field paints a border along its top edge, a bare one leaves the surface
// background showing.
func TestTextAreaBareNoBorder(t *testing.T) {
	theme := tasteful.New()
	v := "hi"
	filled := renderTextAreaCard(theme, TextArea(theme, TextAreaValue(state.NewSignal[string](v)), TextAreaPadding(0, 0)))
	bare := renderTextAreaCard(theme, TextArea(theme, TextAreaValue(state.NewSignal[string](v)), TextAreaBare(), TextAreaPadding(0, 0)))
	// Sample to the right of the single "hi" line, so text does not interfere.
	f := topEdgeDarkness(filled, 140, 260)
	b := topEdgeDarkness(bare, 140, 260)
	if !(b > f+30) {
		t.Fatalf("bare top edge brightness = %d, filled = %d; want bare clearly lighter (no border)", b, f)
	}
}

// ownedTextArea embeds the TextArea the way an app wrapper does; the wrapper,
// not the embedded field, is what sits in the widget tree.
type ownedTextArea struct{ *TextAreaWidget }

// TestTextAreaClickFocusesOwner: a click must focus the tree's widget. The
// focus manager drops a focused widget it cannot find in the tree on the next
// layout, so focusing the embedded field left no caret and no typing.
func TestTextAreaClickFocusesOwner(t *testing.T) {
	owner := &ownedTextArea{newTestTextArea(t)}
	owner.SetFocusOwner(owner)
	ctx := widget.NewContext()
	size := owner.Layout(ctx, geometry.Loose(geometry.Sz(300, 200)))
	owner.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	at := geometry.Pt(10, 10)
	if !owner.Event(ctx, event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, at, at, event.ModNone)) {
		t.Fatal("click not handled")
	}
	if got := ctx.FocusedWidget(); got != owner {
		t.Fatalf("focused %T, want the owner wrapper", got)
	}
	if !owner.IsFocused() {
		t.Fatal("owner does not report focus")
	}

	plain := newTestTextArea(t)
	ctx = widget.NewContext()
	size = plain.Layout(ctx, geometry.Loose(geometry.Sz(300, 200)))
	plain.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	plain.Event(ctx, event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, at, at, event.ModNone))
	if ctx.FocusedWidget() != plain {
		t.Fatal("a TextArea without an owner should focus itself")
	}
}

// TestTextAreaCaretBlinkRepaints: a focused field keeps animation frames
// coming and marks itself for redraw when the caret's blink phase flips. Only
// invalidating a rect from Draw left the retained renderer reusing the cached
// scene, so the caret never blinked in a real window.
func TestTextAreaCaretBlinkRepaints(t *testing.T) {
	ta := newTestTextArea(t)
	ctx := widget.NewContext()
	scheduled := 0
	ctx.SetOnScheduleAnimation(func() { scheduled++ })
	size := ta.Layout(ctx, geometry.Loose(geometry.Sz(300, 200)))
	ta.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	at := geometry.Pt(10, 10)
	start := time.Unix(1000, 0)
	ctx.BeginFrame(start)
	ta.Event(ctx, event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, at, at, event.ModNone))
	if !ta.IsFocused() {
		t.Fatal("click did not focus")
	}
	if !ta.caretVisible(start) {
		t.Fatal("caret should be lit right after a click")
	}
	ta.caretShown = true // what Draw painted
	ta.SetNeedsRedraw(false)

	ta.TickAnimation(ctx)
	if scheduled == 0 {
		t.Fatal("focused field did not schedule an animation frame")
	}
	if ta.NeedsRedraw() {
		t.Fatal("repainted although the blink phase did not change")
	}
	ctx.BeginFrame(start.Add(textAreaCaretBlinkPeriod/2 + time.Millisecond))
	ta.TickAnimation(ctx)
	if !ta.NeedsRedraw() {
		t.Fatal("blink phase flipped but the field was not marked for redraw")
	}

	ta.SetFocused(false)
	ta.SetNeedsRedraw(false)
	scheduled = 0
	ta.TickAnimation(ctx)
	if scheduled != 0 || ta.NeedsRedraw() {
		t.Fatal("an unfocused field must stay idle")
	}
}
