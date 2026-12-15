package prompt_test

import (
	"testing"

	"github.com/foomo/posh/pkg/log"
	"github.com/foomo/posh/pkg/prompt"
	"github.com/foomo/posh/pkg/theme"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestWithThemeUnconfigured pins the opt-in contract: an empty value is not an
// error and leaves the prefix cyan, as it was before theming existed.
func TestWithThemeUnconfigured(t *testing.T) {
	t.Parallel()

	subject, err := prompt.New(log.NewFmt(), prompt.WithTheme(""))
	require.NoError(t, err)
	assert.Equal(t, "36", prompt.PrefixColor(subject))
}

func TestWithThemeConfigured(t *testing.T) {
	t.Parallel()

	subject, err := prompt.New(log.NewFmt(), prompt.WithTheme("latte"))
	require.NoError(t, err)

	value, err := theme.Resolve("latte")
	require.NoError(t, err)

	if value.Capability() == theme.CapabilityNone {
		assert.Empty(t, prompt.PrefixColor(subject), "without color support the prefix stays uncolored")
	} else {
		assert.NotEqual(t, "36", prompt.PrefixColor(subject), "the theme's primary color replaces the default")
	}
}

// TestWithThemeRejectsUnknown surfaces a typo in .posh.yaml at startup rather
// than rendering a different theme than the one asked for.
func TestWithThemeRejectsUnknown(t *testing.T) {
	t.Parallel()

	_, err := prompt.New(log.NewFmt(), prompt.WithTheme("nord"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nord")
}
