package editor

import (
	"github.com/foomo/posh/pkg/prompt/goprompt"
)

type (
	// Suggest is one entry of the menu.
	Suggest = goprompt.Suggest
	// Source fills the menu for a mode of the editor and decides how a
	// chosen suggestion changes the line.
	Source interface {
		// Suggest returns the suggestions for the line and the cursor in it.
		Suggest(line []rune, cursor int) []Suggest
		// Apply returns the line and cursor with s chosen.
		Apply(line []rune, cursor int, s Suggest) ([]rune, int)
		// Anchor returns the index in line the menu is aligned with.
		Anchor(line []rune, cursor int) int
	}
)
