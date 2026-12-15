package suggest_test

import (
	"testing"

	"github.com/foomo/posh/pkg/prompt/suggest"
	"github.com/stretchr/testify/assert"
)

// TestFilterCombined_Ranks pins the order the menu lists matches in, and that
// a suggestion matched by several filters is listed once.
func TestFilterCombined_Ranks(t *testing.T) {
	t.Parallel()

	suggests := []suggest.Suggest{
		{Text: "kubectl"},
		{Text: "my-kctl"},
		{Text: "helm"},
		{Text: "KCTL-proxy", Description: "kept"},
	}

	assert.Equal(t, []suggest.Suggest{
		{Text: "KCTL-proxy", Description: "kept"},
		{Text: "my-kctl"},
		{Text: "kubectl"},
	}, suggest.FilterCombined(suggests, "kctl", true))

	assert.Equal(t, []suggest.Suggest{
		{Text: "my-kctl"},
		{Text: "kubectl"},
	}, suggest.FilterCombined(suggests, "kctl", false))

	assert.Equal(t, suggests, suggest.FilterCombined(suggests, "", true))
}

// TestFilterCombined_EqualTexts pins which suggestions of the same text are
// listed, as an alias and a command may share their name.
func TestFilterCombined_EqualTexts(t *testing.T) {
	t.Parallel()

	suggests := []suggest.Suggest{{Text: "my-kctl", Description: "alias"}, {Text: "my-kctl", Description: "command"}}

	assert.Equal(t, suggests, suggest.FilterCombined(suggests, "my", true))
	assert.Equal(t, suggests[:1], suggest.FilterCombined(suggests, "kctl", true))
	assert.Equal(t, suggests, suggest.FilterCombined(suggests, "mctl", true))
}

// TestFilterFuzzy_MultiByte pins that matching goes on after the whole
// character, also when the text is not valid UTF-8 as file names may be.
func TestFilterFuzzy_MultiByte(t *testing.T) {
	t.Parallel()

	suggests := []suggest.Suggest{{Text: "über-büro"}, {Text: "uber"}}

	assert.Equal(t, suggests[:1], suggest.FilterFuzzy(suggests, "übü", false))
	assert.Empty(t, suggest.FilterFuzzy(suggests, "üüü", false))

	invalid := []suggest.Suggest{{Text: "x\xff"}}
	assert.Equal(t, invalid, suggest.FilterFuzzy(invalid, "\xff", false))
}
