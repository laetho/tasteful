package component

import (
	"sync"

	"github.com/gogpu/gg"
	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/render"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// Segmented geometry. The track hugs its segments with a small inset, and the
// selected segment is painted as a pill inside it.
const (
	segmentedHeight    float32 = 28
	segmentedInset     float32 = 3
	segmentedItemPadX  float32 = 12
	segmentedFontSize          = tasteful.SizeSecondary
	segmentedFocusRing float32 = 2
)

// segmentedConfig holds the resolved options for a [Segmented].
type segmentedConfig struct {
	items     []string
	selected  int
	onChange  func(int)
	fontSize  float32
	disabled  bool
	a11yLabel string
}

// SegmentedOption configures a [Segmented].
type SegmentedOption func(*segmentedConfig)

// SegmentedItems sets the segment labels.
func SegmentedItems(items ...string) SegmentedOption {
	return func(c *segmentedConfig) { c.items = items }
}

// SegmentedSelected sets the initially selected index.
func SegmentedSelected(i int) SegmentedOption {
	return func(c *segmentedConfig) { c.selected = i }
}

// SegmentedOnChange sets the callback invoked with the new index when the user
// picks a different segment.
func SegmentedOnChange(fn func(int)) SegmentedOption {
	return func(c *segmentedConfig) { c.onChange = fn }
}

// SegmentedFontSize sets the label font size (default 12).
func SegmentedFontSize(v float32) SegmentedOption {
	return func(c *segmentedConfig) { c.fontSize = v }
}

// SegmentedDisabled disables the control.
func SegmentedDisabled(v bool) SegmentedOption {
	return func(c *segmentedConfig) { c.disabled = v }
}

// SegmentedLabel sets the accessibility label for the group.
func SegmentedLabel(s string) SegmentedOption {
	return func(c *segmentedConfig) { c.a11yLabel = s }
}

// Segmented renders a segmented control: a pill-shaped track holding equally
// actionable labels, with the selected one drawn as a filled accent pill that
// slides between segments over ~120ms.
//
//	component.Segmented(theme,
//		component.SegmentedItems("Day", "Week", "Month"),
//		component.SegmentedSelected(0),
//		component.SegmentedOnChange(func(i int) { /* ... */ }),
//	)
//
// It responds to the pointer and to the arrow, Home and End keys, and reports
// itself as a radio group to assistive technology.
func Segmented(theme *tasteful.Theme, opts ...SegmentedOption) widget.Widget {
	cfg := segmentedConfig{fontSize: segmentedFontSize}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.selected < 0 || cfg.selected >= len(cfg.items) {
		cfg.selected = 0
	}
	cfg.fontSize = theme.FontSize(cfg.fontSize)

	s := &segmentedWidget{theme: theme, cfg: cfg}
	s.labels = make([]*primitives.TextWidget, len(cfg.items))
	s.labelTexts = make([]string, len(cfg.items))
	for i, item := range cfg.items {
		s.labels[i] = primitives.TextFn(func() string { return s.labelTexts[i] }).
			FontSize(cfg.fontSize).Align(widget.TextAlignCenter)
		s.labelTexts[i] = item
	}
	s.anim = float32(cfg.selected)
	return s
}

// segmentedWidget is the segmented control implementation.
type segmentedWidget struct {
	widget.WidgetBase

	theme *tasteful.Theme
	cfg   segmentedConfig

	labels     []*primitives.TextWidget
	labelTexts []string
	widths     []float32
	heights    []float32
	padX       float32

	// anim is the interpolated position of the selected pill, in segment
	// index space.
	anim float32
}

var _ a11y.Accessible = (*segmentedWidget)(nil)

// Layout measures every label and returns the track size. When the natural
// width exceeds the available width, it tightens the per-item padding to the
// minimum spacing token and then, if still too wide, gives every segment an
// equal share of the width and truncates its label, so the control degrades
// gracefully instead of clipping the last segment at the parent edge.
func (s *segmentedWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	if len(s.cfg.items) == 0 {
		return c.Constrain(geometry.Sz(0, 0))
	}

	s.labelTexts = make([]string, len(s.cfg.items))
	copy(s.labelTexts, s.cfg.items)
	s.widths = make([]float32, len(s.labels))
	s.heights = make([]float32, len(s.labels))
	tallest := float32(segmentedHeight - 2*segmentedInset)

	measurePass := func(pad float32) (total float32) {
		for i, label := range s.labels {
			// Measure the label unbounded so a single line is assumed; wrapping
			// is handled below by truncation.
			size := label.Layout(ctx, geometry.Loose(geometry.Sz(geometry.Infinity, c.MaxHeight)))
			s.widths[i] = size.Width + 2*pad
			s.heights[i] = size.Height
			if size.Height > tallest {
				tallest = size.Height
			}
			total += s.widths[i]
		}
		return total
	}

	padX := segmentedItemPadX
	total := measurePass(padX)
	avail := c.MaxWidth - 2*segmentedInset

	if total > avail {
		padX = tasteful.SpaceXS
		total = measurePass(padX)
	}
	if total > avail {
		equal := avail / float32(len(s.cfg.items))
		if equal < 1 {
			equal = 1
		}
		for i := range s.widths {
			s.widths[i] = equal
		}
		for i := range s.labels {
			s.labelTexts[i] = s.truncateLabel(s.labelTexts[i], equal-2*padX, s.cfg.fontSize)
		}
		total = avail
	}

	s.padX = padX
	height := tallest + 2*segmentedInset
	if height < segmentedHeight {
		height = segmentedHeight
	}
	return c.Constrain(geometry.Sz(total+2*segmentedInset, height))
}

// Draw paints the track, the sliding pill and the labels.
func (s *segmentedWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	cs := colorsOf(s.theme)
	b := s.Bounds()
	s.advance(ctx)

	trackRadius := b.Height() / 2
	canvas.DrawRoundRect(b, cs.ControlBg, trackRadius)
	if s.cfg.disabled {
		// The track keeps its shape but reads as inert.
		canvas.DrawRoundRect(b, cs.Background.WithAlpha(tasteful.DisabledOpacity*0.5), trackRadius)
	}

	left := s.Bounds().Min.X + segmentedInset
	pillX, pillW := s.pillGeometry(left)
	if len(s.cfg.items) > 0 {
		pillRect := geometry.NewRect(pillX, b.Min.Y+segmentedInset, pillW, b.Height()-2*segmentedInset)
		colour := cs.Accent
		if s.cfg.disabled {
			colour = colour.WithAlpha(tasteful.DisabledOpacity)
		}
		canvas.DrawRoundRect(pillRect, colour, pillRect.Height()/2)
	}

	for i, label := range s.labels {
		width := s.widths[i]
		x := left
		for j := 0; j < i; j++ {
			x += s.widths[j]
		}
		h := s.heights[i]
		labelBounds := geometry.NewRect(x, b.Min.Y+(b.Height()-h)/2, width, h)

		colour := cs.Text
		if i == s.cfg.selected {
			colour = cs.AccentText
		}
		if s.cfg.disabled {
			colour = colour.WithAlpha(tasteful.DisabledOpacity)
		}
		label.SetBounds(labelBounds)
		label.Color(colour).Draw(ctx, canvas)
	}

	if s.IsFocused() && !s.cfg.disabled {
		canvas.StrokeRoundRect(b.Expand(segmentedFocusRing), cs.Accent.WithAlpha(0.7), trackRadius+segmentedFocusRing, segmentedFocusRing)
	}

	s.SetNeedsRedraw(true)
}

// pillGeometry interpolates the pill between the from/to segments.
func (s *segmentedWidget) pillGeometry(left float32) (x, w float32) {
	if len(s.widths) == 0 {
		return left, 0
	}
	from := int(s.anim)
	if from >= len(s.widths) {
		from = len(s.widths) - 1
	}
	to := from + 1
	if to >= len(s.widths) {
		to = from
	}
	t := s.anim - float32(from)
	if t < 0 {
		t = 0
	}
	// Ease the pill slide with the theme's standard (ease-in-out) curve instead
	// of ramping linearly between segments.
	t = motionOf(s.theme).Standard(t)

	xFrom := left
	for i := 0; i < from; i++ {
		xFrom += s.widths[i]
	}
	xTo := xFrom
	if to != from {
		xTo += s.widths[from]
	}
	return xFrom + (xTo-xFrom)*t, s.widths[from] + (s.widths[to]-s.widths[from])*t
}

// advance eases the pill towards the selected segment.
func (s *segmentedWidget) advance(ctx widget.Context) {
	target := float32(s.cfg.selected)
	if s.anim == target {
		return
	}
	if reducedMotion(s.theme) {
		s.anim = target
		return
	}

	dt := float32(ctx.DeltaTime().Seconds())
	if dt <= 0 {
		dt = 1.0 / 60.0
	}
	step := dt / float32(motionOf(s.theme).Fast.Seconds())
	if s.anim < target {
		s.anim += step
		if s.anim > target {
			s.anim = target
		}
	} else {
		s.anim -= step
		if s.anim < target {
			s.anim = target
		}
	}
	if s.anim != target {
		s.schedule(ctx)
	}
}

// Event handles pointer and keyboard selection.
func (s *segmentedWidget) Event(ctx widget.Context, e event.Event) bool {
	if s.cfg.disabled || len(s.cfg.items) == 0 {
		return false
	}

	switch ev := e.(type) {
	case *event.MouseEvent:
		switch ev.MouseType {
		case event.MouseEnter:
			ctx.SetCursor(widget.CursorPointer)
			return true
		case event.MouseLeave:
			ctx.SetCursor(widget.CursorDefault)
			return true
		case event.MousePress:
			if !s.Bounds().Contains(ev.Position) || ev.Button != event.ButtonLeft {
				return false
			}
			ctx.RequestFocus(s)
			s.selectIndex(ctx, s.indexAt(ev.Position.X))
			return true
		}
	case *event.KeyEvent:
		if !s.IsFocused() || !ev.IsPress() {
			return false
		}
		switch ev.Key {
		case event.KeyLeft:
			s.selectIndex(ctx, (s.cfg.selected-1+len(s.cfg.items))%len(s.cfg.items))
			return true
		case event.KeyRight:
			s.selectIndex(ctx, (s.cfg.selected+1)%len(s.cfg.items))
			return true
		case event.KeyHome:
			s.selectIndex(ctx, 0)
			return true
		case event.KeyEnd:
			s.selectIndex(ctx, len(s.cfg.items)-1)
			return true
		}
	}
	return false
}

// indexAt maps an x coordinate to a segment index.
func (s *segmentedWidget) indexAt(x float32) int {
	edge := s.Bounds().Min.X + segmentedInset
	for i, w := range s.widths {
		edge += w
		if x <= edge {
			return i
		}
	}
	return len(s.widths) - 1
}

// selectIndex changes the selection and notifies the listener.
func (s *segmentedWidget) selectIndex(ctx widget.Context, i int) {
	if i < 0 || i >= len(s.cfg.items) || i == s.cfg.selected {
		return
	}
	s.cfg.selected = i
	s.schedule(ctx)
	if s.cfg.onChange != nil {
		s.cfg.onChange(i)
	}
}

// schedule asks for another frame while the pill is moving.
func (s *segmentedWidget) schedule(ctx widget.Context) {
	if sched, ok := ctx.(widget.AnimationScheduler); ok {
		sched.ScheduleAnimationFrame()
	} else {
		ctx.InvalidateRect(s.Bounds())
	}
}

// truncateLabel returns text that fits within maxW, appending an ellipsis when
// the full label does not fit. Labels are measured with the real font so the
// truncation agrees with what is drawn.
func (s *segmentedWidget) truncateLabel(text string, maxW float32, size float32) string {
	if maxW <= 0 {
		return ""
	}
	measure := segMeasureText(size)
	if measure(text) <= maxW {
		return text
	}
	const ellipsis = "…"
	ellW := measure(ellipsis)
	// Reserve room for the ellipsis before truncating. When even the ellipsis
	// cannot fit the slot, show it alone (clipped) instead of returning a bare
	// glyph prefix that reads as an accidental mid-glyph cut with no indicator.
	if ellW > maxW {
		return ellipsis
	}
	n := segFitRunes(text, maxW-ellW, measure)
	if n <= 0 {
		return ellipsis
	}
	return string([]rune(text)[:n]) + ellipsis
}

// segMeasure is the reuseable measurement canvas for segmented labels.
var segMeasure struct {
	sync.Mutex
	canvas widget.Canvas
}

func withSegMetrics(fn func(widget.Canvas)) {
	segMeasure.Lock()
	defer segMeasure.Unlock()
	if segMeasure.canvas == nil {
		segMeasure.canvas = render.NewCanvas(gg.NewContext(1, 1), 1, 1)
	}
	fn(segMeasure.canvas)
}

// segMeasureText returns a measure function for non-bold text at the given
// size, backed by the same canvas the draw path uses.
func segMeasureText(size float32) func(string) float32 {
	var m widget.Canvas
	withSegMetrics(func(c widget.Canvas) { m = c })
	return func(s string) float32 { return m.MeasureText(s, size, false) }
}

// segFitRunes returns the largest prefix of s whose measured width fits within
// width, using exponential search then binary search. It returns at least 1
// rune so progress always advances.
func segFitRunes(s string, width float32, measure func(string) float32) int {
	runes := []rune(s)
	if len(runes) == 0 {
		return 0
	}
	lo, hi := 0, min(len(runes), 16)
	for measure(string(runes[:hi])) <= width {
		lo = hi
		if hi == len(runes) {
			return hi
		}
		hi = min(len(runes), hi*2)
	}
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if measure(string(runes[:mid])) <= width {
			lo = mid
		} else {
			hi = mid
		}
	}
	return max(1, lo)
}

// AccessibilityRole reports the radio-group role.
func (s *segmentedWidget) AccessibilityRole() a11y.Role { return a11y.RoleRadioGroup }

// AccessibilityLabel returns the group label.
func (s *segmentedWidget) AccessibilityLabel() string {
	if s.cfg.a11yLabel != "" {
		return s.cfg.a11yLabel
	}
	return "Segmented control"
}

// AccessibilityHint describes the interaction.
func (s *segmentedWidget) AccessibilityHint() string { return "Use arrow keys to change the selection" }

// AccessibilityValue returns the selected label.
func (s *segmentedWidget) AccessibilityValue() string {
	if s.cfg.selected >= 0 && s.cfg.selected < len(s.cfg.items) {
		return s.cfg.items[s.cfg.selected]
	}
	return ""
}

// AccessibilityState exposes the disabled state.
func (s *segmentedWidget) AccessibilityState() a11y.State {
	return a11y.State{Disabled: s.cfg.disabled}
}

// AccessibilityActions lists the supported action.
func (s *segmentedWidget) AccessibilityActions() []a11y.Action {
	return []a11y.Action{a11y.ActionClick}
}
