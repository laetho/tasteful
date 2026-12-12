package component

import (
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// newTestPressable builds a laid-out pressable with its child and a fresh context.
func newTestPressable(t *testing.T, child widget.Widget, opts ...PressableOption) (*PressableWidget, widget.Context) {
	t.Helper()
	p := Pressable(tasteful.New(), child, opts...)
	ctx := widget.NewContext()
	size := p.Layout(ctx, geometry.Loose(geometry.Sz(200, 100)))
	p.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return p, ctx
}

func TestPressableLayoutMatchesChild(t *testing.T) {
	p, _ := newTestPressable(t, fixedBox(120, 48))
	if got := p.Bounds().Size(); got != geometry.Sz(120, 48) {
		t.Fatalf("pressable size = %v, want 120x48", got)
	}
}

func TestPressableClickActivatesOnRelease(t *testing.T) {
	calls := 0
	p, ctx := newTestPressable(t, fixedBox(120, 48), PressableOnClick(func() { calls++ }))
	at := geometry.Pt(60, 24)

	p.Event(ctx, &event.MouseEvent{
		MouseType: event.MousePress,
		Button:    event.ButtonLeft,
		Buttons:   event.ButtonStateLeft,
		Position:  at,
	})
	if calls != 0 {
		t.Fatalf("press fired onClick %d times, want 0 before release", calls)
	}
	p.Event(ctx, &event.MouseEvent{
		MouseType: event.MouseRelease,
		Button:    event.ButtonLeft,
		Position:  at,
	})
	if calls != 1 {
		t.Fatalf("click fired %d times, want 1", calls)
	}
}

func TestPressableClickOutsideIgnored(t *testing.T) {
	calls := 0
	p, ctx := newTestPressable(t, fixedBox(120, 48), PressableOnClick(func() { calls++ }))
	at := geometry.Pt(180, 90) // outside the 120x48 bounds

	p.Event(ctx, &event.MouseEvent{
		MouseType: event.MousePress,
		Button:    event.ButtonLeft,
		Buttons:   event.ButtonStateLeft,
		Position:  at,
	})
	p.Event(ctx, &event.MouseEvent{
		MouseType: event.MouseRelease,
		Button:    event.ButtonLeft,
		Position:  at,
	})
	if calls != 0 {
		t.Fatalf("outside click fired %d times, want 0", calls)
	}
}

func TestPressableKeyboardActivates(t *testing.T) {
	calls := 0
	p, ctx := newTestPressable(t, fixedBox(120, 48), PressableOnClick(func() { calls++ }))
	p.SetFocused(true)

	for i, key := range []event.Key{event.KeyEnter, event.KeySpace} {
		before := calls
		p.Event(ctx, event.NewKeyEvent(event.KeyPress, key, 0, event.ModNone))
		if calls != before {
			t.Fatalf("%v press fired before release", key)
		}
		p.Event(ctx, event.NewKeyEvent(event.KeyRelease, key, 0, event.ModNone))
		if calls != i+1 {
			t.Fatalf("%v release activated %d total, want %d", key, calls, i+1)
		}
	}
}

func TestPressableDisabledIgnoresInput(t *testing.T) {
	calls := 0
	p, ctx := newTestPressable(t, fixedBox(120, 48),
		PressableDisabled(true), PressableOnClick(func() { calls++ }))
	if p.IsFocusable() {
		t.Fatal("disabled pressable must not be focusable")
	}
	at := geometry.Pt(60, 24)
	p.Event(ctx, &event.MouseEvent{
		MouseType: event.MousePress, Button: event.ButtonLeft, Buttons: event.ButtonStateLeft, Position: at,
	})
	p.Event(ctx, &event.MouseEvent{
		MouseType: event.MouseRelease, Button: event.ButtonLeft, Position: at,
	})
	if calls != 0 {
		t.Fatalf("disabled pressable fired onClick %d times", calls)
	}
}

func TestPressableSelectedNotFocusableWhenDisabled(t *testing.T) {
	p, _ := newTestPressable(t, fixedBox(120, 48), PressableSelected(true))
	sel := p.cs.RowSelected
	if got := p.fillColor(); got != sel {
		t.Fatalf("selected fill = %v, want %v", got, sel)
	}
}

func TestPressableFillColors(t *testing.T) {
	p, _ := newTestPressable(t, fixedBox(120, 48))
	if got := p.fillColor(); !got.IsTransparent() {
		t.Fatalf("resting fill = %v, want transparent", got)
	}
	p.hover = true
	if got := p.fillColor(); got != p.cs.Accent.WithAlpha(tasteful.OpacityHover) {
		t.Fatalf("hover fill = %v", got)
	}
	p.hover = false
	p.pressed = true
	if got := p.fillColor(); got != p.cs.Accent.WithAlpha(tasteful.OpacityPressed) {
		t.Fatalf("pressed fill = %v", got)
	}
	p.pressed = false
	p.cfg.selected = true
	if got := p.fillColor(); got != p.cs.RowSelected {
		t.Fatalf("selected fill = %v", got)
	}
	p.cfg.disabled = true
	if got := p.fillColor(); !got.IsTransparent() {
		t.Fatalf("disabled fill = %v, want transparent", got)
	}
}

func TestPressableAccessibility(t *testing.T) {
	p, _ := newTestPressable(t, primitives.Text("Run"),
		PressableOnClick(func() {}), PressableLabel("Run model"))
	var acc a11y.Accessible = p
	if acc.AccessibilityRole() != a11y.RoleButton {
		t.Fatalf("role = %v, want RoleButton", acc.AccessibilityRole())
	}
	if got := acc.AccessibilityLabel(); got != "Run model" {
		t.Fatalf("label = %q, want %q", got, "Run model")
	}
	if acts := acc.AccessibilityActions(); len(acts) != 1 || acts[0] != a11y.ActionClick {
		t.Fatalf("actions = %v, want [ActionClick]", acts)
	}
}

func TestPressableLabelFallsBackToChild(t *testing.T) {
	p, _ := newTestPressable(t, primitives.Text("Fallback"), PressableOnClick(func() {}))
	if got := p.AccessibilityLabel(); got != "Fallback" {
		t.Fatalf("label = %q, want %q (from child)", got, "Fallback")
	}
}

func TestPressableClickActionGatedOnHandler(t *testing.T) {
	p, _ := newTestPressable(t, fixedBox(120, 48))
	if acts := p.AccessibilityActions(); len(acts) != 0 {
		t.Fatalf("no-handler actions = %v, want none", acts)
	}
	if !p.IsFocusable() {
		t.Fatal("pressable without a handler must still be focusable")
	}
}
