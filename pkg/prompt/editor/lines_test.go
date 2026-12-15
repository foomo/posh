package editor_test

import (
	"testing"

	"github.com/foomo/posh/pkg/prompt/suggest"

	"github.com/foomo/posh/pkg/prompt/editor"
	"github.com/stretchr/testify/assert"
)

func TestLines_Apply(t *testing.T) {
	t.Parallel()

	line, cursor := editor.Lines{}.Apply([]rune("git"), 1, suggest.Suggest{Text: "git status"})
	assert.Equal(t, "git status", string(line))
	assert.Equal(t, 10, cursor)
}
