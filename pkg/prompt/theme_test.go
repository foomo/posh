package prompt_test

import (
	"testing"

	"github.com/foomo/posh/pkg/log"
	"github.com/foomo/posh/pkg/prompt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestWithThemeUnconfigured pins the opt-in contract: an empty value is not an
// error and keeps go-prompt's menu colors.
func TestWithThemeUnconfigured(t *testing.T) {
	t.Parallel()

	subject, err := prompt.New(log.NewFmt(), prompt.WithTheme(""))
	require.NoError(t, err)
	assert.NotNil(t, prompt.EditorStyles(subject).Menu.Text.GetBackground())
}

// TestWithThemeRejectsUnknown surfaces a typo in .posh.yaml at startup rather
// than rendering a different theme than the one asked for.
func TestWithThemeRejectsUnknown(t *testing.T) {
	t.Parallel()

	_, err := prompt.New(log.NewFmt(), prompt.WithTheme("nord"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nord")
}
