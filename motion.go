package tasteful

import "time"

// Motion timings, mirroring the design language.
const (
	// MotionFast is the duration of colour, opacity and border transitions,
	// and of the sliding switch knob.
	MotionFast = 120 * time.Millisecond

	// MotionMedium is the duration of rotation and reveal transitions, such
	// as a collapsible chevron.
	MotionMedium = 150 * time.Millisecond
)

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
