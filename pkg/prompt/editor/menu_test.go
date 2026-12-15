package editor_test

import (
	"testing"

	"github.com/foomo/posh/pkg/prompt/suggest"

	"github.com/charmbracelet/x/ansi"
	"github.com/foomo/posh/pkg/prompt/editor"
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
