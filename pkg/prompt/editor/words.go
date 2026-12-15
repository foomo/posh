package editor

import (
	"strings"

	"github.com/foomo/posh/pkg/prompt/suggest"
)

// Words completes the word before the cursor: the text since the last of
// Separators. A chosen suggestion replaces that word.
type Words struct {
	// Complete - returns the suggestions for the text before the cursor
	Complete func(before string) []suggest.Suggest
	// Separators - end the word a suggestion replaces
	Separators string
}

// ------------------------------------------------------------------------------------------------
// ~ Public methods
// ------------------------------------------------------------------------------------------------

func (w Words) Suggest(line []rune, cursor int) []suggest.Suggest {
	if w.Complete == nil {
		return nil
	}

	return w.Complete(string(line[:cursor]))
}

func (w Words) Apply(line []rune, cursor int, s suggest.Suggest) ([]rune, int) {
	start := w.Anchor(line, cursor)
	text := []rune(s.Text)

	ret := make([]rune, 0, len(line)-cursor+start+len(text))
	ret = append(ret, line[:start]...)
	ret = append(ret, text...)
	ret = append(ret, line[cursor:]...)

	return ret, start + len(text)
}

func (w Words) Anchor(line []rune, cursor int) int {
	for i := cursor - 1; i >= 0; i-- {
		if strings.ContainsRune(w.Separators, line[i]) {
			return i + 1
		}
	}

	return 0
}
