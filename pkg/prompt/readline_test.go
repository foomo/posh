package prompt_test

import (
	"testing"

	"github.com/foomo/posh/pkg/log"
	"github.com/foomo/posh/pkg/prompt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCompleteWordBeforeCursor pins what readline relies on: the suggestions
// are for the text before the cursor, filtered by its last word.
func TestCompleteWordBeforeCursor(t *testing.T) {
	t.Parallel()

	subject, err := prompt.New(log.NewFmt(), prompt.WithAliases(map[string]string{"hi": "history"}))
	require.NoError(t, err)

	var texts []string
	for _, s := range prompt.Complete(subject, "hist") {
		texts = append(texts, s.Text)
	}

	assert.Contains(t, texts, "history")
	assert.NotContains(t, texts, "hi")
	assert.Empty(t, prompt.Complete(subject, "   "))
}

// TestHistorySource pins the order readline expects, oldest first, and that a
// repeated line is not added twice in a row.
func TestHistorySource(t *testing.T) {
	t.Parallel()

	assert.Equal(t,
		[]string{"ls", "pwd", "ls"},
		prompt.HistoryLines([]string{"ls", "pwd"}, "pwd", "ls", "ls"),
	)
}
