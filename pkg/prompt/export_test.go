package prompt

import (
	"github.com/c-bata/go-prompt"
)

// PrefixColor exposes the SGR code of the prompt prefix for the black-box
// prompt_test package.
func PrefixColor(p *Prompt) string {
	return p.prefixColor()
}

// Complete exposes the suggestions for the text before the cursor.
func Complete(p *Prompt, input string) []prompt.Suggest {
	return p.complete(input)
}

// HistoryLines returns the lines readline sees in a history source built from
// lines, after writing each of written to it, oldest first.
func HistoryLines(lines []string, written ...string) []string {
	h := newHistorySource(lines)
	for _, line := range written {
		_, _ = h.Write(line)
	}

	out := make([]string, 0, h.Len())
	for i := range h.Len() {
		line, _ := h.GetLine(i)
		out = append(out, line)
	}

	return out
}
