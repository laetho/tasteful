package component

import (
	"strconv"
	"strings"
)

// diffContextLines is the number of unchanged lines shown around each change in
// a [LineDiff] hunk (3, matching the default [DiffView] context so a generated
// diff renders the way an ordinary git diff does).
const diffContextLines = 3

// diffDPGuard bounds the O(n*m) LCS table used by [LineDiff]. A 16k-rune
// instruction text is a few hundred lines, well inside the guard; a
// pathological input (say every byte on its own line) is far larger and falls
// back to a whole-file replacement diff that is still correct, just not
// minimal.
const diffDPGuard = 4_000_000

// diffLineOp is one line of a generated diff: a context (' '), deletion ('-')
// or insertion ('+') line.
type diffLineOp struct {
	op   byte
	text string
}

// LineDiff returns a unified diff between two line-based texts, for display by
// [DiffView]. The `---`/`+++` headers name the files "before" and "after". A
// missing trailing newline is normalised (a final newline difference is never
// reported as a change), and identical input returns "".
//
// The output uses the same `diff --git` + `@@` format that [ParseUnifiedDiff]
// and [DiffView] understand, so it can be fed straight into them.
func LineDiff(before, after string) string {
	a := splitDiffLines(before)
	b := splitDiffLines(after)
	edits := diffLineEdits(a, b)

	changed := false
	for _, e := range edits {
		if e.op != ' ' {
			changed = true
			break
		}
	}
	if !changed {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("diff --git a/before b/after\n")
	sb.WriteString("--- a/before\n")
	sb.WriteString("+++ b/after\n")
	renderDiffHunks(&sb, edits)
	return sb.String()
}

// splitDiffLines splits text into lines, normalising CRLF/CR to LF and a
// trailing newline, so a file with or without a final newline diffs the same.
func splitDiffLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	// A trailing "\n" splits into a final empty element for the newline that
	// follows the last line; drop it so both inputs normalise to the same set.
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	return lines
}

// diffLineEdits returns the edit script transforming a into b, computed as an
// LCS over lines. Deletions and insertions for a gap are emitted in that order
// so a replacement reads as "-old +new".
func diffLineEdits(a, b []string) []diffLineOp {
	if len(a) == 0 && len(b) == 0 {
		return nil
	}
	if int64(len(a))*int64(len(b)) > diffDPGuard {
		// Pathological size: replace the whole file. Correct, just not minimal.
		out := make([]diffLineOp, 0, len(a)+len(b))
		for _, ln := range a {
			out = append(out, diffLineOp{'-', ln})
		}
		for _, ln := range b {
			out = append(out, diffLineOp{'+', ln})
		}
		return out
	}

	n, m := len(a), len(b)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			if a[i-1] == b[j-1] {
				lcs[i][j] = lcs[i-1][j-1] + 1
			} else if lcs[i-1][j] >= lcs[i][j-1] {
				lcs[i][j] = lcs[i-1][j]
			} else {
				lcs[i][j] = lcs[i][j-1]
			}
		}
	}

	// Backtrack the LCS table to collect the matched (common) line pairs.
	matches := make([][2]int, 0, lcs[n][m])
	{
		i, j := n, m
		for i > 0 && j > 0 {
			if a[i-1] == b[j-1] {
				matches = append(matches, [2]int{i - 1, j - 1})
				i--
				j--
			} else if lcs[i-1][j] >= lcs[i][j-1] {
				i--
			} else {
				j--
			}
		}
		for x, y := 0, len(matches)-1; x < y; x, y = x+1, y-1 {
			matches[x], matches[y] = matches[y], matches[x]
		}
	}

	out := make([]diffLineOp, 0, len(a)+len(b))
	ai, bi := 0, 0
	for _, mt := range matches {
		mi, mj := mt[0], mt[1]
		for _, ln := range a[ai:mi] {
			out = append(out, diffLineOp{'-', ln})
		}
		for _, ln := range b[bi:mj] {
			out = append(out, diffLineOp{'+', ln})
		}
		out = append(out, diffLineOp{' ', a[mi]})
		ai, bi = mi+1, mj+1
	}
	for _, ln := range a[ai:] {
		out = append(out, diffLineOp{'-', ln})
	}
	for _, ln := range b[bi:] {
		out = append(out, diffLineOp{'+', ln})
	}
	return out
}

// renderDiffHunks writes the @@ hunks of a generated diff to sb.
func renderDiffHunks(sb *strings.Builder, edits []diffLineOp) {
	ctx := diffContextLines

	// Change runs: maximal spans of edits that are not context lines.
	type change struct{ start, end int }
	var changes []change
	for i := 0; i < len(edits); i++ {
		if edits[i].op != ' ' {
			j := i
			for j < len(edits) && edits[j].op != ' ' {
				j++
			}
			changes = append(changes, change{i, j})
			i = j
		}
	}

	// Merge nearby changes into hunks; a gap of more than 2*context unchanged
	// lines starts a new hunk.
	type hunk []change
	var hunks []hunk
	var cur hunk
	for _, c := range changes {
		if len(cur) == 0 {
			cur = append(cur, c)
			continue
		}
		prev := cur[len(cur)-1]
		if c.start-prev.end > 2*ctx {
			hunks = append(hunks, cur)
			cur = hunk{c}
		} else {
			cur = append(cur, c)
		}
	}
	if len(cur) > 0 {
		hunks = append(hunks, cur)
	}

	// oldBefore/newBefore[k] count the old/new lines consumed by edits[:k], so a
	// hunk's start line and line count come from a single array lookup.
	oldBefore := make([]int, len(edits)+1)
	newBefore := make([]int, len(edits)+1)
	for k, e := range edits {
		oldBefore[k+1] = oldBefore[k]
		newBefore[k+1] = newBefore[k]
		if e.op == ' ' || e.op == '-' {
			oldBefore[k+1]++
		}
		if e.op == ' ' || e.op == '+' {
			newBefore[k+1]++
		}
	}

	for _, h := range hunks {
		first := h[0].start
		last := h[len(h)-1].end - 1

		// Expand outward to include up to ctx context lines around the change.
		start := first
		for k := first - 1; k >= 0 && first-k <= ctx && edits[k].op == ' '; k-- {
			start = k
		}
		end := last
		for k := last + 1; k < len(edits) && k-last <= ctx && edits[k].op == ' '; k++ {
			end = k
		}

		oldStart := oldBefore[start] + 1
		oldCount := oldBefore[end+1] - oldBefore[start]
		newStart := newBefore[start] + 1
		newCount := newBefore[end+1] - newBefore[start]

		sb.WriteString("@@ -")
		sb.WriteString(strconv.Itoa(oldStart))
		sb.WriteString(",")
		sb.WriteString(strconv.Itoa(oldCount))
		sb.WriteString(" +")
		sb.WriteString(strconv.Itoa(newStart))
		sb.WriteString(",")
		sb.WriteString(strconv.Itoa(newCount))
		sb.WriteString(" @@\n")

		for k := start; k <= end; k++ {
			sb.WriteByte(edits[k].op)
			sb.WriteString(edits[k].text)
			sb.WriteByte('\n')
		}
	}
}
