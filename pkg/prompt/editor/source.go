package editor

import (
	"github.com/foomo/posh/pkg/prompt/suggest"
)

// Source fills the menu for a mode of the editor and decides how a
// chosen suggestion changes the line.
type Source interface {
	// Suggest returns the suggestions for the line and the cursor in it.
	Suggest(line []rune, cursor int) []suggest.Suggest
	// Apply returns the line and cursor with s chosen.
	Apply(line []rune, cursor int, s suggest.Suggest) ([]rune, int)
	// Anchor returns the index in line the menu is aligned with.
	Anchor(line []rune, cursor int) int
}
