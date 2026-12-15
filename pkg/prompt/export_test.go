package prompt

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/foomo/posh/pkg/prompt/goprompt"
)

// Editor drives the line editor without a terminal.
type Editor struct {
	m *editor
}

// NewEditor returns an editor over history that completes with complete and,
// when search is not nil, searches the history with it.
func NewEditor(history []string, complete, search func(string) []goprompt.Suggest) *Editor {
	return &Editor{m: newEditor("› ", history, complete, search, editorStyles{})}
}

// Press feeds the named keys: "tab", "shift+tab", "up", "down", "left",
// "right", "enter", "backspace", "esc", "ctrl+<letter>", or text to type.
func (e *Editor) Press(keys ...string) *Editor {
	for _, k := range keys {
		var msg tea.KeyPressMsg

		switch k {
		case "tab":
			msg = tea.KeyPressMsg{Code: tea.KeyTab}
		case "shift+tab":
			msg = tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
		case "up":
			msg = tea.KeyPressMsg{Code: tea.KeyUp}
		case "down":
			msg = tea.KeyPressMsg{Code: tea.KeyDown}
		case "left":
			msg = tea.KeyPressMsg{Code: tea.KeyLeft}
		case "right":
			msg = tea.KeyPressMsg{Code: tea.KeyRight}
		case "enter":
			msg = tea.KeyPressMsg{Code: tea.KeyEnter}
		case "backspace":
			msg = tea.KeyPressMsg{Code: tea.KeyBackspace}
		case "esc":
			msg = tea.KeyPressMsg{Code: tea.KeyEscape}
		default:
			if letter, ok := strings.CutPrefix(k, "ctrl+"); ok {
				msg = tea.KeyPressMsg{Code: rune(letter[0]), Mod: tea.ModCtrl}
			} else {
				for _, r := range k {
					e.m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
				}

				continue
			}
		}

		e.m.Update(msg)
	}

	return e
}

// Shown returns the line as displayed, with the selection previewed and a "|"
// at the cursor.
func (e *Editor) Shown() string {
	value, cursor := e.m.preview()

	marker := ""
	if e.m.search {
		marker = historySearchMarker
	}

	return marker + string(value[:cursor]) + "|" + string(value[cursor:])
}

// Line returns the line in the buffer and whether the editor finished with it.
func (e *Editor) Line() (string, bool) {
	return e.m.Line(), e.m.result == editorLine
}

// Selected returns the selected suggestion, or "".
func (e *Editor) Selected() string {
	if e.m.selected < 0 {
		return ""
	}

	return e.m.suggests[e.m.selected].Text
}

// Exited and Interrupted report how the editor finished.
func (e *Editor) Exited() bool      { return e.m.result == editorExit }
func (e *Editor) Interrupted() bool { return e.m.result == editorInterrupt }

// Menu renders the menu at the given window size.
func (e *Editor) Menu(width, height int) []string {
	return e.m.menu(0, width, height)
}

// Complete exposes the suggestions for the text before the cursor.
func Complete(p *Prompt, input string) []goprompt.Suggest {
	return p.complete(input)
}

// HasEditorColors reports whether the menu is colored.
func HasEditorColors(p *Prompt) bool {
	return p.editorStyles().text.GetBackground() != nil
}
