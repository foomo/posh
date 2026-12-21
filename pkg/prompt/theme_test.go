package prompt_test

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/foomo/posh/pkg/log"
	"github.com/foomo/posh/pkg/prompt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestWithThemeUnconfigured pins the opt-in contract: an empty value is not an
// error and keeps the default menu colors.
func TestWithThemeUnconfigured(t *testing.T) {
	t.Parallel()

	subject, err := prompt.New(log.NewFmt(), prompt.WithTheme(""))
	require.NoError(t, err)
	assert.NotNil(t, prompt.EditorStyles(subject).Menu.Text.GetBackground())
}

// TestWithTheme16Colors pins that a 16-color terminal gets the theme's
// hand-picked slots rather than colors the terminal's writer converts.
func TestWithTheme16Colors(t *testing.T) {
	for _, key := range []string{"COLORTERM", "NO_COLOR", "CLICOLOR", "CLICOLOR_FORCE", "TMUX", "WT_SESSION"} {
		t.Setenv(key, "")
	}

	t.Setenv("TTY_FORCE", "1")
	t.Setenv("TERM", "xterm")

	subject, err := prompt.New(log.NewFmt(), prompt.WithTheme("mocha"))
	require.NoError(t, err)

	styles := prompt.EditorStyles(subject)
	assert.Equal(t, lipgloss.BrightWhite, styles.Menu.Text.GetForeground())
	assert.Equal(t, lipgloss.Black, styles.Menu.Text.GetBackground())
	assert.Equal(t, lipgloss.White, styles.SearchLabel.GetForeground())
}

// TestWithThemeRejectsUnknown surfaces a typo in .posh.yaml at startup rather
// than rendering a different theme than the one asked for.
func TestWithThemeRejectsUnknown(t *testing.T) {
	t.Parallel()

	_, err := prompt.New(log.NewFmt(), prompt.WithTheme("nord"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nord")
}
