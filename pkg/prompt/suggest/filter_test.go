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

// TestFilterFuzzy_MultiByte pins that matching goes on after the whole
// character rather than after its first byte.
func TestFilterFuzzy_MultiByte(t *testing.T) {
	t.Parallel()

	suggests := []suggest.Suggest{{Text: "über-büro"}, {Text: "uber"}}

	assert.Equal(t, suggests[:1], suggest.FilterFuzzy(suggests, "übü", false))
	assert.Empty(t, suggest.FilterFuzzy(suggests, "üüü", false))
}
