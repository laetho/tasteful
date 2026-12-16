//go:build linux

package omarchy

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// onChangeRecorder collects the themes Watch reports. count() is the source of
// truth for the tests; ch is only a wakeup so waitFor can block cheaply.
type onChangeRecorder struct {
	mu     sync.Mutex
	themes []*tasteful.Theme
	ch     chan struct{}
}

func (r *onChangeRecorder) onChange(t *tasteful.Theme) {
	r.mu.Lock()
	r.themes = append(r.themes, t)
	r.mu.Unlock()
	select {
	case r.ch <- struct{}{}:
	default:
	}
}

func (r *onChangeRecorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.themes)
}

func (r *onChangeRecorder) last() *tasteful.Theme {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.themes) == 0 {
		return nil
	}
	return r.themes[len(r.themes)-1]
}

func (r *onChangeRecorder) waitFor(t *testing.T, n int, timeout time.Duration) {
	t.Helper()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for r.count() < n {
		select {
		case <-r.ch:
		case <-deadline.C:
			t.Fatalf("timed out waiting for %d onChange callbacks (have %d)", n, r.count())
		}
	}
}

// next waits for exactly one new onChange and returns the theme it reported.
func (r *onChangeRecorder) next(t *testing.T, timeout time.Duration) *tasteful.Theme {
	t.Helper()
	r.waitFor(t, r.count()+1, timeout)
	return r.last()
}

// waitUntil polls cond until it is true or the deadline passes.
func waitUntil(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for condition")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// ---------------------------------------------------------------------------
// Fake Hyprland
// ---------------------------------------------------------------------------

// fakeHyprServer answers the option socket with the current rounding value and
// keeps event-socket connections for the test to write `configreloaded` lines
// to. rejectFirst drops the first N event connections to exercise reconnect.
type fakeHyprServer struct {
	rounding    atomic.Int64
	animEnabled atomic.Bool

	rejectFirst int

	mu       sync.Mutex
	conns    []net.Conn
	lastConn net.Conn
	optLn    net.Listener
	evLn     net.Listener
}

func newFakeHypr(t *testing.T, runtimeDir, instance string, rejectFirst int) *fakeHyprServer {
	t.Helper()
	dir := filepath.Join(runtimeDir, "hypr", instance)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	s := &fakeHyprServer{rejectFirst: rejectFirst}
	s.rounding.Store(6)
	s.animEnabled.Store(true)

	optLn, err := net.Listen("unix", filepath.Join(dir, ".socket.sock"))
	if err != nil {
		t.Fatalf("options socket: %v", err)
	}
	s.optLn = optLn
	go s.optLoop(optLn)

	evLn, err := net.Listen("unix", filepath.Join(dir, ".socket2.sock"))
	if err != nil {
		t.Fatalf("event socket: %v", err)
	}
	s.evLn = evLn
	go s.evLoop(evLn)

	t.Cleanup(s.close)
	return s
}

func (s *fakeHyprServer) optLoop(ln net.Listener) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go s.handleOpt(c)
	}
}

func (s *fakeHyprServer) handleOpt(c net.Conn) {
	defer c.Close()
	br := bufio.NewReader(c)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "j/getoption ") {
			continue
		}
		opt := strings.TrimPrefix(line, "j/getoption ")
		var resp string
		switch opt {
		case "decoration:rounding":
			r := s.rounding.Load()
			resp = fmt.Sprintf(`{"option":"decoration:rounding","int":%d,"float":%d}`, r, r)
		case "animations:enabled":
			resp = fmt.Sprintf(`{"option":"animations:enabled","bool":%v}`, s.animEnabled.Load())
		default:
			resp = fmt.Sprintf(`{"option":%q}`, opt)
		}
		if _, err := io.WriteString(c, resp+"\n"); err != nil {
			return
		}
	}
}

func (s *fakeHyprServer) evLoop(ln net.Listener) {
	n := 0
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		s.conns = append(s.conns, c)
		s.mu.Unlock()
		n++
		if n <= s.rejectFirst {
			_ = c.Close()
			continue
		}
		s.mu.Lock()
		s.lastConn = c
		s.mu.Unlock()
	}
}

// hasLiveConn reports whether a kept event connection is established (i.e. the
// watcher has reconnected after any dropped connection).
func (s *fakeHyprServer) hasLiveConn() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastConn != nil
}

// send writes a line to the current live event connection, waiting up to the
// deadline for one to exist (the watcher may still be reconnecting).
func (s *fakeHyprServer) send(line string) error {
	deadline := time.Now().Add(2 * time.Second)
	for {
		s.mu.Lock()
		c := s.lastConn
		s.mu.Unlock()
		if c != nil {
			if _, err := io.WriteString(c, line); err == nil {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("no live event connection to send to")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (s *fakeHyprServer) close() {
	s.mu.Lock()
	for _, c := range s.conns {
		_ = c.Close()
	}
	s.mu.Unlock()
	if s.optLn != nil {
		_ = s.optLn.Close()
	}
	if s.evLn != nil {
		_ = s.evLn.Close()
	}
}

// ---------------------------------------------------------------------------
// Watch tests
// ---------------------------------------------------------------------------

// paletteBody builds a minimal Omarchy colors.toml with the given accent.
func paletteBody(accent string) string {
	return fmt.Sprintf("mode = \"light\"\nbackground = \"#ffffff\"\nforeground = \"#000000\"\naccent = %q\n", accent)
}

// switchTheme performs the `omarchy theme set` sequence: write next/, remove
// current/theme, then move next onto current/theme.
func switchTheme(t *testing.T, state, accent string) {
	t.Helper()
	parent := filepath.Join(state, "omarchy")
	current := filepath.Join(parent, "current")
	next := filepath.Join(parent, "next")
	if err := os.RemoveAll(next); err != nil {
		t.Fatal(err)
	}
	writeTheme(t, parent, "next", paletteBody(accent))
	if err := os.RemoveAll(filepath.Join(current, "theme")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(next, filepath.Join(current, "theme")); err != nil {
		t.Fatal(err)
	}
}

func watcherOptions() systemOptions {
	o := defaultSystemOptions()
	// Keep the watcher hermetic: never spawn fc-match, and only exercise the
	// signal each test asserts on.
	o.mono = false
	return o
}

func TestWatchThemeSwitchDebounced(t *testing.T) {
	root := t.TempDir()
	state := filepath.Join(root, "state")
	writeTheme(t, filepath.Join(state, "omarchy", "current"), "theme", paletteBody("#111111"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rec := &onChangeRecorder{ch: make(chan struct{}, 64)}
	w := newWatcher(ctx, rec.onChange, watcherOptions())
	w.getenv = env(map[string]string{
		"XDG_STATE_HOME":              state,
		"XDG_CONFIG_HOME":             filepath.Join(root, "cfg"),
		"HOME":                        filepath.Join(root, "home"),
		"XDG_RUNTIME_DIR":             "",
		"HYPRLAND_INSTANCE_SIGNATURE": "",
	})
	w.debounce = 80 * time.Millisecond

	go w.run()
	rec.waitFor(t, 1, 3*time.Second)
	if got := rec.last().Colors.Accent; got != widget.Hex(0x111111) {
		t.Fatalf("initial accent = %v, want the first palette", got)
	}

	switchTheme(t, state, "#222222")

	// The whole switch is one burst; exactly one rebuild with the new palette.
	rec.waitFor(t, 2, 5*time.Second)
	if got := rec.last().Colors.Accent; got != widget.Hex(0x222222) {
		t.Fatalf("accent after switch = %v, want the second palette", got)
	}
	time.Sleep(2 * w.debounce)
	if n := rec.count(); n != 2 {
		t.Fatalf("expected exactly one onChange after the switch burst, got %d callbacks", n)
	}
}

func TestWatchRearmsAfterThemeDirReplaced(t *testing.T) {
	root := t.TempDir()
	state := filepath.Join(root, "state")
	writeTheme(t, filepath.Join(state, "omarchy", "current"), "theme", paletteBody("#111111"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rec := &onChangeRecorder{ch: make(chan struct{}, 64)}
	w := newWatcher(ctx, rec.onChange, watcherOptions())
	w.getenv = env(map[string]string{
		"XDG_STATE_HOME":              state,
		"XDG_CONFIG_HOME":             filepath.Join(root, "cfg"),
		"HOME":                        filepath.Join(root, "home"),
		"XDG_RUNTIME_DIR":             "",
		"HYPRLAND_INSTANCE_SIGNATURE": "",
	})
	w.debounce = 80 * time.Millisecond

	go w.run()
	rec.waitFor(t, 1, 3*time.Second)

	switchTheme(t, state, "#222222")
	rec.waitFor(t, 2, 5*time.Second)

	// A second switch after the theme dir was replaced must still be seen.
	switchTheme(t, state, "#333333")
	rec.waitFor(t, 3, 5*time.Second)
	if got := rec.last().Colors.Accent; got != widget.Hex(0x333333) {
		t.Fatalf("accent after second switch = %v, want the third palette", got)
	}
}

func TestWatchShellTomlBaseSize(t *testing.T) {
	root := t.TempDir()
	cfg := filepath.Join(root, "cfg")
	if err := os.MkdirAll(filepath.Join(cfg, "omarchy"), 0o755); err != nil {
		t.Fatal(err)
	}
	shell := filepath.Join(cfg, "omarchy", "shell.toml")
	if err := os.WriteFile(shell, []byte("[font]\nbase-size = 12\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rec := &onChangeRecorder{ch: make(chan struct{}, 64)}
	o := watcherOptions()
	o.textScale = true
	o.radius = false
	o.reducedMotion = false
	w := newWatcher(ctx, rec.onChange, o)
	w.getenv = env(map[string]string{
		"XDG_CONFIG_HOME": cfg,
		"HOME":            filepath.Join(root, "home"),
	})
	w.debounce = 80 * time.Millisecond

	go w.run()
	rec.waitFor(t, 1, 3*time.Second)
	if got := rec.last().TextScale; got != 1 {
		t.Fatalf("initial TextScale = %v, want 1 for base 12", got)
	}

	if err := os.WriteFile(shell, []byte("[font]\nbase-size = 16\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec.waitFor(t, 2, 5*time.Second)
	if got := rec.last().TextScale; got != 1.333 {
		t.Fatalf("TextScale after base 16 = %v, want 1.333", got)
	}
}

func TestWatchHyprlandConfigReloaded(t *testing.T) {
	root := t.TempDir()
	srv := newFakeHypr(t, filepath.Join(root, "runtime"), "ins_0", 0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rec := &onChangeRecorder{ch: make(chan struct{}, 64)}
	o := watcherOptions()
	o.textScale = false
	o.reducedMotion = false
	w := newWatcher(ctx, rec.onChange, o)
	w.getenv = env(map[string]string{
		"XDG_RUNTIME_DIR":             filepath.Join(root, "runtime"),
		"HYPRLAND_INSTANCE_SIGNATURE": "ins_0",
		"XDG_CONFIG_HOME":             filepath.Join(root, "cfg"),
		"HOME":                        filepath.Join(root, "home"),
	})
	w.debounce = 30 * time.Millisecond

	go w.run()
	rec.waitFor(t, 2, 3*time.Second) // initial + event-socket connect
	if got := rec.last().Radii().S; got != 6 {
		t.Fatalf("rounding before reload = %v, want 6", got)
	}

	srv.rounding.Store(0)
	if err := srv.send("configreloaded>>\n"); err != nil {
		t.Fatalf("send configreloaded: %v", err)
	}
	if got := rec.next(t, 5*time.Second).Radii().S; got != 0 {
		t.Fatalf("rounding after reload = %v, want 0", got)
	}
}

func TestWatchHyprlandReconnect(t *testing.T) {
	root := t.TempDir()
	srv := newFakeHypr(t, filepath.Join(root, "runtime"), "ins_0", 1)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rec := &onChangeRecorder{ch: make(chan struct{}, 64)}
	o := watcherOptions()
	o.textScale = false
	o.reducedMotion = false
	w := newWatcher(ctx, rec.onChange, o)
	w.getenv = env(map[string]string{
		"XDG_RUNTIME_DIR":             filepath.Join(root, "runtime"),
		"HYPRLAND_INSTANCE_SIGNATURE": "ins_0",
		"XDG_CONFIG_HOME":             filepath.Join(root, "cfg"),
		"HOME":                        filepath.Join(root, "home"),
	})
	w.debounce = 10 * time.Millisecond
	w.initialBackoff = 20 * time.Millisecond
	w.maxBackoff = 80 * time.Millisecond

	go w.run()
	rec.waitFor(t, 1, 3*time.Second)

	// Wait for the drop+backoff+reconnect to restore a live event connection,
	// then let the reconnect-triggered rebuild read the (still 6) rounding.
	waitUntil(t, 3*time.Second, srv.hasLiveConn)
	time.Sleep(50 * time.Millisecond)
	if got := rec.last().Radii().S; got != 6 {
		t.Fatalf("rounding after reconnect = %v, want 6", got)
	}

	srv.rounding.Store(0)
	if err := srv.send("configreloaded>>\n"); err != nil {
		t.Fatalf("send configreloaded after reconnect: %v", err)
	}
	if got := rec.next(t, 5*time.Second).Radii().S; got != 0 {
		t.Fatalf("rounding after reconnect+reload = %v, want 0", got)
	}
}

func TestWatchNoDesktop(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rec := &onChangeRecorder{ch: make(chan struct{}, 64)}
	w := newWatcher(ctx, rec.onChange, watcherOptions())
	w.getenv = env(map[string]string{
		"HOME":                        filepath.Join(root, "empty"),
		"XDG_CONFIG_HOME":             filepath.Join(root, "nocfg"),
		"XDG_STATE_HOME":              filepath.Join(root, "nostate"),
		"XDG_RUNTIME_DIR":             "",
		"HYPRLAND_INSTANCE_SIGNATURE": "",
	})
	w.debounce = 20 * time.Millisecond

	done := make(chan struct{})
	go func() { w.run(); close(done) }()

	rec.waitFor(t, 1, 2*time.Second) // exactly the synchronous initial report
	if n := rec.count(); n != 1 {
		t.Fatalf("no-desktop watch reported %d callbacks, want 1", n)
	}
	// It must not spin or error, and stop cleanly on cancel.
	time.Sleep(100 * time.Millisecond)
	if n := rec.count(); n != 1 {
		t.Fatalf("no-desktop watch spun: %d callbacks after settling", n)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("no-desktop watcher did not stop on cancel")
	}
}

func TestWatchStopsOnCancel(t *testing.T) {
	root := t.TempDir()
	cfg := filepath.Join(root, "cfg")
	if err := os.MkdirAll(filepath.Join(cfg, "omarchy"), 0o755); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	rec := &onChangeRecorder{ch: make(chan struct{}, 64)}
	w := newWatcher(ctx, rec.onChange, watcherOptions())
	w.getenv = env(map[string]string{
		"HOME":            filepath.Join(root, "home"),
		"XDG_CONFIG_HOME": cfg,
	})
	w.debounce = 20 * time.Millisecond
	w.initialBackoff = 10 * time.Millisecond
	w.maxBackoff = 40 * time.Millisecond

	before := runtime.NumGoroutine()
	done := make(chan struct{})
	go func() { w.run(); close(done) }()
	rec.waitFor(t, 1, 2*time.Second)

	// Let the inotify reader settle into its blocked Read before cancelling.
	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("watcher did not stop on cancel (run() never returned)")
	}

	// The blocked inotify reader must have exited (and any other goroutine),
	// returning the process to its pre-watch goroutine count.
	deadline := time.Now().Add(1500 * time.Millisecond)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if after := runtime.NumGoroutine(); after > before {
		t.Fatalf("goroutine leak: %d after cancel, baseline %d", after, before)
	}
}
