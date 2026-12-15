package editor_test

import (
	"testing"

	"github.com/foomo/posh/pkg/prompt/editor"
	"github.com/stretchr/testify/assert"
)

// TestWordsApply pins that a chosen suggestion replaces only the word before
// the cursor and keeps the text after it.
func TestWordsApply(t *testing.T) {
	t.Parallel()

	w := editor.Words{Separators: " /"}

	line, cursor := w.Apply([]rune("cd sq/ap rest"), 8, editor.Suggest{Text: "api"})
	assert.Equal(t, "cd sq/api rest", string(line))
	assert.Equal(t, 9, cursor)
	assert.Equal(t, 6, w.Anchor([]rune("cd sq/ap rest"), 8))
}

func TestLinesApply(t *testing.T) {
	t.Parallel()

	line, cursor := editor.Lines{}.Apply([]rune("git"), 1, editor.Suggest{Text: "git status"})
	assert.Equal(t, "git status", string(line))
	assert.Equal(t, 10, cursor)
}
