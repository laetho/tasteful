package tasteful

import (
	"testing"

	"github.com/gogpu/ui/widget"
)

// TestDialogActionDangerColor verifies the Tasteful-only destructive dialog
// action variant is painted in the theme's danger colour, while every other
// variant keeps the normal action colour.
func TestDialogActionDangerColor(t *testing.T) {
	theme := New()
	p := DialogPainter{Theme: theme}
	fallback := widget.Hex(0x123456)

	if got := p.actionColor(DialogActionDanger, fallback); got != theme.Colors.Danger {
		t.Fatalf("danger action colour = %v, want theme danger %v", got, theme.Colors.Danger)
	}
	if got := p.actionColor(0, fallback); got != fallback {
		t.Fatalf("normal action colour = %v, want fallback %v", got, fallback)
	}
	if got := (DialogPainter{}).actionColor(DialogActionDanger, fallback); got != defaultDialogDangerColor {
		t.Fatalf("default danger colour = %v, want %v", got, defaultDialogDangerColor)
	}
}
