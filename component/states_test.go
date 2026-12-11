package component

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"

	"github.com/laetho/tasteful"
)

func TestEmptyStateLaysOutTitleHintAction(t *testing.T) {
	es := EmptyState(tasteful.New(), "No connections", "Create a connection to start.",
		EmptyStateAction(fixedBox(60, 20)))
	size := es.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(400, 500)))
	if size.Width <= 0 || size.Height <= 0 {
		t.Fatalf("empty state size = %v, want positive", size)
	}
	// A soft padded centred column should be at least as tall as its content.
	if size.Height < tasteful.SpaceL*2+20 {
		t.Fatalf("empty state too short: %v", size)
	}
}

func TestEmptyStateActionFitsAvailableWidth(t *testing.T) {
	// The EmptyState must never let its content (including the action) push
	// past the available width; at a narrow width the action is clamped so it
	// stays inside the parent instead of clipping at the edge.
	es := EmptyState(tasteful.New(), "No connections", "Create a connection.",
		EmptyStateAction(fixedBox(300, 32)))
	size := es.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(120, 500)))
	if size.Width > 120 {
		t.Fatalf("empty state width %v exceeds available 120", size.Width)
	}
	if size.Width <= 0 {
		t.Fatalf("empty state width %v, want positive", size.Width)
	}
}

func TestEmptyStateActionWrapsAtNarrowWidth(t *testing.T) {
	// A wrapping action (Paragraph) must grow in height rather than clip when
	// the empty state is narrower than the action's natural width.
	action := Paragraph(tasteful.New(), "Create a new connection to get started.",
		ParagraphSize(tasteful.SizeSecondary))
	es := EmptyState(tasteful.New(), "No connections", "", EmptyStateAction(action))
	narrow := es.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(80, 500)))
	wide := es.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(400, 500)))
	if narrow.Height <= wide.Height {
		t.Fatalf("narrow height %v should exceed wide height %v (action should wrap)", narrow.Height, wide.Height)
	}
}

func TestEmptyStateNoHintNoAction(t *testing.T) {
	es := EmptyState(tasteful.New(), "Title only", "")
	size := es.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(400, 500)))
	if size.Width <= 0 || size.Height <= 0 {
		t.Fatalf("size = %v, want positive", size)
	}
}

func TestLoadingRowRendersLabel(t *testing.T) {
	row := LoadingRow(tasteful.New(), "Loading models…")
	size := row.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(400, 100)))
	if size.Width <= 0 || size.Height <= 0 {
		t.Fatalf("loading row size = %v, want positive", size)
	}
}

func TestErrorRowWithRetry(t *testing.T) {
	var retried bool
	row := ErrorRow(tasteful.New(), "Could not reach the server.",
		ErrorRowTitle("Connection failed"),
		ErrorRowRetry(func() { retried = true }, "Try again"))
	size := row.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(400, 100)))
	if size.Height <= 0 {
		t.Fatalf("error row size = %v, want positive", size)
	}
	if retried {
		t.Fatal("retry should not fire on construction")
	}
}

func TestErrorRowNoRetry(t *testing.T) {
	row := ErrorRow(tasteful.New(), "Just a message.")
	size := row.Layout(widget.NewContext(), geometry.Loose(geometry.Sz(400, 100)))
	if size.Height <= 0 {
		t.Fatalf("error row size = %v, want positive", size)
	}
}
