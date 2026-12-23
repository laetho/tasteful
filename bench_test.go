package tasteful

import (
	"strings"
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// benchGoSource is a realistic multi-hundred-line Go file used to exercise the
// syntax highlighter and code layout at a size typical of a real source file.
const benchGoSource = `package main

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
	return &Config{Name: "app", Timeout: 30 * time.Second, Workers: 4}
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

// benchProse is a long prose paragraph used to exercise word wrapping.
var benchProse = strings.Repeat(
	"Tasteful is a compact desktop design language built on gogpu/ui. "+
		"It provides a fixed token palette, motion curves, and a set of "+
		"components that stay reachable in narrow windows. This sentence is "+
		"long enough to wrap onto several lines when the available width is "+
		"small, which is exactly the path the benchmark measures. ",
	40,
)

// benchRuns converts benchProse into a single styled run.
func benchRuns() []Run {
	return []Run{{Text: benchProse, Color: widget.Hex(0x1F5F4A), HasColor: true}}
}

func BenchmarkRichTextLayout(b *testing.B) {
	rt := RichText(benchRuns(), New(), SizeBody, false).(*richText)
	ctx := widget.NewContext()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rt.Layout(ctx, geometry.Loose(geometry.Sz(400, 100000)))
	}
}

// BenchmarkRichTextLayoutCold measures the re-wrap cost when the layout cache
// is invalidated every call (a width change, or a fresh widget each frame).
func BenchmarkRichTextLayoutCold(b *testing.B) {
	rt := RichText(benchRuns(), New(), SizeBody, false).(*richText)
	ctx := widget.NewContext()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rt.cacheValid = false
		rt.Layout(ctx, geometry.Loose(geometry.Sz(400, 100000)))
	}
}

func BenchmarkRichTextLayoutNarrow(b *testing.B) {
	rt := RichText(benchRuns(), New(), SizeBody, false).(*richText)
	ctx := widget.NewContext()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rt.Layout(ctx, geometry.Loose(geometry.Sz(180, 100000)))
	}
}

func BenchmarkCodeHighlight(b *testing.B) {
	th := New()
	b.ReportAllocs()
	b.SetBytes(int64(len(benchGoSource)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CodeHighlighter.Highlight(benchGoSource, "go", th)
	}
}

func BenchmarkCodeLayout(b *testing.B) {
	th := New()
	lines := CodeHighlighter.Highlight(benchGoSource, "go", th).Lines
	cw := &codeWidget{theme: th, size: SizeBody, lines: lines, lineH: SizeBody * 1.45, code: benchGoSource}
	ctx := widget.NewContext()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cw.Layout(ctx, geometry.Loose(geometry.Sz(600, 100000)))
	}
}

func BenchmarkFitTextRunes(b *testing.B) {
	runes := []rune(benchProse)
	measure := func(s string) float32 {
		var w float32
		withMetrics(func(m widget.Canvas) { w = m.MeasureText(s, SizeBody, false) })
		return w
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fitTextRunes(runes, 200, measure)
	}
}

func BenchmarkMeasureText(b *testing.B) {
	s := "The quick brown fox jumps over the lazy dog."
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		withMetrics(func(m widget.Canvas) { m.MeasureText(s, SizeBody, false) })
	}
}
