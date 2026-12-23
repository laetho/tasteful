package component

import (
	"strconv"
	"strings"
	"testing"

	"github.com/laetho/tasteful"
)

func TestLineDiffIdenticalReturnsEmpty(t *testing.T) {
	cases := []struct {
		name   string
		before string
		after  string
	}{
		{"both empty", "", ""},
		{"same text", "line one\nline two\n", "line one\nline two\n"},
		{"no trailing newline", "a\nb", "a\nb"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := LineDiff(c.before, c.after); got != "" {
				t.Errorf("LineDiff(%q, %q) = %q, want empty", c.before, c.after, got)
			}
		})
	}
}

func TestLineDiffNormalisesTrailingNewline(t *testing.T) {
	// A file with and without a final newline must compare as identical.
	if got := LineDiff("a\n", "a"); got != "" {
		t.Errorf("LineDiff with/without trailing newline = %q, want empty", got)
	}
	if got := LineDiff("a\nb\n", "a\nb"); got != "" {
		t.Errorf("LineDiff with/without trailing newline (2 lines) = %q, want empty", got)
	}
}

func TestLineDiffIdenticalAfterNormalisation(t *testing.T) {
	// CRLF vs LF, and a missing final newline, must compare as identical via the
	// normalised-line fast path (no LCS table, no diff output).
	cases := []struct {
		name   string
		before string
		after  string
	}{
		{"crlf vs lf", "a\r\nb\r\n", "a\nb\n"},
		{"crlf no trailing newline", "a\r\nb", "a\nb\n"},
		{"cr only", "a\rb\r", "a\nb\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := LineDiff(c.before, c.after); got != "" {
				t.Errorf("LineDiff(%q, %q) = %q, want empty", c.before, c.after, got)
			}
		})
	}
}

func TestLineDiffHeaderNames(t *testing.T) {
	got := LineDiff("a\n", "b\n")
	for _, want := range []string{"diff --git a/before b/after\n", "--- a/before\n", "+++ b/after\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("LineDiff output missing %q:\n%s", want, got)
		}
	}
}

func TestLineDiffModifySingleLine(t *testing.T) {
	got := LineDiff("first\nold\nlast\n", "first\nnew\nlast\n")
	want := "diff --git a/before b/after\n--- a/before\n+++ b/after\n@@ -1,3 +1,3 @@\n first\n-old\n+new\n last\n"
	if got != want {
		t.Errorf("LineDiff modify single line:\n got %q\nwant %q", got, want)
	}
}

func TestLineDiffContextLines(t *testing.T) {
	// The hunk must carry 3 lines of context around the change.
	before := "l1\nl2\nl3\nold\nl5\nl6\nl7\n"
	after := "l1\nl2\nl3\nnew\nl5\nl6\nl7\n"
	got := LineDiff(before, after)
	for _, want := range []string{" l1\n", " l2\n", " l3\n", "-old\n", "+new\n", " l5\n", " l6\n", " l7\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("LineDiff missing context/prose %q:\n%s", want, got)
		}
	}
}

func TestLineDiffMultipleHunks(t *testing.T) {
	// Two changes separated by more than 2*context (6) unchanged lines must
	// produce two @@ hunks.
	numbered := func(i int) string { return "line " + strconv.Itoa(i) }
	var b strings.Builder
	var a strings.Builder
	for i := 1; i <= 16; i++ {
		var bl, al string
		switch i {
		case 4:
			bl, al = "old4", "new4"
		case 13:
			bl, al = numbered(i), "new13"
		default:
			bl, al = numbered(i), numbered(i)
		}
		b.WriteString(bl)
		b.WriteByte('\n')
		a.WriteString(al)
		a.WriteByte('\n')
	}
	got := LineDiff(b.String(), a.String())
	if n := strings.Count(got, "@@ -"); n != 2 {
		t.Errorf("LineDiff produced %d hunks, want 2:\n%s", n, got)
	}
}

func TestLineDiffParseable(t *testing.T) {
	before := "alpha\nbeta\ngamma\ndelta\n"
	after := "alpha\nBETA\ngamma\ndelta\nomega\n"
	files := ParseUnifiedDiff(LineDiff(before, after))
	if len(files) != 1 {
		t.Fatalf("ParseUnifiedDiff(LineDiff(...)) = %d files, want 1", len(files))
	}
	f := files[0]
	if f.OldPath != "before" || f.NewPath != "after" {
		t.Errorf("paths = %q/%q, want before/after", f.OldPath, f.NewPath)
	}
	if f.Added != 2 || f.Removed != 1 {
		t.Errorf("Added/Removed = %d/%d, want 2/1", f.Added, f.Removed)
	}
	if len(f.Hunks) != 1 {
		t.Fatalf("hunks = %d, want 1", len(f.Hunks))
	}
	h := f.Hunks[0]
	if h.OldLines != 4 || h.NewLines != 5 {
		t.Errorf("hunk = -%d,%d +%d,%d, want -..,4 +..,5", h.OldStart, h.OldLines, h.NewStart, h.NewLines)
	}
	if !hasLineKind(h, '+', "omega") || !hasLineKind(h, '-', "beta") {
		t.Errorf("hunk missing expected +/- lines:\n%s", LineDiff(before, after))
	}
}

func TestLineDiffAddOnly(t *testing.T) {
	got := LineDiff("", "one\ntwo\n")
	files := ParseUnifiedDiff(got)
	if len(files) != 1 || len(files[0].Hunks) != 1 {
		t.Fatalf("add-only diff did not parse into one file/hunk:\n%s", got)
	}
	if files[0].Hunks[0].NewLines != 2 || files[0].Hunks[0].OldLines != 0 {
		t.Errorf("add-only hunk = -%d,%d +%d,%d, want -..,0 +..,2",
			files[0].Hunks[0].OldStart, files[0].Hunks[0].OldLines,
			files[0].Hunks[0].NewStart, files[0].Hunks[0].NewLines)
	}
}

func TestLineDiffRemoveOnly(t *testing.T) {
	got := LineDiff("one\ntwo\n", "")
	files := ParseUnifiedDiff(got)
	if len(files) != 1 || len(files[0].Hunks) != 1 {
		t.Fatalf("remove-only diff did not parse into one file/hunk:\n%s", got)
	}
	if files[0].Hunks[0].OldLines != 2 || files[0].Hunks[0].NewLines != 0 {
		t.Errorf("remove-only hunk = -%d,%d +%d,%d, want -..,2 +..,0",
			files[0].Hunks[0].OldStart, files[0].Hunks[0].OldLines,
			files[0].Hunks[0].NewStart, files[0].Hunks[0].NewLines)
	}
}

func TestLineDiffCRLF(t *testing.T) {
	// CRLF input must diff the same as LF; only the real change shows.
	got := LineDiff("a\r\nb\r\n", "a\r\nc\r\n")
	if strings.Contains(got, "\r") {
		t.Errorf("LineDiff leaked CR into output:\n%q", got)
	}
	if !strings.Contains(got, "-b\n") || !strings.Contains(got, "+c\n") {
		t.Errorf("CRLF diff missing the change:\n%s", got)
	}
	if n := strings.Count(got, "@@ -"); n != 1 {
		t.Errorf("CRLF diff produced %d hunks, want 1", n)
	}
}

func TestLineDiffDiffViewRoundTrip(t *testing.T) {
	// A diff that DiffView renders must parse back to the same file shape.
	before := "Examples:\n- do a thing\n- do another\n"
	after := "Examples:\n- do a thing\n- do another\n- do a third\n"
	got := LineDiff(before, after)
	files := ParseUnifiedDiff(got)
	if len(files) != 1 || len(files[0].Hunks) != 1 {
		t.Fatalf("round-trip diff did not parse into one file/hunk:\n%s", got)
	}
	// The view must not blow up rendering it.
	_ = DiffView(tasteful.New(), got)
}

func TestLineDiffLargeText(t *testing.T) {
	// A ~500-line text must diff quickly and stay parseable.
	line := func(i int) string { return "instructions line " + strconv.Itoa(i) + " with some words" }
	var a, b strings.Builder
	for i := 1; i <= 500; i++ {
		b.WriteString(line(i))
		b.WriteByte('\n')
		if i == 250 {
			a.WriteString("updated instructions line 250 differently")
		} else {
			a.WriteString(line(i))
		}
		a.WriteByte('\n')
	}
	got := LineDiff(b.String(), a.String())
	if got == "" {
		t.Fatal("LineDiff of a changed large text returned empty")
	}
	files := ParseUnifiedDiff(got)
	if len(files) != 1 || len(files[0].Hunks) != 1 {
		t.Fatalf("large diff did not parse into one file/hunk:\n%s", got)
	}
	f := files[0]
	if f.Added != 1 || f.Removed != 1 {
		t.Errorf("large diff Added/Removed = %d/%d, want 1/1", f.Added, f.Removed)
	}
	if !hasLineKind(f.Hunks[0], '+', "updated instructions line 250 differently") ||
		!hasLineKind(f.Hunks[0], '-', "instructions line 250 with some words") {
		t.Errorf("large diff missing the change:\n%s", got)
	}
}

func hasLineKind(h DiffHunk, kind byte, text string) bool {
	for _, l := range h.Lines {
		if l.Kind == kind && strings.TrimPrefix(l.Text, string(kind)) == text {
			return true
		}
	}
	return false
}
