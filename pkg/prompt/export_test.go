package prompt

import (
	"github.com/c-bata/go-prompt"
)

// ThemeOptions exposes the theme's color options for the black-box
// prompt_test package, so a test can assert that an unconfigured prompt adds
// none of them without having to start an interactive session.
func ThemeOptions(p *Prompt) []prompt.Option {
	return p.themeOptions()
}

// ActivateHistorySearch and InsertHistorySearchText expose the Ctrl+R key
// bindings so a test can drive a buffer the way go-prompt would.
func ActivateHistorySearch(p *Prompt, buf *prompt.Buffer) {
	p.activateHistorySearch(buf)
}

func InsertHistorySearchText(p *Prompt, buf *prompt.Buffer, v string) {
	p.insertHistorySearchText(v)(buf)
}

// LivePrefix and ExecuteLine expose the prefix callback and the executor
// go-prompt is given.
func LivePrefix(p *Prompt) (string, bool) {
	return p.livePrefix()
}

func ExecuteLine(p *Prompt, input string) {
	p.executeLine(input)
}
