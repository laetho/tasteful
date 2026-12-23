package component

import (
	"strconv"
	"strings"
)

// diffContextLines is the number of unchanged lines shown around each change in
// a [LineDiff] hunk (3, matching the default [DiffView] context so a generated
// diff renders the way an ordinary git diff does).
const diffContextLines = 3

// diffDPGuard bounds the O(n*m) work of the diff. A 16k-rune instruction text
// is a few hundred lines, well inside the guard; a pathological input (say
// every byte on its own line) is far larger and falls back to a whole-file
// replacement diff that is still correct, just not minimal.
const diffDPGuard = 4_000_000

// diffTraceBudget bounds the total number of ints stored across the Myers
// trace (one copy of the v array per edit-distance step). Exceeding it falls
// back to a whole-file replacement diff, which is correct but not minimal. It
// is the memory counterpart to diffDPGuard: the LCS table it replaced was
// O(n*m), while the Myers trace is O(D*(n+m)), so the budget is keyed on the
// trace rather than the line product.
const diffTraceBudget = 4_000_000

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
	// Fast path: identical input needs no LCS table at all. This is the common
	// case for a file that did not change, and it avoids building the O(n*m)
	// table (and its allocation) that the general path would.
	if before == after {
		return ""
	}
	a := splitDiffLines(before)
	b := splitDiffLines(after)
	// Fast path: identical after line-ending/trailing-newline normalisation
	// (e.g. CRLF vs LF, or a missing final newline). The line slices are equal,
	// so there is no change; skip the LCS table entirely.
	if len(a) == len(b) {
		identical := true
		for i := range a {
			if a[i] != b[i] {
				identical = false
				break
			}
		}
		if identical {
			return ""
		}
	}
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

// diffLineEdits returns the edit script transforming a into b, computed with the
// Myers O(ND) diff algorithm (D is the edit distance). Deletions and insertions
// for a gap are emitted in that order so a replacement reads as "-old +new".
//
// Unlike the O(n*m) LCS table it replaced, Myers is fast when the two inputs
// differ by a little (the common case) and uses O(D*(n+m)) memory, bounded here
// by diffTraceBudget. A pathological input (every line different) falls back to
// a whole-file replacement diff that is still correct, just not minimal.
func diffLineEdits(a, b []string) []diffLineOp {
	if len(a) == 0 && len(b) == 0 {
		return nil
	}
	if int64(len(a))*int64(len(b)) > diffDPGuard {
		return wholeFileReplacement(a, b)
	}
	return myersDiff(a, b)
}

// wholeFileReplacement returns an edit script that deletes every line of a and
// inserts every line of b. It is correct (the result parses and round-trips)
// but not minimal; it is the fallback for pathological inputs.
func wholeFileReplacement(a, b []string) []diffLineOp {
	out := make([]diffLineOp, 0, len(a)+len(b))
	for _, ln := range a {
		out = append(out, diffLineOp{'-', ln})
	}
	for _, ln := range b {
		out = append(out, diffLineOp{'+', ln})
	}
	return out
}

// myersDiff computes a shortest edit script from a to b using the Myers
// O(ND) algorithm. It returns nil when the inputs are already equal.
func myersDiff(a, b []string) []diffLineOp {
	n, m := len(a), len(b)
	max := n + m
	if max == 0 {
		return nil
	}
	// v is indexed by diagonal k in [-max, max], offset by max. v[k] is the
	// furthest x (a-index) reachable on diagonal k with the current edit count.
	offset := max
	v := make([]int, 2*max+1)
	v[offset+1] = 0
	trace := make([][]int, 0, max+1)
	// Bound the trace memory: one v copy per edit-distance step.
	maxD := diffTraceBudget / (2*max + 1)
	if maxD < 1 {
		maxD = 1
	}
	for d := 0; d <= max; d++ {
		if d > maxD {
			return wholeFileReplacement(a, b)
		}
		vc := make([]int, len(v))
		copy(vc, v)
		trace = append(trace, vc)
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[offset+k-1] < v[offset+k+1]) {
				x = v[offset+k+1] // down: insertion
			} else {
				x = v[offset+k-1] + 1 // right: deletion
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[offset+k] = x
			if x >= n && y >= m {
				return backtrackMyers(a, b, trace, d, offset)
			}
		}
	}
	return wholeFileReplacement(a, b)
}

// backtrackMyers walks the trace recorded by myersDiff from the end back to the
// start, emitting the edit script in reverse.
func backtrackMyers(a, b []string, trace [][]int, d, offset int) []diffLineOp {
	n, m := len(a), len(b)
	x, y := n, m
	var ops []diffLineOp
	for d := d; d > 0; d-- {
		v := trace[d]
		k := x - y
		var prevK int
		if k == -d || (k != d && v[offset+k-1] < v[offset+k+1]) {
			prevK = k + 1
		} else {
			prevK = k - 1
		}
		prevX := v[offset+prevK]
		prevY := prevX - prevK
		// Walk the diagonal snake (common lines) back to the edit point.
		for x > prevX && y > prevY {
			ops = append(ops, diffLineOp{' ', a[x-1]})
			x--
			y--
		}
		// Undo the single edit that stepped onto this diagonal.
		if x == prevX {
			ops = append(ops, diffLineOp{'+', b[prevY]})
		} else {
			ops = append(ops, diffLineOp{'-', a[prevX]})
		}
		x, y = prevX, prevY
	}
	// d == 0: the remaining common prefix.
	for x > 0 && y > 0 {
		ops = append(ops, diffLineOp{' ', a[x-1]})
		x--
		y--
	}
	// Reverse into forward order.
	for i, j := 0, len(ops)-1; i < j; i, j = i+1, j-1 {
		ops[i], ops[j] = ops[j], ops[i]
	}
	return ops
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
