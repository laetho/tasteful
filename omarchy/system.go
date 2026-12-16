//go:build linux

package omarchy

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"

	"github.com/laetho/tasteful"
)

// The linux-only readers query live desktop signals: Hyprland's options over
// its unix socket, the shell's font base-size from shell.toml, and the
// fontconfig monospace family. They are build-tagged out of the wasm and mac
// builds, which have no Omarchy desktop; system_other.go provides the no-op
// fallback.

const (
	// hyprTimeout bounds one query to the Hyprland option/event sockets.
	hyprTimeout = 500 * time.Millisecond

	// inotifyMask is the set of events that indicate a theme or config change.
	// A theme switch replaces files and symlinks, so create/delete/move and
	// close-write all count; the dedup is the debounce, not the mask.
	inotifyMask = unix.IN_CLOSE_WRITE | unix.IN_CREATE | unix.IN_DELETE |
		unix.IN_MOVED_TO | unix.IN_MOVED_FROM | unix.IN_MODIFY | unix.IN_DELETE_SELF

	// debounce coalesces a burst of filesystem/event notifications (a theme
	// switch rewrites many files) into one rebuild.
	debounce = 40 * time.Millisecond

	// initialBackoff is the first reconnect delay for the Hyprland event
	// socket; it doubles up to maxBackoff.
	initialBackoff = 50 * time.Millisecond
	maxBackoff     = 5 * time.Second
)

// ---------------------------------------------------------------------------
// Readers
// ---------------------------------------------------------------------------

// hyprOptionsSocket returns the Hyprland option socket path, or "" when the
// Hyprland environment variables are not set (no Hyprland).
func hyprOptionsSocket(env envLookup) string {
	return hyprSocketSuffix(env, ".socket.sock")
}

// hyprEventSocket returns the Hyprland event socket path, or "" when there is
// no Hyprland.
func hyprEventSocket(env envLookup) string {
	return hyprSocketSuffix(env, ".socket2.sock")
}

func hyprSocketSuffix(env envLookup, suffix string) string {
	runtime := env("XDG_RUNTIME_DIR")
	instance := env("HYPRLAND_INSTANCE_SIGNATURE")
	if runtime == "" || instance == "" {
		return ""
	}
	return filepath.Join(runtime, "hypr", instance, suffix)
}

// hyprQueryJSON queries a Hyprland option over the unix socket and returns the
// decoded JSON object. It returns ok=false when Hyprland is absent or the
// query fails, so callers get a found/ok flag rather than an error.
func hyprQueryJSON(socket, option string) (map[string]json.RawMessage, bool) {
	if socket == "" {
		return nil, false
	}
	conn, err := net.DialTimeout("unix", socket, hyprTimeout)
	if err != nil {
		return nil, false
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(hyprTimeout))
	if _, err := fmt.Fprintf(conn, "j/getoption %s\n", option); err != nil {
		return nil, false
	}
	dec := json.NewDecoder(conn)
	var m map[string]json.RawMessage
	if err := dec.Decode(&m); err != nil {
		return nil, false
	}
	if _, ok := m["option"]; !ok {
		return nil, false
	}
	return m, true
}

// hyprRounding reads Hyprland's decoration:rounding in logical pixels.
func hyprRounding(env envLookup) (float32, bool) {
	m, ok := hyprQueryJSON(hyprOptionsSocket(env), "decoration:rounding")
	if !ok {
		return 0, false
	}
	for _, key := range []string{"int", "float"} {
		if raw, ok := m[key]; ok {
			if v, err := strconv.ParseFloat(string(raw), 32); err == nil {
				return float32(v), true
			}
		}
	}
	return 0, false
}

// hyprAnimations reads Hyprland's animations:enabled.
func hyprAnimations(env envLookup) (bool, bool) {
	m, ok := hyprQueryJSON(hyprOptionsSocket(env), "animations:enabled")
	if !ok {
		return false, false
	}
	raw, ok := m["bool"]
	if !ok {
		return false, false
	}
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return false, false
	}
	return v, true
}

// shellConfigPath returns the path of the user's Omarchy shell.toml.
func shellConfigPath(env envLookup) string {
	cfg := env("XDG_CONFIG_HOME")
	if cfg == "" {
		if home := env("HOME"); home != "" {
			cfg = filepath.Join(home, ".config")
		}
	}
	if cfg == "" {
		return ""
	}
	return filepath.Join(cfg, "omarchy", "shell.toml")
}

// readBaseSize parses the shell's [font] base-size from shell.toml (the value
// `omarchy display text size` writes, 12 by default).
func readBaseSize(env envLookup) (float32, bool) {
	path := shellConfigPath(env)
	if path == "" {
		return 0, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	return parseShellBaseSize(string(data))
}

// parseShellBaseSize is the tiny [font] section parser for shell.toml.
func parseShellBaseSize(data string) (float32, bool) {
	inFont := false
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			inFont = strings.EqualFold(strings.Trim(line, "[] \t"), "font")
			continue
		}
		if !inFont {
			continue
		}
		key, value, ok := splitAssignment(line)
		if !ok {
			continue
		}
		if key == "base-size" || key == "base_size" {
			v, err := strconv.ParseFloat(strings.Trim(value, `"' #`), 32)
			if err == nil && v > 0 {
				return float32(v), true
			}
		}
	}
	return 0, false
}

// readMonoFamily returns the fontconfig monospace family name. It tolerates
// fc-match being absent and a command that fails: both simply report not-found
// so the theme keeps its default.
func readMonoFamily() (string, bool) {
	if _, err := exec.LookPath("fc-match"); err != nil {
		return "", false
	}
	out, err := exec.Command("fc-match", "-f", "%{family[0]}", "monospace").Output()
	if err != nil {
		return "", false
	}
	name := strings.TrimSpace(string(out))
	if name == "" {
		return "", false
	}
	return name, true
}

// readSystem gathers the enabled desktop signals into one result.
func readSystem(o systemOptions, env envLookup) systemSignal {
	var sig systemSignal
	if o.radius {
		if v, ok := hyprRounding(env); ok {
			sig.rounding, sig.roundingOK = v, true
		}
	}
	if o.textScale {
		if v, ok := readBaseSize(env); ok {
			sig.baseSize, sig.textScaleFound = v, true
		}
	}
	if o.mono {
		if v, ok := readMonoFamily(); ok {
			sig.mono, sig.monoFound = v, true
		}
	}
	if o.reducedMotion {
		if v, ok := hyprAnimations(env); ok {
			sig.animationsEnabled, sig.reducedMotionFound = v, true
		}
	}
	return sig
}

// applySystem overlays the detected desktop signals onto a base theme.
func applySystem(theme *tasteful.Theme, o systemOptions, sig systemSignal) *tasteful.Theme {
	if o.radius && sig.roundingOK {
		theme = theme.WithRadii(tasteful.RadiiFromRounding(sig.rounding))
	}
	if o.textScale && sig.textScaleFound {
		// Omarchy scales type by base-size/12: a 12px default is the reference,
		// a larger base grows every Tasteful font size the same way.
		theme.TextScale = float32(math.Round(float64(sig.baseSize)/12*1000) / 1000)
	}
	if o.mono && sig.monoFound {
		theme.MonoFamily = sig.mono
	}
	if o.reducedMotion && sig.reducedMotionFound {
		theme.Motion.Reduced = !sig.animationsEnabled
	}
	return theme
}

// ThemeFromSystem builds a Tasteful theme from the active Omarchy desktop: the
// color palette, Hyprland's corner rounding (mapped through
// [tasteful.RadiiFromRounding]), the shell text size (TextScale = base/12),
// the monospace family, and the reduced-motion flag from animations:enabled.
//
// It never surfaces an error to the UI: when Omarchy or Hyprland is absent, or
// a signal cannot be read, that signal keeps the Tasteful default. Pass a
// SystemOption such as [WithoutTextScale] to drop a signal.
//
//	theme, err := omarchy.ThemeFromSystem(omarchy.WithoutRadius())
func ThemeFromSystem(opts ...SystemOption) (*tasteful.Theme, error) {
	o := defaultSystemOptions()
	for _, opt := range opts {
		opt(&o)
	}
	theme := themeFromPalette(o, os.Getenv)
	sig := readSystem(o, os.Getenv)
	theme = applySystem(theme, o, sig)
	return theme, nil
}

// ---------------------------------------------------------------------------
// Watch
// ---------------------------------------------------------------------------

// Watch reports the Omarchy theme to onChange whenever the live desktop
// changes: the palette/theme directory (re-armed after a switch, which
// replaces it), the shell.toml text size, Hyprland's rounding or animations.
//
// It reads the desktop signals and calls onChange with the resulting theme on
// start and then again on each change. A burst of notification events (a theme
// switch rewrites many files) is debounced to one rebuild. onChange runs on the
// watcher goroutine and must hop to the UI thread; the caller owns the theme
// (it is rebuilt, not mutated in place). Watch blocks until ctx is cancelled,
// then stops every goroutine cleanly.
//
// When Omarchy or Hyprland is absent, Watch still runs and reports the Tasteful
// default theme, so a future change (e.g. Omarchy being installed) arrives
// without a restart.
//
// Watch never polls on a timer: it only uses the debounce that coalesces a
// burst of notifications and the reconnect backoff for a dropped Hyprland event
// socket. All unpolled waits end when ctx is cancelled.
func Watch(ctx context.Context, onChange func(*tasteful.Theme), opts ...SystemOption) {
	o := defaultSystemOptions()
	for _, opt := range opts {
		opt(&o)
	}
	newWatcher(ctx, onChange, o).run()
}

// newWatcher builds a watcher with the default timings and the real
// environment. Tests construct one directly to inject paths, environment and
// short debounce/backoff values.
func newWatcher(ctx context.Context, onChange func(*tasteful.Theme), o systemOptions) *watcher {
	return &watcher{
		ctx:            ctx,
		onChange:       onChange,
		opts:           o,
		trigger:        make(chan struct{}, 1),
		getenv:         os.Getenv,
		debounce:       debounce,
		initialBackoff: initialBackoff,
		maxBackoff:     maxBackoff,
	}
}

// watcher wraps the inotify reader, the Hyprland event-socket loop and the
// debounce timer behind one ctx-scoped goroutine. All internal goroutines are
// tracked in wg so run returns only after each has stopped.
type watcher struct {
	ctx      context.Context
	onChange func(*tasteful.Theme)
	opts     systemOptions
	trigger  chan struct{}

	// getenv resolves the desktop env so tests can point the watcher at a
	// sandbox without touching the host's real environment.
	getenv envLookup

	// reader is the inotify fd wrapped as a pollable *os.File, so Close
	// interrupts a concurrent Read blocked in the runtime netpoller.
	reader *os.File

	// debounce coalesces a burst of notification events into one rebuild.
	debounce time.Duration

	// initialBackoff and maxBackoff bound the Hyprland event-socket reconnect.
	initialBackoff time.Duration
	maxBackoff     time.Duration

	wg sync.WaitGroup
}

func (w *watcher) run() {
	// Arm the inotify watches and start the Hyprland socket loop first, so that
	// by the time the initial state is reported the watchers are live: a caller
	// that reacts to the first onChange can immediately trigger a change and be
	// sure it is observed.
	//
	// The inotify fd is opened non-blocking and wrapped as a pollable file, so
	// reads go through the runtime netpoller and closing the file (on ctx.Done)
	// provably unblocks a goroutine stuck in Read. A blocking read on a raw fd
	// is never woken by close(2).
	if fd, err := unix.InotifyInit1(unix.IN_NONBLOCK | unix.IN_CLOEXEC); err == nil {
		w.reader = os.NewFile(uintptr(fd), "inotify")
		w.arm()
		w.wg.Add(1)
		go func() { defer w.wg.Done(); w.readInotify() }()
	}

	if socket := hyprEventSocket(w.getenv); socket != "" {
		w.wg.Add(1)
		go func() { defer w.wg.Done(); w.watchSocket(socket) }()
	}

	// Report the current state once, synchronously, so apps never have to
	// initialise with a stale theme.
	w.emit()

	var timer *time.Timer
	var timerC <-chan time.Time
	for {
		select {
		case <-w.ctx.Done():
			// Close the pollable inotify file (unblocking the reader) and then
			// wait for every tracked goroutine to exit before returning.
			if w.reader != nil {
				_ = w.reader.Close()
			}
			w.wg.Wait()
			return
		case <-w.trigger:
			if timer == nil {
				timer = time.NewTimer(w.debounce)
			} else {
				timer.Reset(w.debounce)
			}
			timerC = timer.C
		case <-timerC:
			timerC = nil
			// The theme dir may have been replaced; re-arm so future edits
			// under the new directory are seen.
			w.arm()
			w.emit()
		}
	}
}

// emit rebuilds the theme from the current signals and reports it.
func (w *watcher) emit() {
	theme := themeFromPalette(w.opts, w.getenv)
	sig := readSystem(w.opts, w.getenv)
	theme = applySystem(theme, w.opts, sig)
	w.onChange(theme)
}

// arm adds inotify watches for every directory that can hold the current
// theme or the shell config. Re-arming after a burst handles a theme switch
// that replaced the current directory with a new directory.
func (w *watcher) arm() {
	if w.reader == nil {
		return
	}
	fd := int(w.reader.Fd())
	for _, dir := range w.watchDirs() {
		if dir == "" {
			continue
		}
		// Only existing directories are watchable; a missing one is watched
		// via its (existing) ancestor when it appears later.
		if !isDir(dir) {
			continue
		}
		_, _ = unix.InotifyAddWatch(fd, dir, inotifyMask)
	}
}

// watchDirs returns the directories to watch: the discovered theme dir and its
// parents, the state/config `current` candidates and their parents, and the
// shell config directory (where shell.toml lives).
func (w *watcher) watchDirs() []string {
	var dirs []string
	seen := make(map[string]bool)
	add := func(d string) {
		if d == "" || seen[d] {
			return
		}
		seen[d] = true
		dirs = append(dirs, d)
	}

	if dir, err := discover(w.getenv); err == nil {
		add(dir)
		add(filepath.Dir(dir))
	}
	for _, cand := range currentThemeCandidates(w.getenv) {
		add(cand)
		add(filepath.Dir(cand))
	}
	if sh := shellConfigPath(w.getenv); sh != "" {
		add(filepath.Dir(sh))
	}
	return dirs
}

// currentThemeCandidates returns the `current` theme directory/symlink paths
// the same way Discover resolves them, without requiring them to exist.
func currentThemeCandidates(env envLookup) []string {
	var paths []string
	if state := env("XDG_STATE_HOME"); state != "" {
		paths = append(paths, filepath.Join(state, "omarchy", "current"))
	} else if home := env("HOME"); home != "" {
		paths = append(paths, filepath.Join(home, ".local", "state", "omarchy", "current"))
	}
	if cfg := env("XDG_CONFIG_HOME"); cfg != "" {
		paths = append(paths, filepath.Join(cfg, "omarchy", "current"))
	} else if home := env("HOME"); home != "" {
		paths = append(paths, filepath.Join(home, ".config", "omarchy", "current"))
	}
	return paths
}

func isDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

// readInotify blocks on the pollable inotify file, forwarding every relevant
// event to the debounce trigger. Closing the file (on ctx.Done) unblocks a
// concurrent Read and ends this loop; otherwise a transient error (e.g. a
// watch removed with its directory) re-arms and stays up.
func (w *watcher) readInotify() {
	buf := make([]byte, 4096)
	for {
		n, err := w.reader.Read(buf)
		if err != nil || n <= 0 {
			select {
			case <-w.ctx.Done():
				return
			default:
				// A transient read error (e.g. a watch removed with the dir)
				// is not fatal: re-arm and keep going.
				w.arm()
			}
			continue
		}
		var offset int
		for offset < n {
			ev := (*unix.InotifyEvent)(unsafe.Pointer(&buf[offset]))
			w.triggerNoBlock()
			offset += unix.SizeofInotifyEvent + int(ev.Len)
		}
	}
}

// watchSocket maintains the Hyprland event socket: it reconnects with backoff
// when the socket drops, re-queries on (re)connect, and notifies on every
// `configreloaded>>` line. It exits when ctx is cancelled: a per-connection
// helper closes the conn so a blocked Read returns, and the reconnect backoff
// sleep also selects on ctx.Done.
func (w *watcher) watchSocket(socket string) {
	backoff := w.initialBackoff
	var conn net.Conn
	var r *bufio.Reader
	for {
		if conn == nil {
			c, err := net.DialTimeout("unix", socket, hyprTimeout)
			if err != nil {
				select {
				case <-w.ctx.Done():
					return
				case <-time.After(backoff):
					backoff = w.nextBackoff(backoff)
				}
				continue
			}
			conn = c
			r = bufio.NewReader(c)
			w.triggerNoBlock() // a (re)connect is a change
			// Close the connection when ctx ends so the blocking read below
			// returns and this goroutine exits.
			go func(c net.Conn) {
				<-w.ctx.Done()
				_ = c.Close()
			}(conn)
		}
		line, err := r.ReadString('\n')
		if err != nil {
			_ = conn.Close()
			conn = nil
			backoff = w.nextBackoff(backoff)
			select {
			case <-w.ctx.Done():
				return
			default:
			}
			continue
		}
		backoff = w.initialBackoff
		if strings.HasPrefix(line, "configreloaded>>") {
			w.triggerNoBlock()
		}
	}
}

func (w *watcher) nextBackoff(b time.Duration) time.Duration {
	b *= 2
	if b > w.maxBackoff {
		return w.maxBackoff
	}
	return b
}

// triggerNoBlock queues one debounce pulse without blocking the caller.
func (w *watcher) triggerNoBlock() {
	select {
	case w.trigger <- struct{}{}:
	default:
	}
}
