package component

import (
	"testing"

	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

// findTextContent walks a widget tree and returns the first *TextWidget whose
// content equals the given string, or nil.
func findTextContent(w widget.Widget, content string) *primitives.TextWidget {
	if tw, ok := w.(*primitives.TextWidget); ok && tw.Content() == content {
		return tw
	}
	if c, ok := w.(interface{ Children() []widget.Widget }); ok {
		for _, ch := range c.Children() {
			if found := findTextContent(ch, content); found != nil {
				return found
			}
		}
	}
	return nil
}

func TestFieldDefaultLabelIsBoldPrimary(t *testing.T) {
	theme := tasteful.New()
	box := Field(theme, FieldLabel("Workspace"), FieldControl(fixedBox(10, 10)))
	label := findTextContent(box, "Workspace")
	if label == nil {
		t.Fatal("default label not found")
	}
	st := label.Style()
	if !st.Bold {
		t.Fatal("default label must be bold")
	}
	if st.Color != theme.Colors.Text {
		t.Fatalf("default label colour = %v, want Text", st.Color)
	}
	if st.FontSize != theme.FontSize(tasteful.SizeSecondary) {
		t.Fatalf("default label font = %v, want SizeSecondary", st.FontSize)
	}
}

func TestFieldQuietLabelIsRegularSecondary(t *testing.T) {
	theme := tasteful.New()
	box := Field(theme, FieldLabel("Workspace"), FieldLabelQuiet(), FieldControl(fixedBox(10, 10)))
	label := findTextContent(box, "Workspace")
	if label == nil {
		t.Fatal("quiet label not found")
	}
	st := label.Style()
	if st.Bold {
		t.Fatal("quiet label must not be bold")
	}
	if st.Color != theme.Colors.TextSecondary {
		t.Fatalf("quiet label colour = %v, want TextSecondary", st.Color)
	}
	if st.FontSize != theme.FontSize(tasteful.SizeSecondary) {
		t.Fatalf("quiet label font = %v, want SizeSecondary", st.FontSize)
	}
}
