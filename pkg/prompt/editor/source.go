package editor

import (
	"strings"

	"github.com/foomo/posh/pkg/prompt/goprompt"
)

type (
	// Suggest is one entry of the menu.
	Suggest = goprompt.Suggest

	// A Source fills the menu for a mode of the editor and decides how a
	// chosen suggestion changes the line.
	Source interface {
		// Suggest returns the suggestions for the line and the cursor in it.
		Suggest(line []rune, cursor int) []Suggest
		// Apply returns the line and cursor with s chosen.
		Apply(line []rune, cursor int, s Suggest) ([]rune, int)
		// Anchor returns the index in line the menu is aligned with.
		Anchor(line []rune, cursor int) int
	}

	// Words completes the word before the cursor: the text since the last of
	// Separators. A chosen suggestion replaces that word.
	Words struct {
		// Complete returns the suggestions for the text before the cursor.
		Complete   func(before string) []Suggest
		Separators string
	}

	// Lines offers whole lines, for a search: a chosen suggestion replaces
	// the line, and the query is the line.
	Lines struct {
		Search func(query string) []Suggest
	}
)

func (w Words) Suggest(line []rune, cursor int) []Suggest {
	return w.Complete(string(line[:cursor]))
}

func (w Words) Apply(line []rune, cursor int, s Suggest) ([]rune, int) {
	start := w.Anchor(line, cursor)
	text := []rune(s.Text)

	out := make([]rune, 0, len(line)-cursor+start+len(text))
	out = append(out, line[:start]...)
	out = append(out, text...)
	out = append(out, line[cursor:]...)

	return out, start + len(text)
}

func (w Words) Anchor(line []rune, cursor int) int {
	for i := cursor - 1; i >= 0; i-- {
		if strings.ContainsRune(w.Separators, line[i]) {
			return i + 1
		}
	}

	return 0
}

func (l Lines) Suggest(line []rune, _ int) []Suggest {
	return l.Search(string(line))
}

func (l Lines) Apply(_ []rune, _ int, s Suggest) ([]rune, int) {
	text := []rune(s.Text)
	return text, len(text)
}

func (l Lines) Anchor([]rune, int) int {
	return 0
}
