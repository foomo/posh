package editor_test

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/foomo/posh/pkg/prompt/editor"
	"github.com/stretchr/testify/assert"
)

func items(n int) []editor.Suggest {
	out := make([]editor.Suggest, n)
	for i := range out {
		out[i] = editor.Suggest{Text: "item", Description: "a long description of the item"}
	}

	return out
}

// TestMenuRender pins go-prompt's menu: at most maxRows rows, fitted to the
// window.
func TestMenuRender(t *testing.T) {
	t.Parallel()

	m := editor.NewMenu(6, editor.DefaultStyles().Menu)
	m.SetItems(items(10))

	assert.Len(t, m.Render(0, 80, 24), 6)
	assert.Len(t, m.Render(0, 80, 2), 2, "the menu fits a small window")
	assert.Empty(t, m.Render(0, 80, 0))

	for _, row := range m.Render(15, 20, 24) {
		assert.LessOrEqual(t, ansi.StringWidth(row), 20, "rows fit the window width")
	}
}

// TestMenuSelection pins the cycle through the suggestions and none.
func TestMenuSelection(t *testing.T) {
	t.Parallel()

	m := editor.NewMenu(2, editor.MenuStyles{})
	m.SetItems([]editor.Suggest{{Text: "a"}, {Text: "b"}, {Text: "c"}})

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

	m.SetItems([]editor.Suggest{{Text: "x"}})
	assert.Empty(t, selected(), "new suggestions clear the selection")
}
