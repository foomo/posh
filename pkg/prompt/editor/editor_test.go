package editor_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/foomo/posh/pkg/prompt/editor"
	"github.com/foomo/posh/pkg/prompt/goprompt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var commands = []editor.Suggest{
	{Text: "k3d", Description: "Execute K3d commands"},
	{Text: "k6", Description: "Run a load test"},
	{Text: "kubectl", Description: "Run kubectl"},
}

// words completes the commands fuzzily for the last word, as posh does.
var words = editor.Words{
	Separators: " /",
	Complete: func(before string) []editor.Suggest {
		word := before[strings.LastIndexAny(before, " /")+1:]
		if word == "" {
			return nil
		}

		return goprompt.FilterCombined(commands, word, true)
	},
}

var lines = editor.Lines{Search: func(query string) []editor.Suggest {
	var out []editor.Suggest

	for _, line := range []string{"git status", "git stash", "ls"} {
		if strings.Contains(line, query) {
			out = append(out, editor.Suggest{Text: line})
		}
	}

	return out
}}

func newEditor(t *testing.T, history []string, search editor.Source) *editor.Editor {
	t.Helper()

	return newEditorWith(t,
		editor.WithPrefix("› "),
		editor.WithHistory(editor.NewHistory(history)),
		editor.WithComplete(words),
		editor.WithSearch(search),
	)
}

func newEditorWith(t *testing.T, opts ...editor.Option) *editor.Editor {
	t.Helper()

	inst, err := editor.New(opts...)
	require.NoError(t, err)

	return inst
}

// press feeds the named keys, or types the text of anything else.
func press(e *editor.Editor, keys ...string) *editor.Editor {
	named := map[string]tea.KeyPressMsg{
		"tab":       {Code: tea.KeyTab},
		"shift+tab": {Code: tea.KeyTab, Mod: tea.ModShift},
		"up":        {Code: tea.KeyUp},
		"down":      {Code: tea.KeyDown},
		"left":      {Code: tea.KeyLeft},
		"enter":     {Code: tea.KeyEnter},
		"backspace": {Code: tea.KeyBackspace},
		"esc":       {Code: tea.KeyEscape},
	}

	for _, k := range keys {
		if msg, ok := named[k]; ok {
			e.Update(msg)
		} else if letter, ok := strings.CutPrefix(k, "ctrl+"); ok {
			e.Update(tea.KeyPressMsg{Code: rune(letter[0]), Mod: tea.ModCtrl})
		} else {
			for _, r := range k {
				e.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
			}
		}
	}

	return e
}

// shown returns the line as displayed, with a "|" at the cursor.
func shown(e *editor.Editor) string {
	line, cursor := e.Preview()
	r := []rune(line)

	return string(r[:cursor]) + "|" + string(r[cursor:])
}

// TestEditor_GoPromptFlow pins the completion keys as go-prompt had them.
func TestEditor_GoPromptFlow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		keys  []string
		shown string
	}{
		{"typing shows no selection", []string{"k"}, "k|"},
		{"tab previews the first", []string{"k", "tab"}, "k3d|"},
		{"tab and down select the next", []string{"k", "tab", "down"}, "k6|"},
		{"up and shift+tab select the previous", []string{"k", "tab", "tab", "tab", "up", "shift+tab"}, "k3d|"},
		{"past the last is no selection", []string{"k", "tab", "tab", "tab", "tab"}, "k|"},
		{"shift+tab from none is the last", []string{"k", "shift+tab"}, "kubectl|"},
		{"typing accepts the selection", []string{"k", "tab", "x"}, "k3dx|"},
		{"backspace accepts, then deletes", []string{"k", "tab", "backspace"}, "k3|"},
		{"left accepts, then moves", []string{"k", "tab", "tab", "left"}, "k|6"},
		{"esc accepts", []string{"k", "tab", "esc"}, "k3d|"},
		{"fuzzy matches are suggested", []string{"kctl", "tab"}, "kubectl|"},
		{"only the word before the cursor is replaced", []string{"x k", "tab"}, "x k3d|"},
		{"a path separator ends the word", []string{"x/k", "tab"}, "x/k3d|"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.shown, shown(press(newEditor(t, nil, nil), tt.keys...)))
		})
	}
}

func TestEditor_EnterRunsSelection(t *testing.T) {
	t.Parallel()

	e := press(newEditor(t, nil, nil), "k", "tab", "down", "enter")
	assert.Equal(t, editor.Accepted, e.Result())
	assert.Equal(t, "k6", e.Line())
}

// TestEditor_History pins that Up and Down go through the history when nothing
// is selected, that the line being typed comes back, and that an entered line
// is added for the next editor sharing the history.
func TestEditor_History(t *testing.T) {
	t.Parallel()

	history := editor.NewHistory([]string{"ls", "pwd"})
	e := newEditorWith(t, editor.WithHistory(history), editor.WithComplete(words))

	press(e, "draft")
	assert.Equal(t, "pwd|", shown(press(e, "up")))
	assert.Equal(t, "ls|", shown(press(e, "up")))
	assert.Equal(t, "ls|", shown(press(e, "up")), "the oldest line stays")
	assert.Equal(t, "pwd|", shown(press(e, "down")))
	assert.Equal(t, "draft|", shown(press(e, "down")))

	press(e, "enter")

	next := newEditorWith(t, editor.WithHistory(history), editor.WithComplete(words))
	assert.Equal(t, "draft|", shown(press(next, "up")), "the entered line is the newest")
	assert.Equal(t, "pwd|", shown(press(next, "up")))
}

// TestEditor_HistorySearch pins Ctrl+R: the arrows move in the results, Enter
// runs the selection or the best match, and Esc or Backspace on an empty query
// leave the search.
func TestEditor_HistorySearch(t *testing.T) {
	t.Parallel()

	t.Run("enter runs the best match", func(t *testing.T) {
		t.Parallel()

		e := press(newEditor(t, nil, lines), "ctrl+r", "git st")
		assert.True(t, e.Searching())
		assert.Equal(t, "git st|", shown(e), "the query is the line")

		press(e, "enter")
		assert.Equal(t, editor.Accepted, e.Result())
		assert.Equal(t, "git status", e.Line())
	})

	t.Run("down selects the first result, not a history line", func(t *testing.T) {
		t.Parallel()

		e := press(newEditor(t, []string{"pwd"}, lines), "ctrl+r", "git", "down")
		assert.Equal(t, "git status|", shown(e))
		assert.Equal(t, "git stash|", shown(press(e, "down")))
	})

	t.Run("up selects the last result, not a history line", func(t *testing.T) {
		t.Parallel()

		e := press(newEditor(t, []string{"pwd"}, lines), "ctrl+r", "git", "up")
		assert.Equal(t, "git stash|", shown(e))
		assert.Equal(t, "git stash", press(e, "enter").Line())
	})

	t.Run("enter runs the selected result", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, "git stash", press(newEditor(t, nil, lines), "ctrl+r", "git", "tab", "tab", "enter").Line())
	})

	t.Run("esc leaves with the selection", func(t *testing.T) {
		t.Parallel()

		e := press(newEditor(t, nil, lines), "ctrl+r", "git", "down", "esc")
		assert.False(t, e.Searching())
		assert.Equal(t, "git status|", shown(e))
		assert.Equal(t, editor.Pending, e.Result())
	})

	t.Run("esc without a selection cancels", func(t *testing.T) {
		t.Parallel()

		e := press(newEditor(t, nil, lines), "draft", "ctrl+r", "backspace", "backspace", "backspace", "backspace", "backspace", "git", "esc")
		assert.False(t, e.Searching())
		assert.Equal(t, "draft|", shown(e), "the line from before the search is back")
	})

	t.Run("backspace on an empty query leaves", func(t *testing.T) {
		t.Parallel()

		e := press(newEditor(t, nil, lines), "ctrl+r", "backspace")
		assert.False(t, e.Searching())
	})

	t.Run("the query is labelled, not marked with #", func(t *testing.T) {
		t.Parallel()

		e := press(newEditor(t, nil, lines), "ctrl+r", "git")
		first, _, _ := strings.Cut(ansi.Strip(e.View().Content), "\n")
		assert.Equal(t, "› "+editor.SearchLabel+"git", first)
	})

	t.Run("without a search source ctrl+r does nothing", func(t *testing.T) {
		t.Parallel()

		e := press(newEditor(t, nil, nil), "ctrl+r")
		assert.False(t, e.Searching())
		assert.Equal(t, "|", shown(e))
	})
}

func TestEditor_ControlKeys(t *testing.T) {
	t.Parallel()

	assert.Equal(t, editor.Exited, press(newEditor(t, nil, nil), "ctrl+d").Result())
	assert.Equal(t, editor.Pending, press(newEditor(t, nil, nil), "x", "ctrl+d").Result(), "ctrl+d exits only on an empty line")
	assert.Equal(t, editor.Interrupted, press(newEditor(t, nil, nil), "x", "ctrl+c").Result())

	e := press(newEditor(t, nil, nil), "x", "ctrl+l")
	assert.Equal(t, editor.Cleared, e.Result())

	e.Resume()
	assert.Equal(t, "xy|", shown(press(e, "y")), "a cleared editor keeps its line")
}

// TestEditor_FinalFrame pins the trailing empty row: Bubble Tea erases the last
// row when it exits, and the entered line must stay in the scrollback.
func TestEditor_FinalFrame(t *testing.T) {
	t.Parallel()

	e := press(newEditor(t, nil, nil), "k", "enter")
	assert.Equal(t, "› k\n", ansi.Strip(e.View().Content), "the menu is gone and the line stays")
}
