package component

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// Text selection and the clipboard for the TextArea. The selection runs
// between anchor and the caret (rune indexes); anchor is -1 when nothing is
// selected. The clipboard goes through gogpu's widget.ClipboardRead/Write, the
// same platform clipboard the core single-line text field uses.

// selection returns the ordered selected range, and false when nothing is
// selected.
func (t *TextAreaWidget) selection() (int, int, bool) {
	if t.anchor < 0 || t.anchor == t.caret {
		return 0, 0, false
	}
	n := utf8.RuneCountInString(t.valueString())
	a, c := min(max(t.anchor, 0), n), min(max(t.caret, 0), n)
	if a == c {
		return 0, 0, false
	}
	return min(a, c), max(a, c), true
}

// SelectedText returns the selected text, or "" when nothing is selected.
func (t *TextAreaWidget) SelectedText() string {
	start, end, ok := t.selection()
	if !ok {
		return ""
	}
	return string([]rune(t.valueString())[start:end])
}

// SelectAll selects the whole value.
func (t *TextAreaWidget) SelectAll() {
	n := utf8.RuneCountInString(t.valueString())
	t.anchor, t.caret = 0, n
	if n == 0 {
		t.anchor = -1
	}
	t.SetNeedsRedraw(true)
}

// deleteSelection removes the selected text and reports whether there was any.
func (t *TextAreaWidget) deleteSelection() bool {
	start, end, ok := t.selection()
	t.anchor = -1
	if !ok {
		return false
	}
	rs := []rune(t.valueString())
	out := make([]rune, 0, len(rs)-(end-start))
	out = append(out, rs[:start]...)
	out = append(out, rs[end:]...)
	t.cfg.value.Set(string(out))
	t.caret = start
	return true
}

// Paste inserts text at the caret, replacing any selection, as Ctrl+V does.
// Line endings are normalised and control characters other than newline and
// tab are dropped; the rune cap applies.
func (t *TextAreaWidget) Paste(text string) {
	text = sanitizePaste(text)
	if text == "" {
		return
	}
	t.clampCaret()
	t.deleteSelection()
	t.insert([]rune(text))
	t.MarkNeedsLayout()
	t.SetNeedsRedraw(true)
}

// sanitizePaste normalises CRLF and CR to LF and drops control characters
// other than newline and tab, so a paste cannot smuggle escapes into the value.
func sanitizePaste(s string) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// clipboardKey handles the select-all and clipboard shortcuts: Ctrl+A,
// Ctrl+C and Ctrl+Insert (copy), Ctrl+X and Shift+Delete (cut), Ctrl+V and
// Shift+Insert (paste). It reports whether the key was one of them. In a
// read-only field the select/copy shortcuts still work; cut and paste are
// consumed but do nothing (the value is never edited).
func (t *TextAreaWidget) clipboardKey(ke *event.KeyEvent) bool {
	ctrl, shift := ke.IsCtrl(), ke.IsShift()
	switch {
	case ctrl && ke.Key == event.KeyA:
		t.SelectAll()
	case ctrl && (ke.Key == event.KeyC || ke.Key == event.KeyInsert):
		if text := t.SelectedText(); text != "" {
			widget.ClipboardWrite(text)
		}
	case (ctrl && ke.Key == event.KeyX) || (shift && ke.Key == event.KeyDelete):
		if t.cfg.readOnly {
			return true // selectable, never cut
		}
		if text := t.SelectedText(); text != "" {
			widget.ClipboardWrite(text)
			t.deleteSelection()
		}
	case (ctrl && ke.Key == event.KeyV) || (shift && ke.Key == event.KeyInsert):
		if t.cfg.readOnly {
			return true // selectable, never paste
		}
		t.Paste(widget.ClipboardRead())
	default:
		return false
	}
	return true
}

// moveCaret moves the caret for an arrow, Home or End key. With shift it
// extends the selection from its anchor; without, a selection collapses (Left
// and Right land on the selection's start or end, as text fields do).
func (t *TextAreaWidget) moveCaret(key event.Key, shift bool) {
	if shift {
		if t.anchor < 0 {
			t.anchor = t.caret
		}
	} else if start, end, ok := t.selection(); ok && (key == event.KeyLeft || key == event.KeyRight) {
		t.anchor = -1
		if key == event.KeyLeft {
			t.caret = start
		} else {
			t.caret = end
		}
		return
	} else {
		t.anchor = -1
	}
	switch key {
	case event.KeyLeft:
		t.moveLeft()
	case event.KeyRight:
		t.moveRight()
	case event.KeyHome:
		t.home()
	case event.KeyEnd:
		t.end()
	case event.KeyUp:
		t.up()
	case event.KeyDown:
		t.down()
	}
	if t.anchor == t.caret {
		t.anchor = -1
	}
}

// drawSelection paints the selection highlight behind the wrapped lines.
func (t *TextAreaWidget) drawSelection(canvas widget.Canvas, content geometry.Rect, font, lineH float32) {
	start, end, ok := t.selection()
	if !ok || len(t.lines) == 0 {
		return
	}
	color := t.cs.Accent.WithAlpha(tasteful.OpacityFocusRing)
	for i, line := range t.lines {
		y := t.lineTop(content, i)
		if y >= content.Max.Y {
			break
		}
		ls := t.lineStarts[i]
		rs := []rune(line)
		le := ls + len(rs)
		// The newline that ends a selected line counts, so a selection over
		// an empty line still shows.
		lineEnd := le
		if i+1 < len(t.lineStarts) && t.lineStarts[i+1] > le {
			lineEnd = le + 1
		}
		s, e := max(start, ls), min(end, lineEnd)
		if s >= e {
			continue
		}
		x0 := content.Min.X + canvas.MeasureText(string(rs[:min(s-ls, len(rs))]), font, false)
		x1 := content.Min.X + canvas.MeasureText(string(rs[:min(e-ls, len(rs))]), font, false)
		if e > le {
			x1 += font * 0.35 // the selected line break
		}
		if x1 > x0 {
			canvas.DrawRect(geometry.NewRect(x0, y, x1-x0, lineH), color)
		}
	}
}
