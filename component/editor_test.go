package component

import (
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

func editorKey(key event.Key, r rune, mods event.Modifiers) *event.KeyEvent {
	return event.NewKeyEvent(event.KeyPress, key, r, mods)
}

func newTestEditor(t *testing.T, opts ...EditorOption) *EditorWidget {
	t.Helper()
	return Editor(tasteful.New(), opts...)
}

func TestEditorTypingProducesBufferAndSignal(t *testing.T) {
	sig := state.NewSignal[string]("hello")
	ed := newTestEditor(t, EditorValue(sig))
	ed.SetFocused(true)

	ed.Event(nil, editorKey(event.Key(0), '!', 0))
	if got := ed.Value(); got != "hello!" {
		t.Fatalf("buffer = %q, want %q", got, "hello!")
	}
	if got := sig.Get(); got != "hello!" {
		t.Fatalf("signal = %q, want %q", got, "hello!")
	}
}

func TestEditorUndoRedo(t *testing.T) {
	ed := newTestEditor(t)
	ed.SetFocused(true)
	ed.SetText("hello")

	ed.Event(nil, editorKey(event.Key(0), '!', 0))
	ed.Event(nil, editorKey(event.Key(0), 'x', 0))
	if got := ed.Value(); got != "hello!x" {
		t.Fatalf("buffer = %q, want %q", got, "hello!x")
	}

	if !ed.Undo() {
		t.Fatal("first undo reported nothing to undo")
	}
	if got := ed.Value(); got != "hello!" {
		t.Fatalf("after undo = %q, want %q", got, "hello!")
	}
	if !ed.Undo() {
		t.Fatal("second undo reported nothing to undo")
	}
	if got := ed.Value(); got != "hello" {
		t.Fatalf("after second undo = %q, want %q", got, "hello")
	}
	if !ed.Redo() {
		t.Fatal("redo reported nothing to redo")
	}
	if got := ed.Value(); got != "hello!" {
		t.Fatalf("after redo = %q, want %q", got, "hello!")
	}
	if !ed.Redo() {
		t.Fatal("second redo reported nothing to redo")
	}
	if got := ed.Value(); got != "hello!x" {
		t.Fatalf("after second redo = %q, want %q", got, "hello!x")
	}
}

func TestEditorSelectionDeleteAndBackspace(t *testing.T) {
	ed := newTestEditor(t)
	ed.SetFocused(true)
	ed.SetText("hello")
	ed.selAnchor, ed.selHead = 1, 4 // select "ell"
	ed.Event(nil, editorKey(event.KeyDelete, 0, 0))
	if got := ed.Value(); got != "ho" {
		t.Fatalf("after delete-selection = %q, want %q", got, "ho")
	}

	ed2 := newTestEditor(t)
	ed2.SetFocused(true)
	ed2.SetText("hello")
	ed2.selAnchor, ed2.selHead = 0, 5 // select everything
	ed2.Event(nil, editorKey(event.KeyBackspace, 0, 0))
	if got := ed2.Value(); got != "" {
		t.Fatalf("after backspace-selection = %q, want %q", got, "")
	}
}

func TestEditorArrowNavigation(t *testing.T) {
	ed := newTestEditor(t)
	ed.SetFocused(true)
	ed.SetText("abc")
	ed.SetCaretIndex(1)

	ed.Event(nil, editorKey(event.KeyRight, 0, 0))
	if got := ed.CaretIndex(); got != 2 {
		t.Fatalf("after right = %d, want 2", got)
	}
	ed.Event(nil, editorKey(event.KeyLeft, 0, 0))
	if got := ed.CaretIndex(); got != 1 {
		t.Fatalf("after left = %d, want 1", got)
	}
	ed.Event(nil, editorKey(event.KeyEnd, 0, 0))
	if got := ed.CaretIndex(); got != 3 {
		t.Fatalf("after end = %d, want 3", got)
	}
	ed.Event(nil, editorKey(event.KeyHome, 0, 0))
	if got := ed.CaretIndex(); got != 0 {
		t.Fatalf("after home = %d, want 0", got)
	}
}

func TestEditorSignalReflectsExternalWrite(t *testing.T) {
	sig := state.NewSignal[string]("")
	ed := newTestEditor(t, EditorValue(sig))
	ed.SetFocused(true)

	ed.Event(nil, editorKey(event.Key(0), 'a', 0))
	ed.Event(nil, editorKey(event.Key(0), 'b', 0))
	if got := sig.Get(); got != "ab" {
		t.Fatalf("signal after edit = %q, want %q", got, "ab")
	}

	// External write must be reflected on the next layout.
	sig.Set("external")
	ctx := widget.NewContext()
	ed.Layout(ctx, geometry.Loose(geometry.Sz(300, 400)))
	if got := ed.Value(); got != "external" {
		t.Fatalf("buffer after external signal = %q, want %q", got, "external")
	}

	// And edits after the external write propagate back to the signal.
	ed.Event(nil, editorKey(event.Key(0), '!', 0))
	if got := ed.Value(); got != "external!" {
		t.Fatalf("buffer = %q, want %q", got, "external!")
	}
	if got := sig.Get(); got != "external!" {
		t.Fatalf("signal = %q, want %q", got, "external!")
	}
}

func TestEditorReplaceRange(t *testing.T) {
	sig := state.NewSignal[string]("hello world")
	ed := newTestEditor(t, EditorValue(sig))
	ed.ReplaceRange(6, 11, "there") // "world" -> "there"
	if got := ed.Value(); got != "hello there" {
		t.Fatalf("after ReplaceRange = %q, want %q", got, "hello there")
	}
	if got := sig.Get(); got != "hello there" {
		t.Fatalf("signal = %q, want %q", got, "hello there")
	}
}

func TestEditorOnChangeFiresOncePerEdit(t *testing.T) {
	var calls int
	ed := newTestEditor(t, EditorOnChange(func(string) { calls++ }))
	ed.SetFocused(true)
	ed.Event(nil, editorKey(event.Key(0), 'a', 0))
	ed.Event(nil, editorKey(event.Key(0), 'b', 0))
	if calls != 2 {
		t.Fatalf("OnChange fired %d times for 2 edits, want 2", calls)
	}
}

func TestEditorMultiLineNavigationAndEditing(t *testing.T) {
	sig := state.NewSignal[string]("one\ntwo\nthree")
	ed := newTestEditor(t, EditorValue(sig))
	ed.SetFocused(true)

	// Move down from the start of line one to line two.
	ed.SetCaretIndex(0)
	ed.Event(nil, editorKey(event.KeyDown, 0, 0))
	if got := ed.CaretIndex(); got != 4 { // start of "two"
		t.Fatalf("after down = %d, want 4", got)
	}
	// Type at the start of line two.
	ed.Event(nil, editorKey(event.Key(0), 'x', 0))
	if got := ed.Value(); got != "one\nxtwo\nthree" {
		t.Fatalf("after insert = %q, want %q", got, "one\nxtwo\nthree")
	}
}

// editorLineText concatenates the text of a highlighted line's runs.
func editorLineText(runs []tasteful.Run) string {
	var sb strings.Builder
	for _, r := range runs {
		sb.WriteString(r.Text)
	}
	return sb.String()
}

// editorLinesEqual reports whether the editor's cached highlighted lines match a
// fresh full highlight of the same buffer. The editor pads a trailing empty line
// for a buffer that ends in a newline, so only the lines the highlighter emits
// are compared.
func editorLinesEqual(ed *EditorWidget, theme *tasteful.Theme) bool {
	code := ed.Value()
	want := tasteful.CodeHighlighter.Highlight(code, "go", theme).Lines
	if len(ed.lines) < len(want) {
		return false
	}
	for i := range want {
		if editorLineText(ed.lines[i]) != editorLineText(want[i]) {
			return false
		}
	}
	return true
}

// TestEditorIncrementalHighlight verifies that after an edit the editor's cached
// highlight matches a fresh full highlight, so incremental re-highlighting from
// the changed line never diverges from re-tokenizing the whole buffer.
func TestEditorIncrementalHighlight(t *testing.T) {
	theme := tasteful.New()
	ed := newTestEditor(t, EditorLanguage("go"))
	ed.SetFocused(true)
	ed.SetText("package main\n\n// a comment\n/* multi\nline */\nvar s = `raw\nstring`\nfunc main() {\n\tprintln(\"hi\")\n}\n")
	if !editorLinesEqual(ed, theme) {
		t.Fatal("initial highlight differs from full highlight")
	}

	// Type at the end of the buffer (a plain line, not inside a construct).
	ed.SetCaretIndex(len(ed.Value()))
	ed.Event(nil, editorKey(event.Key(0), 'x', 0))
	if !editorLinesEqual(ed, theme) {
		t.Fatal("highlight after appending differs from full highlight")
	}

	// Edit inside a multi-line comment: the editor must fall back to a full
	// re-highlight, which still matches.
	ed.SetCaretIndex(len("package main\n\n// a comment\n/* multi\n"))
	ed.Event(nil, editorKey(event.Key(0), 'y', 0))
	if !editorLinesEqual(ed, theme) {
		t.Fatal("highlight after editing inside a comment differs from full highlight")
	}

	// Edit the line that opens a multi-line comment.
	ed.SetCaretIndex(len("package main\n\n// a comment\n"))
	ed.Event(nil, editorKey(event.Key(0), 'z', 0))
	if !editorLinesEqual(ed, theme) {
		t.Fatal("highlight after editing the comment opener differs from full highlight")
	}

	// Undo and redo must also keep the highlight consistent with a full
	// re-highlight of the resulting buffer.
	if !ed.Undo() {
		t.Fatal("undo reported nothing to undo")
	}
	if !editorLinesEqual(ed, theme) {
		t.Fatal("highlight after undo differs from full highlight")
	}
	if !ed.Redo() {
		t.Fatal("redo reported nothing to redo")
	}
	if !editorLinesEqual(ed, theme) {
		t.Fatal("highlight after redo differs from full highlight")
	}
}

// editorIsBlank reports whether the image is entirely transparent.
func editorIsBlank(img *image.RGBA) bool {
	if img == nil {
		return true
	}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				return false
			}
		}
	}
	return true
}

func TestEditorRendersOffscreen(t *testing.T) {
	theme := tasteful.New()
	ed := newTestEditor(t, EditorLanguage("go"))
	ed.SetText("package main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n")
	r := offscreen.NewRenderer(360, 240,
		offscreen.WithTheme(theme.AsTheme()),
		offscreen.WithBackground(theme.Colors.Background),
	)
	r.Render(primitives.Box(ed).Width(320))
	if editorIsBlank(r.Image()) {
		t.Error("rendered editor image is blank")
	}
}

func TestEditorRendersOffscreenDark(t *testing.T) {
	theme := tasteful.NewDark()
	ed := newTestEditor(t, EditorLanguage("go"))
	ed.SetText("package main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n")
	r := offscreen.NewRenderer(360, 240,
		offscreen.WithTheme(theme.AsTheme()),
		offscreen.WithBackground(theme.Colors.Background),
	)
	r.Render(primitives.Box(ed).Width(320))
	if editorIsBlank(r.Image()) {
		t.Error("rendered dark editor image is blank")
	}
}
