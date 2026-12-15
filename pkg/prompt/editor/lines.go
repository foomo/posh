package editor

import (
	"github.com/foomo/posh/pkg/prompt/suggest"
)

// Lines offers whole lines, for a search: the line is the query, and a
// chosen suggestion replaces it.
type Lines struct {
	// Search - returns the lines matching the query
	Search func(query string) []suggest.Suggest
}

// ------------------------------------------------------------------------------------------------
// ~ Public methods
// ------------------------------------------------------------------------------------------------

func (l Lines) Suggest(line []rune, _ int) []suggest.Suggest {
	if l.Search == nil {
		return nil
	}

	return l.Search(string(line))
}

func (l Lines) Apply(_ []rune, _ int, s suggest.Suggest) ([]rune, int) {
	text := []rune(s.Text)
	return text, len(text)
}

func (l Lines) Anchor([]rune, int) int {
	return 0
}
