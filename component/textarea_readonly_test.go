package component

import (
	"image"
	"testing"

	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

func TestTextAreaReadOnlyPreventsEditing(t *testing.T) {
	sig := state.NewSignal[string]("hello world")
	ta := newTestTextArea(t, TextAreaValue(sig), TextAreaReadOnly())
	ta.SetFocused(true)

	ta.Event(nil, areaKey(event.KeyUnknown, 'x', false))
	ta.Event(nil, areaKey(event.KeyEnter, 0, false))
	ta.Event(nil, areaKey(event.KeyBackspace, 0, false))
	ta.Event(nil, ctrlKey(event.KeyV))
	if got := ta.valueString(); got != "hello world" {
		t.Errorf("read-only value = %q, want unchanged", got)
	}
	if sig.Get() != "hello world" {
		t.Errorf("read-only signal = %q, want unchanged", sig.Get())
	}

	// Delete Forward must not remove the rune after the caret.
	ta.SetCaretIndex(0)
	ta.Event(nil, areaKey(event.KeyDelete, 0, false))
	if got := ta.valueString(); got != "hello world" {
		t.Errorf("read-only forward delete changed value to %q", got)
	}
}

func TestTextAreaReadOnlyAllowsSelectCopy(t *testing.T) {
	cb := useFakeClipboard(t, "")
	sig := state.NewSignal[string]("hello world")
	ta := newTestTextArea(t, TextAreaValue(sig), TextAreaReadOnly())
	ta.SetFocused(true)

	ta.Event(nil, ctrlKey(event.KeyA))
	if got := ta.SelectedText(); got != "hello world" {
		t.Fatalf("selected %q, want the whole value", got)
	}
	ta.Event(nil, ctrlKey(event.KeyC))
	if cb.text != "hello world" {
		t.Errorf("copied %q after select-all, want the whole value", cb.text)
	}

	// Shift+Left from the end selects a word; the value never changes.
	ta.Event(nil, areaKey(event.KeyEnd, 0, false))
	for range 5 {
		ta.Event(nil, areaKey(event.KeyLeft, 0, true))
	}
	if got := ta.SelectedText(); got != "world" {
		t.Errorf("selected %q, want %q", got, "world")
	}
	if sig.Get() != "hello world" {
		t.Errorf("read-only selection changed the value to %q", sig.Get())
	}
}

func TestTextAreaReadOnlyRejectsCutAndPaste(t *testing.T) {
	cb := useFakeClipboard(t, "paste-me")
	sig := state.NewSignal[string]("hello world")
	ta := newTestTextArea(t, TextAreaValue(sig), TextAreaReadOnly())
	ta.SetFocused(true)

	// Ctrl+V must not insert the clipboard.
	ta.Event(nil, ctrlKey(event.KeyV))
	if got := ta.valueString(); got != "hello world" {
		t.Errorf("read-only paste changed the value to %q", got)
	}

	// Ctrl+A then Ctrl+X must not delete the selection.
	ta.Event(nil, ctrlKey(event.KeyA))
	copyBefore := cb.text
	ta.Event(nil, ctrlKey(event.KeyX))
	if got := ta.valueString(); got != "hello world" {
		t.Errorf("read-only cut changed the value to %q", got)
	}
	if cb.text != copyBefore {
		t.Errorf("read-only cut overwrote the clipboard with %q", cb.text)
	}
}

func TestTextAreaReadOnlyFocusableButNotDimmed(t *testing.T) {
	ta := newTestTextArea(t, TextAreaValue(state.NewSignal[string]("x")), TextAreaReadOnly())
	if !ta.IsFocusable() {
		t.Fatal("a read-only field must still take focus for selection")
	}
	if !ta.IsEnabled() {
		t.Fatal("a read-only field must not be treated as disabled")
	}
}

// minBrightness returns the darkest 8-bit brightness in a scan band, 255 if all
// pixels are transparent/white.
func minBrightness(img *image.RGBA, x0, x1, y0, y1 int) int {
	min := 255
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			v := int((r + g + b) / 3 >> 8)
			if v < min {
				min = v
			}
		}
	}
	return min
}

func TestTextAreaReadOnlyNotDimmedRender(t *testing.T) {
	// In the light theme primary text is dark and disabled text is grey, so a
	// read-only field's text must be clearly darker than a disabled field's.
	theme := tasteful.New()
	const value = "read me back"
	ro := renderTextAreaCard(theme, TextArea(theme, TextAreaValue(state.NewSignal[string](value)), TextAreaReadOnly(), TextAreaPadding(0, 0)))
	disabledField := TextArea(theme, TextAreaValue(state.NewSignal[string](value)), TextAreaPadding(0, 0))
	disabledField.SetEnabled(false)
	disabled := renderTextAreaCard(theme, disabledField)

	// Scan the band where the text sits (top-left of a zero-padded box).
	const (
		x0, x1, y0, y1 = 2, 278, 2, 40
	)
	dRO, dDis := minBrightness(ro, x0, x1, y0, y1), minBrightness(disabled, x0, x1, y0, y1)
	if dRO >= dDis {
		t.Errorf("read-only text brightness = %d, want clearly darker than disabled %d (not dimmed)", dRO, dDis)
	}
}

func TestTextAreaReadOnlyNoCaretBlink(t *testing.T) {
	ta := newTestTextArea(t, TextAreaReadOnly())
	ctx := widget.NewContext()
	scheduled := 0
	ctx.SetOnScheduleAnimation(func() { scheduled++ })
	size := ta.Layout(ctx, geometry.Loose(geometry.Sz(300, 200)))
	ta.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	at := geometry.Pt(10, 10)
	ta.Event(ctx, event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, at, at, event.ModNone))
	if !ta.IsFocused() {
		t.Fatal("click did not focus the read-only field")
	}
	ta.TickAnimation(ctx)
	if scheduled != 0 {
		t.Fatal("a read-only field scheduled a caret blink frame")
	}
	if ta.caretShown {
		t.Fatal("read-only field painted the caret")
	}
}

// TestTextAreaReadOnlyPassesNavigationKeys: Tab, Escape and app shortcuts are
// not swallowed by a focused read-only field, so focus moves and dialogs close.
func TestTextAreaReadOnlyPassesNavigationKeys(t *testing.T) {
	ta := newTestTextArea(t, TextAreaValue(state.NewSignal("text")), TextAreaReadOnly())
	ta.SetFocused(true)
	if ta.Event(nil, areaKey(event.KeyTab, 0, false)) {
		t.Error("Tab consumed")
	}
	if ta.Event(nil, areaKey(event.KeyEscape, 0, false)) {
		t.Error("Escape consumed")
	}
	if ta.Event(nil, ctrlKey(event.KeyK)) {
		t.Error("Ctrl+K consumed")
	}
	if !ta.Event(nil, areaKey(event.KeyUnknown, 'x', false)) {
		t.Error("typing not swallowed")
	}
}
