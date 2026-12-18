package component

import (
	"time"

	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// MotionState is an app-owned record of in-flight transitions that outlives
// widget-tree rebuilds.
//
// Tasteful's animated widgets keep their transition state inside the widget. An
// app that rebuilds its whole tree on every state change therefore loses that
// state, and a freshly built widget must start settled (so a rebuild never
// replays a fade that already finished). The result is that selection fades and
// the panel collapse animation silently stop working across rebuilds.
//
// A MotionState moves that state outside the widgets. Create one per window
// with [NewMotionState], pass it to the animated widgets with options such as
// [SideNavMotion], [SectionListMotion] and [PanelSplitMotion], and key each
// entry by a stable id (a nav item's label, a section row's label, or the panel
// key). A widget built with a state entry continues the transition it was
// already running instead of starting settled, so a mid-transition rebuild
// carries on smoothly.
//
// An entry's lifetime is tied to tree membership, not to whether the widget
// happens to redraw: widgets mark their keys when they are built (during
// [MotionState.BeginBuild]'s following construction), and the app prunes right
// after a rebuild so keys for widgets that were removed from the tree are
// dropped. Because a retained renderer may not redraw an unchanged widget for
// many frames, keying lifetime to draws would silently prune live entries while
// the app is idle.
//
// Without a MotionState, every widget behaves exactly as today: transitions are
// widget-local and a rebuild starts settled.
//
// MotionState is for single-threaded UI use only. It must not be shared across
// windows, and it must not be mutated from a background goroutine.
type MotionState struct {
	entries map[string]*motionEntry
	stamp   map[string]int // key -> build generation it was last marked in
	gen     int            // the current build generation
	// now is the clock used to stamp the time of the last entry update, so a
	// transition that is not touched for a while can be identified as stale. It
	// defaults to [time.Now]; tests inject a fixed clock.
	now func() time.Time
	// last is the wall-clock time of the most recent entry update.
	last time.Time
}

// NewMotionState returns an empty motion state. The app should create one per
// window and keep it for the window's lifetime, passing it to the animated
// widgets through the SideNavMotion/SectionListMotion/PanelSplitMotion options.
func NewMotionState() *MotionState {
	return &MotionState{
		entries: make(map[string]*motionEntry),
		stamp:   make(map[string]int),
		now:     time.Now,
	}
}

// motionEntry is one animated element's persisted progress. A single entry
// holds both flavours of transition — a colour fade and a panel ratio — so a
// key maps to exactly the transition the owning widget uses.
type motionEntry struct {
	kind    motionKind
	fade    colorFadeState
	ratio   ratioState
	pill    segmentedState
	tooltip tooltipState
}

// motionKind distinguishes the transition flavour a key is used for.
type motionKind int

const (
	motionColor motionKind = iota
	motionRatio
	motionSegmented
	motionTooltip
)

// Entry returns (creating if needed) the entry for key and records that the key
// was part of the latest build. Widgets call this when they are constructed (and
// again when they resolve a transition), so an entry survives as long as its
// widget is in the tree and is dropped by [MotionState.Prune] once a rebuild
// no longer constructs it.
func (s *MotionState) Entry(key string) *motionEntry {
	s.last = s.now()
	s.stamp[key] = s.gen
	e := s.entries[key]
	if e == nil {
		e = &motionEntry{}
		s.entries[key] = e
	}
	return e
}

// BeginBuild starts a new tree build. It should be called once at the start of
// a rebuild that is followed by [MotionState.Prune]; construction then marks
// every key it builds, so the prune drops keys whose widgets left the tree
// while keeping every key from the latest build. Calling BeginBuild is only
// needed when the app prunes on rebuilds; without it, gen stays put and pruning
// is a no-op against live keys.
func (s *MotionState) BeginBuild() { s.gen++ }

// Prune drops entries whose keys were not part of the latest build, so entries
// for keys that disappear (widgets removed from the tree, a section row deleted,
// a nav destination removed) do not accumulate. Call it right after a rebuild
// has marked its keys. Entries that simply were not redrawn (a retained renderer
// skipping an unchanged widget) are kept: they were marked when the widget was
// built, so an idle frame never prunes a live selection fade.
func (s *MotionState) Prune() {
	for key := range s.entries {
		if s.stamp[key] < s.gen {
			delete(s.entries, key)
		}
	}
}

// colorFadeState is the persisted state of one colour transition.
type colorFadeState struct {
	curr     widget.Color // colour drawn this frame
	from     widget.Color // transition start
	to       widget.Color // transition end
	t        float32      // transition progress, 0..1
	resolved bool         // has the fade reached a target at least once?
}

// ratioState is the persisted state of one PanelSplit collapse/expand
// transition.
type ratioState struct {
	init          bool    // displayRatio has been seeded from a first layout
	display       float32 // the ratio actually applied to the split
	lastSize      float32 // the sized-panel pixel size at the last layout
	lastCollapsed bool    // the collapsed state displayRatio is settled toward
	animating     bool    // a collapse/expand transition is still easing
	from, to      float32 // the ratio range the current transition spans
	t             float32 // transition progress, 0..1
}

// segmentedState is the persisted position of a [Segmented] pill, in segment
// index space. It lets a rebuilt control continue a pill slide instead of
// starting settled at the new selection.
type segmentedState struct {
	init bool    // the pill has been seeded from a first animation pass
	anim float32 // the pill's current position, in segment index space
}

// tooltipState records the overlay a keyed widget pushed for its hover tooltip
// so a whole-tree rebuild can replace it at the rebuilt widget's new bounds
// instead of leaving a stale overlay behind (or stacking a duplicate).
type tooltipState struct {
	open  bool
	owner widget.Widget
	tip   widget.Widget
}

// stampPassContext is implemented by a context used for a bounds-only Draw
// pass: it needs widgets to populate their child bounds and screen origins
// without painting or advancing transitions.
type stampPassContext interface {
	StampPass() bool
}

// inStampPass reports whether ctx is a bounds-only stamp Draw pass.
func inStampPass(ctx widget.Context) bool {
	sp, ok := ctx.(stampPassContext)
	return ok && sp.StampPass()
}

// resolveFade eases a colour fade toward target over [tasteful.MotionFast] with
// [tasteful.SmoothStep]. It returns true while the fade is still running, so
// the caller can stop scheduling animation frames once it settles.
//
// It snaps to the target on its first resolution (a freshly built widget
// renders settled) and whenever the theme is reduced-motion.
func resolveFade(f *colorFadeState, theme *tasteful.Theme, ctx widget.Context, target widget.Color) bool {
	if inStampPass(ctx) {
		return false
	}
	if !f.resolved {
		f.curr, f.from, f.to, f.t = target, target, target, 1
		f.resolved = true
		return false
	}
	if target == f.to {
		return advanceFade(f, theme, ctx)
	}
	if reducedMotion(theme) {
		f.curr, f.from, f.to, f.t = target, target, target, 1
		return false
	}
	f.from, f.to, f.t = f.curr, target, 0
	return advanceFade(f, theme, ctx)
}

// advanceFade steps the fade by the frame delta and reports whether it is still
// running.
func advanceFade(f *colorFadeState, theme *tasteful.Theme, ctx widget.Context) bool {
	if f.t >= 1 {
		return false
	}
	dt := float32(ctx.DeltaTime().Seconds())
	if dt <= 0 {
		dt = 1.0 / 60.0
	}
	m := motionOf(theme)
	f.t += dt / float32(m.Fast.Seconds())
	if f.t >= 1 {
		f.t = 1
		f.curr = f.to
		return false
	}
	f.curr = f.from.Lerp(f.to, m.Standard(f.t))
	return true
}
