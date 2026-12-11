package prompt_test

import (
	"testing"

	goprompt "github.com/c-bata/go-prompt"
	"github.com/c-bata/go-prompt/completer"
	"github.com/foomo/posh/pkg/log"
	"github.com/foomo/posh/pkg/prompt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestHistorySearchIsOneWord pins what makes accepting a suggestion work:
// go-prompt replaces only the word before the cursor, so the whole search
// buffer, marker included, must be that word.
func TestHistorySearchIsOneWord(t *testing.T) {
	t.Parallel()

	subject, err := prompt.New(log.NewFmt())
	require.NoError(t, err)

	buf := goprompt.NewBuffer()
	buf.InsertText("git st", false, true)
	buf.CursorLeft(2) // Ctrl+R must take the whole line, not just what is left of the cursor
	prompt.ActivateHistorySearch(subject, buf)
	prompt.InsertHistorySearchText(subject, buf, " ")
	prompt.InsertHistorySearchText(subject, buf, "/")

	text := buf.Text()
	assert.Equal(t, text, buf.Document().GetWordBeforeCursorUntilSeparator(completer.FilePathCompletionSeparator))

	// Outside a search the keys insert themselves.
	buf = goprompt.NewBuffer()
	prompt.InsertHistorySearchText(subject, buf, " ")
	assert.Equal(t, " ", buf.Text())
}
