package component

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// benchEditorKey builds a key-press event for the editor.
func benchEditorKey(key event.Key, r rune, mods event.Modifiers) *event.KeyEvent {
	return event.NewKeyEvent(event.KeyPress, key, r, mods)
}

// benchGoFile returns a Go source of n lines, used as a realistic editor buffer.
func benchGoFile(n int) string {
	var sb strings.Builder
	sb.WriteString("package main\n\nimport \"fmt\"\n\nfunc main() {\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&sb, "\t// line %d does some work\n\tfmt.Println(%d)\n", i, i)
	}
	sb.WriteString("}\n")
	return sb.String()
}

// benchGoRealistic is a varied Go file (structs, functions, channels, goroutines)
// that exercises the chroma highlighter more than the regular benchGoFile, so the
// highlight benchmark reflects real code.
const benchGoRealistic = `package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// Config holds the application configuration loaded from disk.
type Config struct {
	Name    string
	Timeout time.Duration
	Workers int
	Tags    []string
}

// NewConfig returns a Config with sensible defaults.
func NewConfig() *Config {
	return &Config{Name: "app", Timeout: time.Second * 30, Workers: 4}
}

// Load reads a config file and merges it over the defaults.
func Load(path string) (*Config, error) {
	cfg := NewConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		switch key {
		case "name":
			cfg.Name = val
		case "workers":
			fmt.Sscanf(val, "%d", &cfg.Workers)
		}
	}
	return cfg, nil
}

// WorkerPool runs a fixed number of workers over a job channel.
type WorkerPool struct {
	jobs    chan func()
	workers int
	wg      sync.WaitGroup
}

// NewWorkerPool creates a pool with n workers.
func NewWorkerPool(n int) *WorkerPool {
	return &WorkerPool{jobs: make(chan func(), 128), workers: n}
}

// Start launches the workers.
func (p *WorkerPool) Start() {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for job := range p.jobs {
				job()
			}
		}()
	}
}

// Submit queues a job for execution.
func (p *WorkerPool) Submit(job func()) {
	p.jobs <- job
}

// Wait blocks until all queued jobs complete.
func (p *WorkerPool) Wait() {
	close(p.jobs)
	p.wg.Wait()
}

// main runs the application.
func main() {
	cfg, err := Load("app.conf")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	pool := NewWorkerPool(cfg.Workers)
	pool.Start()
	for i := 0; i < 100; i++ {
		n := i
		pool.Submit(func() {
			fmt.Printf("job %d done\n", n)
		})
	}
	pool.Wait()
}
`

// benchDiffInputs returns a before/after pair with a handful of changes.
func benchDiffInputs(beforeLines, changeLines int) (string, string) {
	var b, a strings.Builder
	for i := 0; i < beforeLines; i++ {
		fmt.Fprintf(&b, "line %d: some stable content here\n", i)
		fmt.Fprintf(&a, "line %d: some stable content here\n", i)
	}
	for i := 0; i < changeLines; i++ {
		fmt.Fprintf(&b, "old value %d\n", i)
		fmt.Fprintf(&a, "new value %d\n", i)
	}
	return b.String(), a.String()
}

func BenchmarkLineDiff(b *testing.B) {
	cases := []struct {
		name string
		// beforeLines, changeLines
		before, change int
	}{
		{"small", 50, 5},
		{"medium", 500, 50},
		{"large", 2000, 200},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			before, after := benchDiffInputs(tc.before, tc.change)
			b.ReportAllocs()
			b.SetBytes(int64(len(before) + len(after)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				LineDiff(before, after)
			}
		})
	}
}

func BenchmarkLineDiffIdentical(b *testing.B) {
	before, _ := benchDiffInputs(1000, 0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		LineDiff(before, before)
	}
}

func BenchmarkFlowLayout(b *testing.B) {
	cases := []struct {
		name  string
		items int
	}{
		{"10 items", 10},
		{"100 items", 100},
		{"500 items", 500},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			items := make([]widget.Widget, tc.items)
			for i := range items {
				items[i] = primitives.Text(fmt.Sprintf("tag %d", i)).FontSize(12)
			}
			flow := Flow(FlowItems(items...), FlowGap(8))
			ctx := widget.NewContext()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				flow.Layout(ctx, geometry.Loose(geometry.Sz(400, 100000)))
			}
		})
	}
}

func BenchmarkParagraphLayout(b *testing.B) {
	text := strings.Repeat("A paragraph wraps at word boundaries instead of clipping, so long body copy stays readable at narrow widths. ", 40)
	p := Paragraph(tasteful.New(), text, ParagraphSize(tasteful.SizeSecondary))
	ctx := widget.NewContext()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.Layout(ctx, geometry.Loose(geometry.Sz(400, 100000)))
	}
}

func BenchmarkEditorTyping(b *testing.B) {
	cases := []struct {
		name   string
		buffer int
	}{
		{"small buffer", 200},
		{"large buffer", 5000},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			ed := Editor(tasteful.New(), EditorValue(state.NewSignal[string]("")))
			ed.SetFocused(true)
			base := strings.Repeat("x", tc.buffer)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				ed.SetText(base)
				b.StartTimer()
				ed.Event(nil, benchEditorKey(event.Key(0), 'x', 0))
			}
		})
	}
}

func BenchmarkEditorUndoRedo(b *testing.B) {
	ed := Editor(tasteful.New(), EditorValue(state.NewSignal[string]("")))
	ed.SetFocused(true)
	ed.SetText(strings.Repeat("x", 1000))
	ed.Event(nil, benchEditorKey(event.Key(0), 'x', 0)) // one edit to undo/redo
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ed.Undo()
		ed.Redo()
	}
}

func BenchmarkEditorHighlight(b *testing.B) {
	cases := []struct {
		name string
		// lines of Go source
		lines int
	}{
		{"200 lines", 200},
		{"1000 lines", 1000},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			// EditorLanguage("go") makes syncModel run the chroma highlighter,
			// which is the dominant per-edit cost for a syntax-highlighted editor.
			ed := Editor(tasteful.New(), EditorLanguage("go"), EditorValue(state.NewSignal[string]("")))
			ed.SetText(benchGoFile(tc.lines))
			b.ReportAllocs()
			b.SetBytes(int64(len(benchGoFile(tc.lines))))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				// Force a re-sync so the whole buffer is re-highlighted, which is
				// the dominant per-edit cost in the editor.
				ed.version = ^uint64(0)
				ed.syncModel()
			}
		})
	}
}

// BenchmarkEditorHighlightRealistic re-highlights a realistic, varied Go file
// (not the regular benchGoFile) so the benchmark reflects real code, where
// chroma does more work per line.
func BenchmarkEditorHighlightRealistic(b *testing.B) {
	ed := Editor(tasteful.New(), EditorLanguage("go"), EditorValue(state.NewSignal[string]("")))
	ed.SetText(benchGoRealistic)
	b.ReportAllocs()
	b.SetBytes(int64(len(benchGoRealistic)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ed.version = ^uint64(0)
		ed.syncModel()
	}
}

func BenchmarkTextAreaLayout(b *testing.B) {
	text := strings.Repeat("A line of text that wraps and grows the text area as it is typed. ", 60)
	ta := TextArea(tasteful.New(), TextAreaValue(state.NewSignal[string](text)))
	ctx := widget.NewContext()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ta.Layout(ctx, geometry.Loose(geometry.Sz(320, 100000)))
	}
}

// BenchmarkEditorHighlightIncremental measures re-highlighting only from a
// changed line (the incremental path syncModel takes after a keystroke), on a
// fixed buffer. It is the cost of a single keystroke in a syntax-highlighted
// editor and should be far below BenchmarkEditorHighlight, which re-tokenizes
// the whole buffer.
func BenchmarkEditorHighlightIncremental(b *testing.B) {
	cases := []struct {
		name   string
		buffer int
	}{
		{"200 lines", 200},
		{"1000 lines", 1000},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			ed := Editor(tasteful.New(), EditorLanguage("go"), EditorValue(state.NewSignal[string]("")))
			ed.SetText(benchGoFile(tc.buffer))
			b.ReportAllocs()
			b.SetBytes(int64(len(benchGoFile(tc.buffer))))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				// Re-highlight from the last content line (the closing brace), as
				// a keystroke there would. dirtyLine must be set each iteration
				// because highlightLines resets it to -1 after re-highlighting.
				ed.dirtyLine = ed.lineCount - 2
				ed.version = ^uint64(0)
				ed.syncModel()
			}
		})
	}
}
