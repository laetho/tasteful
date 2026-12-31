# Benchmarks

This module ships a set of Go benchmarks for the performance-sensitive paths.
They establish a baseline so future optimization work can be measured against
it, rather than guessed at.

## Running

```sh
task bench         # run every benchmark, report allocations
task bench:save    # run and write the baseline to bench/baseline.txt
```

Or directly:

```sh
go test -run '^$' -bench . -benchmem ./...
```

The benchmarks live in `bench_test.go` (root package),
`component/bench_test.go` and `cmd/demo/bench_test.go`.

### Demo scrolling

```sh
go test ./cmd/demo -run '^$' -bench DemoScroll -benchmem -benchtime=120x -count=3
```

Each iteration sends one wheel event and processes a frame at 900×600.
The benchmark scrolls down 20 steps and back up 20, so use a multiple of
40 for comparable runs. `CPU` rasterizes into a persistent canvas using
the browser host's paint path, but runs as native Go, not WebAssembly.
`DesktopRecording` records scenes and updates the layer tree without
rasterizing them. Neither measures GPU submission, presentation or input
latency. Compare each path against itself, not against the other path.

#### Desktop performance pass (2026-12-31)

Median of three runs on the Ryzen 7 7700X, compared with `25568d1` using
the same scroll sequence and the previous root setup:

| Path | Before | After | Allocations/frame before → after |
| --- | ---: | ---: | ---: |
| Desktop recording | 439 µs | 120 µs | 4,046 → 1,574 |
| CPU paint | 21.96 ms | 9.46 ms | 31,129 → 9,553 |

A separate instrumented run used the native Vulkan host under headless
Sway at 1280×800 on the Radeon RX 9070 XT (RADV). Timing wheel dispatch
through return from the desktop draw callback for 120 frames after 10
warmups gave 2.57 → 1.17 ms median and 3.26 → 1.76 ms p95. Both runs
were paced at roughly 16.1 ms between callbacks. This measures host work
including submission, not GPU completion or input-to-display latency.

## Baseline

Captured on an `AMD Ryzen 7 7700X 8-Core Processor` (Go `linux/amd64`). Times
are per operation; lower is better. See `bench/baseline.txt` for the raw
output.

### Root package (`github.com/laetho/tasteful`)

| Benchmark | ns/op | B/op | allocs/op | Notes |
| --- | --- | --- | --- | --- |
| `RichTextLayout` | ~11 | ~0 | ~0 | Steady state (layout cache hit). |
| `RichTextLayoutCold` | ~1,992,000 | ~2,838,000 | ~22,625 | Cold re-wrap cost (cache invalidated). |
| `RichTextLayoutNarrow` | ~11 | ~0 | ~0 | Steady state at 180px. |
| `CodeHighlight` | ~1,772,000 | ~1,741,000 | ~23,849 | Chroma tokenize + map a ~100-line Go file. |
| `CodeLayout` | ~125,000 | ~116,000 | ~1,322 | Measure every highlighted line. |
| `FitTextRunes` | ~5,800 | ~1,288 | ~18 | Exponential/binary search text fitting. |
| `MeasureText` | ~1,390 | ~176 | ~2 | Single `MeasureText` call via the shared canvas. |

### Component package (`github.com/laetho/tasteful/component`)

| Benchmark | ns/op | B/op | allocs/op | Notes |
| --- | --- | --- | --- | --- |
| `LineDiff/small` | ~6,180 | ~31,744 | ~32 | 50-line file, 5 changed lines (Myers O(ND)). |
| `LineDiff/medium` | ~243,000 | ~1,973,522 | ~130 | 500-line file, 50 changed (Myers O(ND)). |
| `LineDiff/large` | ~176,000 | ~957,220 | ~33 | 2000-line file, 200 changed (hits the DP guard). |
| `LineDiffIdentical` | ~2 | ~0 | ~0 | Identical 1000-line files — fast path returns immediately. |
| `FlowLayout/10_items` | ~609 | ~1,920 | ~8 | |
| `FlowLayout/100_items` | ~3,678 | ~10,240 | ~11 | |
| `FlowLayout/500_items` | ~15,065 | ~38,400 | ~13 | |
| `ParagraphLayout` | ~11 | ~0 | ~0 | Steady state (layout cache hit). |
| `EditorTyping/small_buffer` | ~2,622 | ~3,129 | ~27 | One keystroke into a 200-char buffer. |
| `EditorTyping/large_buffer` | ~10,420 | ~28,969 | ~27 | One keystroke into a 5000-char buffer. |
| `EditorUndoRedo` | ~3,584 | ~10,402 | ~32 | Undo + redo on a 1000-char buffer. |
| `EditorHighlight/200_lines` | ~4,489,000 | ~4,616,624 | ~65,323 | Re-highlight a 200-line Go buffer (whole buffer). |
| `EditorHighlight/1000_lines` | ~21,292,000 | ~22,562,644 | ~323,630 | Re-highlight a 1000-line Go buffer (whole buffer). |
| `EditorHighlightRealistic` | ~1,788,000 | ~1,737,032 | ~23,843 | Re-highlight a realistic ~100-line Go file. |
| `EditorHighlightIncremental/200_lines` | ~18,152 | ~24,759 | ~77 | Re-highlight from the last content line only. |
| `EditorHighlightIncremental/1000_lines` | ~73,743 | ~107,641 | ~83 | Re-highlight from the last content line only. |
| `TextAreaLayout` | ~987,000 | ~165,405 | ~1,868 | Layout a wrapping text area. |

## Optimizations applied

Four hot paths were optimized after the first baseline. All keep the existing
correctness tests green.

### `LineDiff` identical-input fast path

`LineDiff` built an O(n·m) LCS table even when the two inputs were identical,
which is the common "file did not change" case. It now returns `""`
immediately when `before == after`, and again when the inputs are identical
after line-ending/trailing-newline normalisation (CRLF vs LF, missing final
newline). `LineDiffIdentical` dropped from ~3.5 ms / ~8 MB to ~2 ns / 0 B.

### `LineDiff` Myers diff

`diffLineEdits` replaced the O(n·m) LCS table with a Myers O(ND) diff, so a
500-line file with 50 changed lines dropped from ~1,057,000 ns / ~571 allocs to
~243,000 ns / ~130 allocs. The `diffDPGuard` (n·m > 4M → whole-file replacement)
is kept, and a `diffTraceBudget` bounds the Myers trace memory for pathological
inputs.

### `RichText` layout cache

`RichText.Layout` re-tokenized, re-wrapped and re-measured every run on every
layout, even when the text and width were unchanged (the steady state during a
repaint). It now caches the wrapped lines and size keyed on the last `maxWidth`
(`runs`/`size`/`bold` are immutable after construction, so width is the only
varying input). `RichTextLayout` dropped from ~2 ms / ~22,625 allocs to ~11 ns /
0 allocs; `ParagraphLayout` (built on `RichText`) dropped from ~654 µs /
~7,740 allocs to ~11 ns / 0 allocs. The cold re-wrap cost is preserved in
`BenchmarkRichTextLayoutCold`.

### Editor incremental highlighting

The editor re-tokenized the whole buffer on every keystroke, and chroma
tokenization dominates the cost (~1.8 ms of a ~1.9 ms highlight). `syncModel`
now re-highlights only from the first changed line, reusing the cached lines
before it. The highlighter reports, per line, whether it begins inside a
multi-line comment or string (`HighlightResult.InConstruct`), so a keystroke
inside such a construct falls back to a whole-buffer re-highlight rather than
starting the lexer in the wrong state. `EditorHighlightIncremental` (re-highlight
from the last content line) is ~4,489,000 → ~18,152 ns/op for 200 lines and
~21,292,000 → ~73,743 ns/op for 1000 lines.

## Hot paths worth watching

- **`CodeHighlight`** is the most expensive single call (~1.8 ms for a 100-line
  file) because chroma tokenizes the whole buffer. The editor now re-highlights
  only from the changed line, so a keystroke no longer pays the whole-buffer
  cost; the remaining per-keystroke cost is `EditorHighlightIncremental`.
- **`EditorHighlight`** scales linearly with buffer size (~4.5 ms → ~21 ms from
  200 → 1000 lines). It is the whole-buffer path, now only taken when the edit
  touches a line inside a multi-line construct or the language/theme changes.
- **`LineDiff`** is now O(ND) via Myers; the remaining worst case is a very
  large edit, bounded by `diffDPGuard` and `diffTraceBudget`.

## Adding a benchmark

Add a `Benchmark*` function to `bench_test.go` (root package) or
`component/bench_test.go`. Call `b.ReportAllocs()` and `b.ResetTimer()` after
setup, and use `b.SetBytes()` for throughput-oriented benchmarks. Keep inputs
realistic (a real source file, a real prose paragraph) so the numbers reflect
production use.
