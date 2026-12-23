package editor_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/foomo/posh/pkg/prompt/editor"
	"github.com/foomo/posh/pkg/prompt/suggest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func items(n int) []suggest.Suggest {
	out := make([]suggest.Suggest, n)
	for i := range out {
		out[i] = suggest.Suggest{Text: "item", Description: "a long description of the item"}
	}

	return out
}

// TestMenu_Render pins the menu's layout: at most maxRows rows, fitted to the
// window.
func TestMenu_Render(t *testing.T) {
	t.Parallel()

	m, err := editor.NewMenu(editor.MenuWithMaxRows(6))
	require.NoError(t, err)
	m.SetItems(items(10))

	assert.Len(t, m.Render(0, 80, 24), 6)
	assert.Len(t, m.Render(0, 80, 2), 2, "the menu fits a small window")
	assert.Empty(t, m.Render(0, 80, 0))

	for _, row := range m.Render(15, 20, 24) {
		assert.LessOrEqual(t, ansi.StringWidth(row), 20, "rows fit the window width")
	}
}

// TestMenu_RenderLong pins that long or multi-line suggestions stay on one
// row and do not stretch the menu across a wide window.
func TestMenu_RenderLong(t *testing.T) {
	t.Parallel()

	m, err := editor.NewMenu()
	require.NoError(t, err)
	m.SetItems([]suggest.Suggest{{
		Text:        strings.Repeat("history ", 30),
		Description: "first line\nsecond line " + strings.Repeat("x", 200),
	}})

	rows := m.Render(0, 300, 24)
	require.Len(t, rows, 1)
	assert.NotContains(t, rows[0], "\n")
	assert.Less(t, ansi.StringWidth(rows[0]), 150, "the menu does not span the window")
}

// TestMenu_RenderAnchored pins that the menu stays at its column and shrinks
// the descriptions instead of shifting left.
func TestMenu_RenderAnchored(t *testing.T) {
	t.Parallel()

	m, err := editor.NewMenu()
	require.NoError(t, err)
	m.SetItems([]suggest.Suggest{{Text: "seed", Description: strings.Repeat("x", 50)}})

	rows := m.Render(50, 100, 24)
	require.Len(t, rows, 1)
	assert.True(t, strings.HasPrefix(rows[0], strings.Repeat(" ", 50)), "the menu starts at its column")
	assert.LessOrEqual(t, ansi.StringWidth(rows[0]), 100, "the row fits the window")
}

// TestMenu_Selection pins the cycle through the suggestions and none.
func TestMenu_Selection(t *testing.T) {
	t.Parallel()

	m, err := editor.NewMenu(editor.MenuWithMaxRows(2))
	require.NoError(t, err)
	m.SetItems([]suggest.Suggest{{Text: "a"}, {Text: "b"}, {Text: "c"}})

	selected := func() string {
		s, _ := m.Selected()
		return s.Text
	}

	m.Next()
	assert.Equal(t, "a", selected())
	m.Next()
	m.Next()
	assert.Equal(t, "c", selected(), "selecting past the visible rows scrolls")
	m.Next()
	assert.Empty(t, selected(), "past the last is none")
	m.Prev()
	assert.Equal(t, "c", selected(), "before none is the last")

	m.SetItems([]suggest.Suggest{{Text: "x"}})
	assert.Empty(t, selected(), "new suggestions clear the selection")
}

func TestMenu_InvalidMaxRows(t *testing.T) {
	t.Parallel()

	_, err := editor.NewMenu(editor.MenuWithMaxRows(0))
	require.Error(t, err)
}
