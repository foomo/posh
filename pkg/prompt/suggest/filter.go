package suggest

import (
	"strings"
)

// Filter returns the suggestions whose text matches sub.
type Filter func(suggests []Suggest, sub string, ignoreCase bool) []Suggest

// FilterHasPrefix keeps the suggestions starting with sub.
func FilterHasPrefix(suggests []Suggest, sub string, ignoreCase bool) []Suggest {
	return filter(suggests, sub, ignoreCase, strings.HasPrefix)
}

// FilterHasSuffix keeps the suggestions ending with sub.
func FilterHasSuffix(suggests []Suggest, sub string, ignoreCase bool) []Suggest {
	return filter(suggests, sub, ignoreCase, strings.HasSuffix)
}

// FilterContains keeps the suggestions containing sub.
func FilterContains(suggests []Suggest, sub string, ignoreCase bool) []Suggest {
	return filter(suggests, sub, ignoreCase, strings.Contains)
}

// FilterFuzzy keeps the suggestions containing the characters of sub in order,
// with anything in between: "kctl" matches "kubectl".
func FilterFuzzy(suggests []Suggest, sub string, ignoreCase bool) []Suggest {
	return filter(suggests, sub, ignoreCase, containsInOrder)
}

// FilterCombined ranks the matches: those starting with sub first, then those
// containing it, then the fuzzy ones. A text matched more than once is listed
// at its best rank.
func FilterCombined(suggests []Suggest, sub string, ignoreCase bool) []Suggest {
	ret := make([]Suggest, 0, len(suggests))
	seen := make(map[string]struct{}, len(suggests))

	for _, fn := range []Filter{FilterHasPrefix, FilterContains, FilterFuzzy} {
		matches := fn(suggests, sub, ignoreCase)
		for _, match := range matches {
			if _, ok := seen[match.Text]; !ok {
				ret = append(ret, match)
			}
		}

		// after the loop: equal texts of the same rank are all kept
		for _, match := range matches {
			seen[match.Text] = struct{}{}
		}
	}

	return ret
}

// ------------------------------------------------------------------------------------------------
// ~ Private methods
// ------------------------------------------------------------------------------------------------

func filter(suggests []Suggest, sub string, ignoreCase bool, match func(s, sub string) bool) []Suggest {
	if sub == "" {
		return suggests
	}

	if ignoreCase {
		sub = strings.ToUpper(sub)
	}

	ret := make([]Suggest, 0, len(suggests))

	for _, value := range suggests {
		text := value.Text
		if ignoreCase {
			text = strings.ToUpper(text)
		}

		if match(text, sub) {
			ret = append(ret, value)
		}
	}

	return ret
}

func containsInOrder(s, sub string) bool {
	for _, want := range sub {
		i := strings.IndexRune(s, want)
		if i < 0 {
			return false
		}

		s = s[i+len(string(want)):]
	}

	return true
}
