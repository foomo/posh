package flair_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/foomo/posh/pkg/prompt/flair"
)

func TestGlyphs(t *testing.T) {
	t.Parallel()

	for r, glyph := range flair.Glyphs() {
		for y, row := range glyph {
			if len(row) != len(glyph[0]) {
				t.Errorf("glyph %q row %d: width %d, want %d", r, y, len(row), len(glyph[0]))
			}
		}
	}
}

func TestRenderBig(t *testing.T) {
	t.Parallel()

	rows := flair.RenderBig("posh-1 ?")
	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3", len(rows))
	}

	// P O S H - 1 space ? (blank): widths plus one gap between each
	want := 5 + 5 + 5 + 5 + 5 + 3 + 3 + 5 + 7
	for i, row := range rows {
		if got := utf8.RuneCountInString(row); got != want {
			t.Errorf("row %d: width %d, want %d: %q", i, got, want, row)
		}
	}

	// P: pixel rows "####." over "#...#"
	if !strings.HasPrefix(rows[0], "█▀▀▀▄") {
		t.Errorf("unexpected P top row: %q", rows[0])
	}
}
