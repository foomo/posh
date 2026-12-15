package prompt_test

import (
	"strings"
	"testing"

	"github.com/foomo/posh/pkg/prompt"
	"github.com/foomo/posh/pkg/prompt/goprompt"
	"github.com/stretchr/testify/assert"
)

var commands = []goprompt.Suggest{
	{Text: "k3d", Description: "Execute K3d commands"},
	{Text: "k6", Description: "Run a load test"},
	{Text: "kubectl", Description: "Run kubectl"},
}

// complete suggests the commands fuzzily for the last word, as posh does.
func complete(input string) []goprompt.Suggest {
	word := input[strings.LastIndexByte(input, ' ')+1:]
	if word == "" {
		return nil
	}

	return goprompt.FilterCombined(commands, word, true)
}

func search(query string) []goprompt.Suggest {
	var out []goprompt.Suggest

	for _, line := range []string{"git status", "git stash", "ls"} {
		if strings.Contains(line, query) {
			out = append(out, goprompt.Suggest{Text: line})
		}
	}

	return out
}

// TestEditorKeepsGoPromptFlow pins the completion keys as go-prompt had them.
func TestEditorKeepsGoPromptFlow(t *testing.T) {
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.shown, prompt.NewEditor(nil, complete, nil).Press(tt.keys...).Shown())
		})
	}
}

func TestEditorEnterRunsSelection(t *testing.T) {
	t.Parallel()

	line, done := prompt.NewEditor(nil, complete, nil).Press("k", "tab", "down", "enter").Line()
	assert.True(t, done)
	assert.Equal(t, "k6", line)
}

// TestEditorHistory pins that Up and Down go through the history when nothing
// is selected, and that the line being typed comes back.
func TestEditorHistory(t *testing.T) {
	t.Parallel()

	e := prompt.NewEditor([]string{"ls", "pwd"}, complete, nil).Press("draft")
	assert.Equal(t, "pwd|", e.Press("up").Shown())
	assert.Equal(t, "ls|", e.Press("up").Shown())
	assert.Equal(t, "ls|", e.Press("up").Shown())
	assert.Equal(t, "pwd|", e.Press("down").Shown())
	assert.Equal(t, "draft|", e.Press("down").Shown())
}

func TestEditorHistorySearch(t *testing.T) {
	t.Parallel()

	e := prompt.NewEditor(nil, complete, search).Press("ctrl+r", "git st")
	assert.Equal(t, "#git st|", e.Shown())

	line, _ := e.Press("enter").Line()
	assert.Equal(t, "git status", line, "enter runs the best match")

	line, _ = prompt.NewEditor(nil, complete, search).Press("ctrl+r", "git", "tab", "tab", "enter").Line()
	assert.Equal(t, "git stash", line, "enter runs the selected match")

	e = prompt.NewEditor(nil, complete, search).Press("ctrl+r", "backspace")
	assert.Equal(t, "|", e.Press().Shown(), "backspace on an empty query leaves the search")

	e = prompt.NewEditor(nil, complete, nil).Press("ctrl+r")
	assert.Equal(t, "|", e.Shown(), "without history search ctrl+r does nothing")
}

func TestEditorControlKeys(t *testing.T) {
	t.Parallel()

	assert.True(t, prompt.NewEditor(nil, complete, nil).Press("ctrl+d").Exited())
	assert.False(t, prompt.NewEditor(nil, complete, nil).Press("x", "ctrl+d").Exited(), "ctrl+d exits only on an empty line")
	assert.True(t, prompt.NewEditor(nil, complete, nil).Press("x", "ctrl+c").Interrupted())
}

// TestEditorMenu pins go-prompt's menu: at most 6 rows, fitted to the window.
func TestEditorMenu(t *testing.T) {
	t.Parallel()

	many := func(string) []goprompt.Suggest {
		out := make([]goprompt.Suggest, 10)
		for i := range out {
			out[i] = goprompt.Suggest{Text: "item", Description: "a long description of the item"}
		}

		return out
	}

	e := prompt.NewEditor(nil, many, nil).Press("i")
	assert.Len(t, e.Menu(80, 24), 6)
	assert.Len(t, e.Menu(80, 2), 2, "the menu fits a small window")

	for _, row := range e.Menu(20, 24) {
		assert.LessOrEqual(t, len([]rune(row)), 20, "rows fit the window width")
	}
}
