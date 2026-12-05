package component

import (
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful/theme"
)

func newTestStatusDot(t *testing.T, opts ...StatusDotOption) (*statusDotWidget, widget.Context) {
	t.Helper()
	w, ok := StatusDot(tasteful.New(), opts...).(*statusDotWidget)
	if !ok {
		t.Fatalf("StatusDot returned %T, want *statusDotWidget", w)
	}
	ctx := widget.NewContext()
	size := w.Layout(ctx, geometry.Loose(geometry.Sz(300, 40)))
	w.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return w, ctx
}

func TestStatusDotLayout(t *testing.T) {
	bare, _ := newTestStatusDot(t)
	if got := bare.Bounds().Size(); got != geometry.Sz(statusDotSize, statusDotSize) {
		t.Fatalf("bare dot size = %v, want %v", got, geometry.Sz(statusDotSize, statusDotSize))
	}

	big, _ := newTestStatusDot(t, StatusDotSize(10))
	if big.Bounds().Width() != 10 || big.Bounds().Height() != 10 {
		t.Fatalf("sized dot = %v, want 10x10", big.Bounds().Size())
	}

	labelled, _ := newTestStatusDot(t, StatusDotLabel("Synced"))
	if labelled.Bounds().Width() <= statusDotSize {
		t.Fatalf("labelled dot width = %v, want > %v", labelled.Bounds().Width(), statusDotSize)
	}
}

func TestStatusDotDefaultsNeutral(t *testing.T) {
	w, _ := newTestStatusDot(t)
	if w.cfg.variant != StatusNeutral {
		t.Fatalf("variant = %v, want StatusNeutral", w.cfg.variant)
	}
	if w.pulses() {
		t.Fatal("neutral dot must not pulse by default")
	}
}

func TestStatusDotBusyPulses(t *testing.T) {
	w, _ := newTestStatusDot(t, StatusDotVariant(StatusBusy))
	if !w.pulses() {
		t.Fatal("busy dot must pulse by default")
	}

	// An explicit override wins over the variant default.
	off, _ := newTestStatusDot(t, StatusDotVariant(StatusBusy), StatusDotPulse(false))
	if off.pulses() {
		t.Fatal("StatusDotPulse(false) must disable the pulse")
	}
	on, _ := newTestStatusDot(t, StatusDotVariant(StatusOK), StatusDotPulse(true))
	if !on.pulses() {
		t.Fatal("StatusDotPulse(true) must enable the pulse")
	}
}

func TestStatusDotAccessibility(t *testing.T) {
	w, _ := newTestStatusDot(t, StatusDotVariant(StatusBusy))
	acc, ok := any(w).(a11y.Accessible)
	if !ok {
		t.Fatal("status dot must implement a11y.Accessible")
	}
	if got := acc.AccessibilityLabel(); got != "Busy" {
		t.Fatalf("label = %q, want %q", got, "Busy")
	}
	if !acc.AccessibilityState().Busy {
		t.Fatal("busy dot must report State.Busy")
	}

	labelled, _ := newTestStatusDot(t, StatusDotLabel("Writing changes"))
	acc = any(labelled).(a11y.Accessible)
	if got := acc.AccessibilityLabel(); got != "Writing changes" {
		t.Fatalf("label = %q, want %q", got, "Writing changes")
	}
	if got := acc.AccessibilityRole(); got != a11y.RoleStatusBar {
		t.Fatalf("role = %v, want RoleStatusBar", got)
	}

	okDot, _ := newTestStatusDot(t, StatusDotVariant(StatusOK))
	if got := any(okDot).(a11y.Accessible).AccessibilityLabel(); got != "OK" {
		t.Fatalf("ok label = %q, want %q", got, "OK")
	}
}
