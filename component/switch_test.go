package component

import (
	"testing"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful/theme"
)

// newTestSwitch builds a laid-out switch and returns it with a fresh context.
func newTestSwitch(t *testing.T, opts ...SwitchOption) (*switchWidget, widget.Context) {
	t.Helper()

	ctx := widget.NewContext()
	sw, ok := Switch(tasteful.New(), opts...).(*switchWidget)
	if !ok {
		t.Fatal("Switch did not return a *switchWidget")
	}
	size := sw.Layout(ctx, geometry.Loose(geometry.Sz(200, 40)))
	sw.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return sw, ctx
}

// press sends a left mouse press at p.
func press(ctx widget.Context, w widget.Widget, p geometry.Point) bool {
	return w.Event(ctx, &event.MouseEvent{
		MouseType: event.MousePress,
		Button:    event.ButtonLeft,
		Buttons:   event.ButtonStateLeft,
		Position:  p,
	})
}

func TestSwitchLayout(t *testing.T) {
	sw, _ := newTestSwitch(t)
	if got := sw.Bounds(); got.Width() != switchTrackWidth || got.Height() != switchTrackHeight {
		t.Errorf("track size = %vx%v, want %vx%v",
			got.Width(), got.Height(), switchTrackWidth, switchTrackHeight)
	}

	withLabel, _ := newTestSwitch(t, SwitchLabel("Dark mode"))
	if withLabel.Bounds().Width() <= switchTrackWidth {
		t.Errorf("labelled switch width = %v, want > %v",
			withLabel.Bounds().Width(), switchTrackWidth)
	}
}

func TestSwitchStartsOff(t *testing.T) {
	sw, _ := newTestSwitch(t)
	if got := sw.AccessibilityValue(); got != "off" {
		t.Errorf("value = %q, want %q", got, "off")
	}
	if st := sw.AccessibilityState(); st.Checked != a11y.CheckedFalse {
		t.Errorf("checked = %v, want CheckedFalse", st.Checked)
	}
}

func TestSwitchStartsOn(t *testing.T) {
	sw, _ := newTestSwitch(t, SwitchOn(true))
	if got := sw.AccessibilityValue(); got != "on" {
		t.Errorf("value = %q, want %q", got, "on")
	}
	if st := sw.AccessibilityState(); st.Checked != a11y.CheckedTrue {
		t.Errorf("checked = %v, want CheckedTrue", st.Checked)
	}
	if sw.pos != 1 {
		t.Errorf("knob position = %v, want 1 (no slide on first draw)", sw.pos)
	}
}

func TestSwitchMouseToggle(t *testing.T) {
	var calls []bool
	sw, ctx := newTestSwitch(t, SwitchOnChange(func(on bool) { calls = append(calls, on) }))

	if !press(ctx, sw, geometry.Pt(10, 10)) {
		t.Fatal("press was not consumed")
	}
	if len(calls) != 1 || calls[0] != true {
		t.Fatalf("onChange calls = %v, want [true]", calls)
	}
	if got := sw.AccessibilityValue(); got != "on" {
		t.Errorf("value after toggle = %q, want %q", got, "on")
	}

	if !press(ctx, sw, geometry.Pt(10, 10)) {
		t.Fatal("second press was not consumed")
	}
	if len(calls) != 2 || calls[1] != false {
		t.Fatalf("onChange calls = %v, want [true false]", calls)
	}
}

func TestSwitchClickOutsideIgnored(t *testing.T) {
	toggled := false
	sw, ctx := newTestSwitch(t, SwitchOnChange(func(bool) { toggled = true }))

	if press(ctx, sw, geometry.Pt(150, 30)) {
		t.Error("press outside bounds was consumed")
	}
	if toggled {
		t.Error("press outside bounds toggled the switch")
	}
}

func TestSwitchDisabledIgnoresInput(t *testing.T) {
	toggled := false
	sw, ctx := newTestSwitch(t,
		SwitchDisabled(true),
		SwitchOnChange(func(bool) { toggled = true }),
	)

	if press(ctx, sw, geometry.Pt(10, 10)) {
		t.Error("disabled switch consumed a press")
	}
	if toggled {
		t.Error("disabled switch toggled")
	}
	if st := sw.AccessibilityState(); !st.Disabled {
		t.Error("disabled switch did not report Disabled")
	}
}

func TestSwitchAccessibility(t *testing.T) {
	sw, _ := newTestSwitch(t, SwitchLabel("Dark mode"))

	var acc a11y.Accessible = sw
	if acc.AccessibilityRole() != a11y.RoleSwitch {
		t.Errorf("role = %v, want RoleSwitch", acc.AccessibilityRole())
	}
	if got := acc.AccessibilityLabel(); got != "Dark mode" {
		t.Errorf("label = %q, want %q", got, "Dark mode")
	}
	if acts := acc.AccessibilityActions(); len(acts) != 1 || acts[0] != a11y.ActionClick {
		t.Errorf("actions = %v, want [ActionClick]", acts)
	}
}

func TestSwitchAnimationSettles(t *testing.T) {
	sw, ctx := newTestSwitch(t, SwitchOn(true))
	// Turn it off, then step the animation past its duration.
	sw.toggle(ctx)

	for range 20 {
		sw.advance(ctx)
	}
	if sw.pos != 0 {
		t.Errorf("knob position = %v after settling, want 0", sw.pos)
	}
}
