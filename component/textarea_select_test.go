package component

import (
	"testing"

	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

// fakeClipboard is a widget.ClipboardProvider for tests.
type fakeClipboard struct{ text string }

func (c *fakeClipboard) ClipboardRead() (string, error) { return c.text, nil }
func (c *fakeClipboard) ClipboardWrite(s string) error  { c.text = s; return nil }

func useFakeClipboard(t *testing.T, text string) *fakeClipboard {
	t.Helper()
	cb := &fakeClipboard{text: text}
	widget.RegisterClipboardProvider(cb)
	t.Cleanup(func() { widget.RegisterClipboardProvider(nil) })
	return cb
}

func ctrlKey(key event.Key) *event.KeyEvent {
	return event.NewKeyEvent(event.KeyPress, key, 0, event.ModCtrl)
}

// TestTextAreaPaste: Ctrl+V and Shift+Insert insert the clipboard at the
// caret, normalising line endings and dropping control characters, within
// the rune cap.
func TestTextAreaPaste(t *testing.T) {
	useFakeClipboard(t, "one\r\ntwo\x1b[31m\tthree")
	sig := state.NewSignal[string]("<>")
	ta := newTestTextArea(t, TextAreaValue(sig))
	ta.SetFocused(true)
	ta.SetCaretIndex(1)
	if !ta.Event(nil, ctrlKey(event.KeyV)) {
		t.Fatal("Ctrl+V was not consumed")
	}
	if got, want := sig.Get(), "<one\ntwo[31m\tthree>"; got != want {
		t.Fatalf("after paste = %q, want %q", got, want)
	}
	if ta.CaretIndex() != len([]rune("<one\ntwo[31m\tthree")) {
		t.Fatalf("caret = %d, not after the pasted text", ta.CaretIndex())
	}

	capped := newTestTextArea(t, TextAreaValue(state.NewSignal[string]("ab")), TextAreaMaxRunes(4))
	capped.SetFocused(true)
	capped.Event(nil, areaKey(event.KeyInsert, 0, true))
	if got := capped.valueString(); got != "abon" {
		t.Fatalf("capped paste = %q, want %q", got, "abon")
	}
}

// TestTextAreaSelectCopyCut: Ctrl+A selects everything, Ctrl+C copies it,
// typing replaces it, Shift+arrows select, Ctrl+X cuts, and a paste replaces
// the selection.
func TestTextAreaSelectCopyCut(t *testing.T) {
	cb := useFakeClipboard(t, "")
	sig := state.NewSignal[string]("hello world")
	ta := newTestTextArea(t, TextAreaValue(sig))
	ta.SetFocused(true)

	ta.Event(nil, ctrlKey(event.KeyA))
	ta.Event(nil, ctrlKey(event.KeyC))
	if cb.text != "hello world" {
		t.Fatalf("copied %q after select-all", cb.text)
	}

	// Shift+Left five times from the end selects "world"; Ctrl+X cuts it.
	ta.Event(nil, areaKey(event.KeyEnd, 0, false))
	for range 5 {
		ta.Event(nil, areaKey(event.KeyLeft, 0, true))
	}
	if ta.SelectedText() != "world" {
		t.Fatalf("selected %q, want world", ta.SelectedText())
	}
	ta.Event(nil, ctrlKey(event.KeyX))
	if cb.text != "world" || sig.Get() != "hello " {
		t.Fatalf("cut: clipboard %q, value %q", cb.text, sig.Get())
	}

	// Select "hello" and paste over it.
	ta.Event(nil, areaKey(event.KeyHome, 0, false))
	for range 5 {
		ta.Event(nil, areaKey(event.KeyRight, 0, true))
	}
	ta.Event(nil, ctrlKey(event.KeyV))
	if sig.Get() != "world " {
		t.Fatalf("paste over selection = %q", sig.Get())
	}

	// Typing replaces a selection; a plain arrow collapses it without editing.
	ta.Event(nil, ctrlKey(event.KeyA))
	ta.Event(nil, areaKey(event.KeyRight, 0, false))
	if ta.SelectedText() != "" || sig.Get() != "world " {
		t.Fatalf("arrow after select-all: selected %q, value %q", ta.SelectedText(), sig.Get())
	}
	ta.Event(nil, ctrlKey(event.KeyA))
	ta.Event(nil, areaKey(event.KeyUnknown, 'x', false))
	if sig.Get() != "x" {
		t.Fatalf("typing over a selection = %q", sig.Get())
	}

	// Backspace deletes a selection, not one more rune.
	ta.SetValue("abc")
	ta.Event(nil, areaKey(event.KeyLeft, 0, true))
	ta.Event(nil, areaKey(event.KeyBackspace, 0, false))
	if sig.Get() != "ab" {
		t.Fatalf("backspace over a selection = %q", sig.Get())
	}
	// Copy without a selection leaves the clipboard alone.
	cb.text = "keep"
	ta.Event(nil, ctrlKey(event.KeyC))
	if cb.text != "keep" {
		t.Fatalf("copy without a selection changed the clipboard to %q", cb.text)
	}
}

// TestTextAreaSubmitKeepsSelection: Enter on a submitting field submits the
// whole value and does not delete the selection first.
func TestTextAreaSubmitKeepsSelection(t *testing.T) {
	var got string
	ta := newTestTextArea(t, TextAreaValue(state.NewSignal[string]("send me")), TextAreaOnSubmit(func(v string) { got = v }))
	ta.SetFocused(true)
	ta.Event(nil, ctrlKey(event.KeyA))
	ta.Event(nil, areaKey(event.KeyEnter, 0, false))
	if got != "send me" {
		t.Fatalf("submitted %q", got)
	}
}
