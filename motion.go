package tasteful

import (
	"time"

	"github.com/gogpu/ui/animation"
)

// Motion timings, mirroring the design language.
const (
	// MotionFast is the duration of colour, opacity and border transitions,
	// and of the sliding switch knob.
	MotionFast = 120 * time.Millisecond

	// MotionMedium is the duration of rotation and reveal transitions, such
	// as a collapsible chevron.
	MotionMedium = 150 * time.Millisecond

	// MotionLoop is the period of continuous, repeating indicators — a
	// spinner's dot cycle and a busy status dot's pulse. Loops present a
	// stable, single full cycle; see the reduced-motion rule for how they
	// degrade to a static frame.
	MotionLoop = 900 * time.Millisecond
)

// Motion holds a theme's animation timings, easing curves and the
// reduced-motion flag. [DefaultMotion] returns the Tasteful defaults, which
// every themed component reads through [Theme.Motion].
type Motion struct {
	// Fast is the duration of colour, opacity and border transitions, and of
	// the sliding switch knob ([MotionFast]).
	Fast time.Duration

	// Medium is the duration of rotation and reveal transitions, such as a
	// panel collapse/expand ([MotionMedium]).
	Medium time.Duration

	// Loop is the period of continuous, repeating indicators ([MotionLoop]).
	Loop time.Duration

	// Standard is the ease-in-out curve used for the shared transitions
	// (colour fades, the segmented pill, the switch knob, panel collapse).
	// It defaults to [SmoothStep].
	Standard animation.Easing

	// Enter is the ease-out curve used for entering content. It defaults to
	// [EaseOutCubic].
	Enter animation.Easing

	// Exit is the ease-in curve used for leaving content. It defaults to
	// [EaseInCubic].
	Exit animation.Easing

	// Reduced disables animation. Every animated component then jumps straight
	// to its end state (colour and size transitions) or renders a static,
	// still-meaningful frame (spinner and busy status dot loops).
	Reduced bool
}

// DefaultMotion returns the Tasteful default motion: the global durations,
// [SmoothStep] as the standard (ease-in-out) curve, [EaseOutCubic] as the
// enter curve, [EaseInCubic] as the exit curve, and animation enabled.
func DefaultMotion() Motion {
	return Motion{
		Fast:     MotionFast,
		Medium:   MotionMedium,
		Loop:     MotionLoop,
		Standard: SmoothStep,
		Enter:    EaseOutCubic,
		Exit:     EaseInCubic,
	}
}

// SmoothStep eases t (clamped to 0..1) with a cubic smoothstep curve — the
// stand-in for CSS's `ease` on short transitions.
func SmoothStep(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

// EaseOutCubic eases t (clamped to 0..1) with a cubic ease-out curve.
func EaseOutCubic(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	u := 1 - t
	return 1 - u*u*u
}

// EaseInCubic eases t (clamped to 0..1) with a cubic ease-in curve.
func EaseInCubic(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * t
}
