package component

import (
	"fmt"
	"strconv"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

const (
	stepsR      float32 = 11
	stepsHeight float32 = 48
	stepsFont   float32 = tasteful.SizeHint
)

// StepsOption configures a [Steps] indicator.
type StepsOption func(*stepsConfig)

type stepsConfig struct {
	items  []string
	active int
	label  string
}

// StepsItems sets the step labels in order.
func StepsItems(items ...string) StepsOption {
	return func(c *stepsConfig) { c.items = items }
}

// StepsActive sets the zero-based index of the current step.
func StepsActive(i int) StepsOption {
	return func(c *stepsConfig) { c.active = i }
}

// StepsLabel sets the accessibility label.
func StepsLabel(s string) StepsOption {
	return func(c *stepsConfig) { c.label = s }
}

// Steps renders a horizontal progress stepper: completed steps, the current
// step, and upcoming steps joined by connectors.
func Steps(theme *tasteful.Theme, opts ...StepsOption) widget.Widget {
	cfg := stepsConfig{label: "Steps"}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.active < 0 {
		cfg.active = 0
	}
	if cfg.active >= len(cfg.items) && len(cfg.items) > 0 {
		cfg.active = len(cfg.items) - 1
	}
	return &stepsWidget{theme: theme, cfg: cfg}
}

type stepsWidget struct {
	widget.WidgetBase
	theme *tasteful.Theme
	cfg   stepsConfig
}

func (s *stepsWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	n := float32(len(s.cfg.items))
	width := c.MaxWidth
	if width <= 0 || width >= geometry.Infinity {
		width = n * 90
	}
	if n == 0 {
		return c.Constrain(geometry.Sz(0, 0))
	}
	return c.Constrain(geometry.Sz(width, stepsHeight))
}

func (s *stepsWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	cs := colorsOf(s.theme)
	b := s.Bounds()
	n := len(s.cfg.items)
	if n == 0 {
		return
	}
	stepW := b.Width() / float32(n)
	cy := b.Min.Y + stepsR

	// Connectors first so the circles sit on top of them.
	for i := 0; i < n-1; i++ {
		from := b.Min.X + stepW*(float32(i)+0.5) + stepsR
		to := b.Min.X + stepW*(float32(i)+1.5) - stepsR
		if to <= from {
			continue // step cells too narrow to fit a connector between the circles
		}
		color := cs.Divider
		if i < s.cfg.active {
			color = cs.Accent
		}
		canvas.DrawLine(geometry.Pt(from, cy), geometry.Pt(to, cy), color, 2)
	}

	for i, item := range s.cfg.items {
		cx := b.Min.X + stepW*(float32(i)+0.5)
		circle := geometry.NewRect(cx-stepsR, cy-stepsR, stepsR*2, stepsR*2)
		var label string
		var labelColor widget.Color
		var bold bool
		switch {
		case i < s.cfg.active:
			canvas.DrawRoundRect(circle, cs.Accent, stepsR)
			canvas.DrawText("✓", circle, stepsFont, cs.AccentText, true, widget.TextAlignCenter)
			labelColor = cs.Text
		case i == s.cfg.active:
			canvas.DrawRoundRect(circle, cs.Accent, stepsR)
			canvas.DrawText(strconv.Itoa(i+1), circle, stepsFont, cs.AccentText, true, widget.TextAlignCenter)
			labelColor = cs.Text
			bold = true
		default:
			canvas.StrokeRoundRect(circle, cs.Divider, stepsR, 2)
			canvas.DrawText(strconv.Itoa(i+1), circle, stepsFont, cs.TextSecondary, false, widget.TextAlignCenter)
			labelColor = cs.TextSecondary
		}
		textRect := geometry.NewRect(
			b.Min.X+stepW*float32(i), cy+stepsR+6,
			stepW, b.Max.Y-(cy+stepsR+6),
		)
		label = truncateLabel(canvas, item, textRect.Width(), stepsFont, bold)
		canvas.DrawText(label, textRect, stepsFont, labelColor, bold, widget.TextAlignCenter)
	}
}

// truncateLabel shortens s to fit within maxW, appending an ellipsis when it
// does not, so a long step label never overflows its share of a narrow width.
func truncateLabel(canvas widget.Canvas, s string, maxW, fontSize float32, bold bool) string {
	maxW = maxW - 2 // 1px breathing room each side so the last glyph is not clipped
	if maxW <= 0 {
		return ""
	}
	if canvas.MeasureText(s, fontSize, bold) <= maxW {
		return s
	}
	const ellipsis = "…"
	ew := canvas.MeasureText(ellipsis, fontSize, bold)
	runes := []rune(s)
	fit := runes[:0]
	w := float32(0)
	for _, r := range runes {
		rw := canvas.MeasureText(string(r), fontSize, bold)
		if w+rw+ew > maxW {
			break
		}
		w += rw
		fit = append(fit, r)
	}
	if len(fit) == 0 {
		return ellipsis
	}
	return string(fit) + ellipsis
}

func (s *stepsWidget) Event(widget.Context, event.Event) bool { return false }

func (s *stepsWidget) AccessibilityRole() a11y.Role { return a11y.RoleGroup }
func (s *stepsWidget) AccessibilityLabel() string   { return s.cfg.label }
func (s *stepsWidget) AccessibilityHint() string    { return "" }
func (s *stepsWidget) AccessibilityValue() string {
	if len(s.cfg.items) == 0 {
		return ""
	}
	return fmt.Sprintf("Step %d of %d", s.cfg.active+1, len(s.cfg.items))
}
func (s *stepsWidget) AccessibilityState() a11y.State { return a11y.State{} }
func (s *stepsWidget) AccessibilityActions() []a11y.Action {
	return nil
}

var _ a11y.Accessible = (*stepsWidget)(nil)
